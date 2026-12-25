package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/labstack/echo/v5"
	echomiddleware "github.com/oapi-codegen/echo-v5-middleware"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/common"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

func newUserMiddleware() (*echomiddleware.Options, echo.MiddlewareFunc, error) {
	spec, err := common.GetSpec()
	if err != nil {
		return nil, nil, fmt.Errorf("load common OpenAPI contract: %w", err)
	}

	ref := spec.Components.Parameters["UserID"]
	if ref == nil || ref.Value == nil {
		return nil, nil, errors.New("UserID parameter is missing from common OpenAPI contract")
	}

	parameter := ref.Value
	validation := &echomiddleware.Options{
		Options: openapi3filter.Options{
			AuthenticationFunc: func(ctx context.Context, input *openapi3filter.AuthenticationInput) error {
				if err := openapi3filter.ValidateParameter(ctx, input.RequestValidationInput, parameter); err != nil {
					return echo.NewHTTPError(http.StatusUnauthorized, domain.ErrUnauthorized.Message)
				}

				return nil
			},
		},
	}

	return validation, userIDHeader(parameter.Name).middleware, nil
}

type userIDHeader string

func (header userIDHeader) middleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		request := c.Request()

		values := request.Header.Values(string(header))
		if len(values) != 1 {
			return domain.ErrUnauthorized
		}

		userID, err := strconv.ParseInt(values[0], 10, 32)
		if err != nil || userID <= 0 {
			return domain.ErrUnauthorized
		}

		ctx := usercontext.WithUserID(request.Context(), int(userID))
		c.SetRequest(request.WithContext(ctx))

		return next(c)
	}
}
