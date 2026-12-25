package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"

	"github.com/hedgehog-pm/service-tracker/internal/generated/api/projects"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

func TestUserAuthentication(t *testing.T) {
	spec, err := projects.GetSpec()
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	server := echo.New()
	server.HTTPErrorHandler = HTTPErrorHandler
	server.GET("/projects", func(c *echo.Context) error {
		cancel()
		require.ErrorIs(t, c.Request().Context().Err(), context.Canceled)

		id, _ := usercontext.UserID(c.Request().Context())

		return c.JSON(http.StatusOK, id)
	}, requestValidator(spec))

	for _, tt := range []struct {
		name   string
		values []string
	}{
		{"missing", nil},
		{"empty", []string{""}},
		{"duplicate", []string{"1", "1"}},
		{"combined", []string{"1,2"}},
		{"zero", []string{"0"}},
		{"negative", []string{"-1"}},
		{"plus", []string{"+1"}},
		{"leading zero", []string{"01"}},
		{"overflow", []string{"2147483648"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/projects", nil)
			for _, value := range tt.values {
				req.Header.Add("X-UserId", value)
			}

			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)
			require.Equal(t, http.StatusUnauthorized, rec.Code)
			require.JSONEq(t, `{"code":"unauthorized","error":"authentication required"}`, rec.Body.String())
		})
	}

	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/projects", nil)
	req.Header.Set("X-UserId", "2147483647")

	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, "2147483647", rec.Body.String())
}
