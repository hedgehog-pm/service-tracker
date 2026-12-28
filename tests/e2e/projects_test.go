package e2e

import (
	"net/http"
	"strconv"
	"testing"

	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func TestProjectAccess(t *testing.T) {
	service := StartService(t)
	api := service.API
	workspaceID := api.CreateWorkspace(t, "Design")
	web := api.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Key:         "WEB",
		Name:        "Website",
	})
	app := api.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Key:         "APP",
		Name:        "Mobile app",
	})

	workspace := contracts.Workspace(strconv.Itoa(workspaceID))
	website := contracts.Project(strconv.Itoa(web.ID))
	mobile := contracts.Project(strconv.Itoa(app.ID))
	service.SeedPermissions(t,
		website.Workspace(workspace),
		mobile.Workspace(workspace),
		website.Owner("1"),
		mobile.Participant("2"),
		workspace.Administrator("3"),
	)

	member := api.AsUser(2)

	t.Run("owner", func(t *testing.T) {
		res, err := web.Get(t.Context())
		project := requireResponse(t, http.StatusOK, res, err)
		require.Equal(t, web.ID, project.ID)
	})
	t.Run("participant", func(t *testing.T) {
		res, err := member.Project(app.ID).Get(t.Context())
		project := requireResponse(t, http.StatusOK, res, err)
		require.Equal(t, app.ID, project.ID)
	})
	t.Run("forbidden", func(t *testing.T) {
		res, err := member.Project(web.ID).Get(t.Context())
		require.NoError(t, err)
		require.Equal(t, http.StatusForbidden, res.StatusCode, "%s", res)

		problem, err := res.DecodeError()
		require.NoError(t, err)
		require.Equal(t, "forbidden", problem.Code)
	})
	t.Run("workspace admin", func(t *testing.T) {
		res, err := api.AsUser(3).Projects(t.Context(), 10, 0)
		page := requireResponse(t, http.StatusOK, res, err)
		require.Len(t, page.Items, 2)
		require.Equal(t, web.ID, page.Items[0].ID)
		require.Equal(t, app.ID, page.Items[1].ID)
	})
	t.Run("pagination", func(t *testing.T) {
		res, err := member.Projects(t.Context(), 1, 0)
		page := requireResponse(t, http.StatusOK, res, err)
		require.Len(t, page.Items, 1)
		require.Equal(t, app.ID, page.Items[0].ID)

		res, err = member.Projects(t.Context(), 1, 1)
		page = requireResponse(t, http.StatusOK, res, err)
		require.Empty(t, page.Items)
	})
	t.Run("no access", func(t *testing.T) {
		res, err := api.AsUser(4).Projects(t.Context(), 10, 0)
		page := requireResponse(t, http.StatusOK, res, err)
		require.Equal(t, []generated.Project{}, page.Items)
	})
}
