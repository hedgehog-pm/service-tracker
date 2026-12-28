package e2e

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"

	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func (c *Client) CreateWorkspace(t testing.TB, name string) int {
	t.Helper()

	response, err := request[generated.Workspace](t.Context(), c, http.MethodPost, "/workspaces", generated.CreateWorkspace{
		Name: name,
	})
	created := requireResponse(t, http.StatusCreated, response, err)

	c.SeedPermissions(t, contracts.Workspace(strconv.Itoa(created.ID)).System(testSystem))

	return created.ID
}

func (c *Client) ExpectWorkspacePage(t testing.TB, limit, offset int, ids ...int) {
	t.Helper()

	path := fmt.Sprintf("/workspaces?limit=%d&offset=%d", limit, offset)
	res, err := request[generated.WorkspaceList](t.Context(), c, http.MethodGet, path, nil)
	page := requireResponse(t, http.StatusOK, res, err)
	require.NotNil(t, page.Items)
	require.Len(t, page.Items, len(ids))

	for i, id := range ids {
		require.Equal(t, id, page.Items[i].ID, "workspace at index %d", i)
	}
}
