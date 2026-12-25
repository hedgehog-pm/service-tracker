package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/common"
)

// HTTPErrorHandler возвращает ошибки в общем формате API.
// Для ответов 5xx скрывает исходное сообщение за internal error.
func HTTPErrorHandler(ctx *echo.Context, err error) {
	if response, unwrapErr := echo.UnwrapResponse(ctx.Response()); unwrapErr == nil &&
		response.Committed {
		return
	}

	status := http.StatusInternalServerError

	body := common.Error{
		Code:  "internal_error",
		Error: "internal error",
	}
	if problem, ok := errors.AsType[*domain.Error](err); ok {
		status = domainStatus(problem.Code)
		if status < http.StatusInternalServerError {
			body = common.Error{
				Code:  string(problem.Code),
				Error: problem.Message,
			}
		}
	} else if httpStatus := echo.StatusCode(err); httpStatus >= 400 && httpStatus < 500 {
		status = httpStatus

		body = common.Error{
			Code:  "invalid_input",
			Error: http.StatusText(status),
		}

		switch status {
		case http.StatusUnauthorized:
			body.Code = "unauthorized"
		case http.StatusNotFound:
			body.Code = "not_found"
		}
	}

	if status >= http.StatusInternalServerError && !errors.Is(err, domain.ErrInternalServerError) {
		slog.ErrorContext(ctx.Request().Context(), "request failed", "error", err)
	}

	if writeErr := ctx.JSON(status, body); writeErr != nil {
		slog.ErrorContext(ctx.Request().Context(), "write error response", "error", writeErr)
	}
}

func domainStatus(code domain.Code) int {
	switch code {
	case domain.CodeInvalidInput:
		return http.StatusBadRequest
	case domain.CodeUnauthorized:
		return http.StatusUnauthorized
	case domain.CodeNotFound:
		return http.StatusNotFound
	case domain.CodeConflict:
		return http.StatusConflict
	case domain.CodeInternalError:
		return http.StatusInternalServerError
	}

	return http.StatusInternalServerError
}
