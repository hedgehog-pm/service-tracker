package e2e

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

type Project struct {
	ID     int
	client *Client
	path   string
}

func (c *Client) CreateProject(t testing.TB, body generated.CreateProject) Project {
	t.Helper()

	response, err := request[generated.Project](t.Context(), c, http.MethodPost, "/projects", body)
	created := requireResponse(t, http.StatusCreated, response, err)

	project := c.Project(created.ID)
	c.SeedPermissions(t, project.Resource().Workspace(contracts.Workspace(strconv.Itoa(created.WorkspaceID))))

	return project
}

func (c *Client) Project(id int) Project {
	return Project{
		ID:     id,
		client: c,
		path:   "/projects/" + strconv.Itoa(id),
	}
}

func (c *Client) ExpectProjects(t testing.TB, ids ...int) {
	t.Helper()
	c.ExpectProjectPage(t, 10, 0, ids...)
}

func (c *Client) ExpectProjectPage(t testing.TB, limit, offset int, ids ...int) {
	t.Helper()

	res, err := c.Projects(t.Context(), limit, offset)
	page := requireResponse(t, http.StatusOK, res, err)
	require.NotNil(t, page.Items)
	require.Len(t, page.Items, len(ids))

	for i, id := range ids {
		require.Equal(t, id, page.Items[i].ID, "project at index %d", i)
	}
}

func (p Project) ExpectVisible(t testing.TB) {
	t.Helper()

	res, err := p.Get(t.Context())
	project := requireResponse(t, http.StatusOK, res, err)
	require.Equal(t, p.ID, project.ID)
}

func (p Project) ExpectForbidden(t testing.TB) {
	t.Helper()

	res, err := p.Get(t.Context())
	require.NoError(t, err)
	require.Equal(t, http.StatusForbidden, res.StatusCode, "%s", res)

	problem, err := res.DecodeError()
	require.NoError(t, err)
	require.Equal(t, "forbidden", problem.Code)
}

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
