package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/hedgehog-pm/authzed-codegen/pkg/authz"
	"github.com/labstack/echo/v5"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

// HTTPErrorHandler возвращает ошибки в общем формате API.
// Для ответов 5xx скрывает исходное сообщение за internal error.
func HTTPErrorHandler(ctx *echo.Context, err error) {
	if response, unwrapErr := echo.UnwrapResponse(ctx.Response()); unwrapErr == nil &&
		response.Committed {
		return
	}

	status, body := errorResponse(err)
	if status >= http.StatusInternalServerError {
		slog.ErrorContext(ctx.Request().Context(), "request failed", "error", err)
	}

	if writeErr := ctx.JSON(status, body); writeErr != nil {
		slog.ErrorContext(ctx.Request().Context(), "write error response", "error", writeErr)
	}
}

func errorResponse(err error) (int, generated.Error) {
	problem, ok := errors.AsType[*domain.Error](err)
	if !ok {
		status := echo.StatusCode(err)
		switch {
		case status == http.StatusUnauthorized, errors.Is(err, authz.ErrNoSubject):
			problem = domain.ErrUnauthorized
		case status == http.StatusForbidden, errors.Is(err, authz.ErrDenied):
			problem = domain.ErrForbidden
		case status == http.StatusNotFound:
			return status, generated.Error{Code: string(domain.CodeNotFound), Error: http.StatusText(status)}
		case status >= 400 && status < 500:
			return status, generated.Error{Code: string(domain.CodeInvalidInput), Error: http.StatusText(status)}
		default:
			problem = domain.ErrInternalServerError
		}
	}

	status := domainStatus(problem.Code)
	if status == http.StatusInternalServerError {
		problem = domain.ErrInternalServerError
	}

	return status, generated.Error{Code: string(problem.Code), Error: problem.Message}
}

func domainStatus(code domain.Code) int {
	switch code {
	case domain.CodeInvalidInput:
		return http.StatusBadRequest
	case domain.CodeUnauthorized:
		return http.StatusUnauthorized
	case domain.CodeForbidden:
		return http.StatusForbidden
	case domain.CodeNotFound:
		return http.StatusNotFound
	case domain.CodeConflict:
		return http.StatusConflict
	case domain.CodeInternalError:
		return http.StatusInternalServerError
	}

	return http.StatusInternalServerError
}
