package e2e

import (
	"context"
	"net/http"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func (p Project) Summary(ctx context.Context) (Response[generated.ProjectSummary], error) {
	return request[generated.ProjectSummary](ctx, p.client, http.MethodGet, p.path+"/summary", nil)
}
