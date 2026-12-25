package api_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"

	"github.com/hedgehog-pm/service-tracker/internal/api"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
)

func TestHTTPErrorHandler(t *testing.T) {
	const (
		unauthorized = `{"code":"unauthorized","error":"authentication required"}`
		internal     = `{"code":"internal_error","error":"internal error"}`
	)

	for _, tt := range []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"authentication", domain.ErrUnauthorized, 401, unauthorized},
		{"openapi", echo.NewHTTPError(401, "private"), 401, unauthorized},
		{"route", echo.NewHTTPError(404, "private"), 404, `{"code":"not_found","error":"Not Found"}`},
		{"task", fmt.Errorf("private: %w", domain.ErrTaskNotFound), 404, `{"code":"not_found","error":"task not found"}`},
		{"internal", domain.NewError(domain.CodeInternalError, "private"), 500, internal},
		{"unknown code", domain.NewError("unknown", "private"), 500, internal},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			ctx := echo.New().NewContext(httptest.NewRequestWithContext(t.Context(), "GET", "/", nil), rec)
			api.HTTPErrorHandler(ctx, tt.err)
			require.Equal(t, tt.status, rec.Code)
			require.JSONEq(t, tt.body, rec.Body.String())
		})
	}
}

func TestDatabaseFailureLoggedOnce(t *testing.T) {
	var logs bytes.Buffer

	previous := slog.Default()

	t.Cleanup(func() { slog.SetDefault(previous) })
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))

	rec := httptest.NewRecorder()
	ctx := echo.New().NewContext(httptest.NewRequestWithContext(t.Context(), "GET", "/", nil), rec)
	err := postgres.MapError(errors.New("database unavailable"))
	api.HTTPErrorHandler(ctx, err)
	api.HTTPErrorHandler(ctx, err)

	require.Equal(t, 500, rec.Code)
	require.JSONEq(t, `{"code":"internal_error","error":"internal error"}`, rec.Body.String())
	require.Equal(t, 1, bytes.Count(logs.Bytes(), []byte("database unavailable")))
}
