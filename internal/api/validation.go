package api

import (
	"context"
	"mime"
	"net/http"
	"strconv"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/hedgehog-pm/authz-contracts/pkg/authz"
	zed "github.com/hedgehog-pm/authzed-codegen/pkg/authz"
	"github.com/labstack/echo/v5"
	echomiddleware "github.com/oapi-codegen/echo-v5-middleware"

	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

func authenticatedGroup(server *echo.Echo, spec *openapi3.T) *echo.Group {
	validate := echomiddleware.OapiRequestValidatorWithOptions(spec, &echomiddleware.Options{
		Options: openapi3filter.Options{AuthenticationFunc: authenticateUser},
	})
	userHeader := spec.Components.SecuritySchemes["UserID"].Value.Name
	subject := authz.SubjectMiddleware(func(c *echo.Context) zed.SubjectProvider {
		return contracts.User(c.Request().Header.Get(userHeader))
	})

	binary := echomiddleware.OapiRequestValidatorWithOptions(spec, &echomiddleware.Options{
		Options: openapi3filter.Options{AuthenticationFunc: authenticateUser, ExcludeRequestBody: true},
	})

	return server.Group("", func(next echo.HandlerFunc) echo.HandlerFunc {
		standard := validate(next)
		upload := binary(next)

		return func(c *echo.Context) error {
			req := c.Request()
			if req.Method != http.MethodPost || c.Path() != "/projects/:project_id/tasks/:task_id/attachments" {
				return standard(c)
			}

			mediaType, _, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
			if err != nil || mediaType != "application/octet-stream" {
				return echo.ErrUnsupportedMediaType
			}

			return upload(c)
		}
	}, subject)
}

func authenticateUser(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
	values := input.RequestValidationInput.Request.Header.Values(input.SecurityScheme.Name)
	if len(values) != 1 {
		return echo.ErrUnauthorized
	}

	userID, err := strconv.ParseInt(values[0], 10, 32)
	if err != nil || userID <= 0 || strconv.FormatInt(userID, 10) != values[0] {
		return echo.ErrUnauthorized
	}

	c := echomiddleware.GetEchoContext(ctx)
	request := c.Request()
	requestCtx := usercontext.WithUserID(request.Context(), int(userID))
	c.SetRequest(request.WithContext(requestCtx)) //nolint:contextcheck // OpenAPI передаёт отдельный контекст без отмены HTTP-запроса.

	return nil
}
