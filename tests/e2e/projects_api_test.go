package e2e

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hedgehog-pm/service-tracker/internal/generated/api/projects"
)

func (c *Client) Projects(ctx context.Context, limit, offset int) (Response[projects.ProjectList], error) {
	path := fmt.Sprintf("/projects?limit=%d&offset=%d", limit, offset)

	return request[projects.ProjectList](ctx, c, http.MethodGet, path, nil)
}

func (p Project) Get(ctx context.Context) (Response[projects.Project], error) {
	return request[projects.Project](ctx, p.client, http.MethodGet, p.path, nil)
}

func (p Project) Summary(ctx context.Context) (Response[projects.ProjectSummary], error) {
	return request[projects.ProjectSummary](ctx, p.client, http.MethodGet, p.path+"/summary", nil)
}
