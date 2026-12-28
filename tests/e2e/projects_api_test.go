package e2e

import (
	"context"
	"fmt"
	"net/http"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func (c *Client) Projects(ctx context.Context, limit, offset int) (Response[generated.ProjectList], error) {
	path := fmt.Sprintf("/projects?limit=%d&offset=%d", limit, offset)

	return request[generated.ProjectList](ctx, c, http.MethodGet, path, nil)
}

func (p Project) Get(ctx context.Context) (Response[generated.Project], error) {
	return request[generated.Project](ctx, p.client, http.MethodGet, p.path, nil)
}

func (p Project) Summary(ctx context.Context) (Response[generated.ProjectSummary], error) {
	return request[generated.ProjectSummary](ctx, p.client, http.MethodGet, p.path+"/summary", nil)
}
