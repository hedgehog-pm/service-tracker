package e2e

import (
	"context"
	"net/http"
	"testing"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func (p Project) AddModule(t testing.TB, name string) generated.Module {
	t.Helper()

	response, err := request[generated.Module](
		t.Context(),
		p.client,
		http.MethodPost,
		p.path+"/modules",
		generated.CreateModule{Name: name},
	)

	return requireResponse(t, http.StatusCreated, response, err)
}

func (p Project) Modules(ctx context.Context) (Response[generated.ModuleList], error) {
	return request[generated.ModuleList](ctx, p.client, http.MethodGet, p.path+"/modules", nil)
}
