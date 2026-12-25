package api

import (
	"context"
	"strconv"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/labstack/echo/v5"
	echomiddleware "github.com/oapi-codegen/echo-v5-middleware"

	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

func requestValidator(spec *openapi3.T) echo.MiddlewareFunc {
	return echomiddleware.OapiRequestValidatorWithOptions(spec, &echomiddleware.Options{
		Options: openapi3filter.Options{AuthenticationFunc: authenticateUser},
	})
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
