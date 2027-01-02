package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func (c *Client) ExpectDirectory(t testing.TB, query string, tasks ...*Task) generated.TaskDirectory {
	t.Helper()

	path := "/tasks"
	if query != "" {
		path += "?" + query
	}

	res, err := request[generated.TaskDirectory](t.Context(), c, http.MethodGet, path, nil)
	page := requireResponse(t, http.StatusOK, res, err)
	require.NotNil(t, page.Items)
	require.Len(t, page.Items, len(tasks))

	for i, task := range tasks {
		require.Equal(t, task.ID, page.Items[i].ID, "task at index %d", i)
	}

	return page
}

func (c *Client) Watch(t testing.TB, task *Task) {
	t.Helper()

	c.expectStatus(t, http.MethodPut, task.path()+"/watch", nil, http.StatusNoContent)
}

func (c *Client) Unwatch(t testing.TB, task *Task) {
	t.Helper()

	c.expectStatus(t, http.MethodDelete, task.path()+"/watch", nil, http.StatusNoContent)
}
