package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/hedgehog-pm/service-tracker/internal/generated/api/projects"
)

func TestProjectAccess(t *testing.T) {
	api := StartPostgres(t).
		Migrate(t).
		StartService(t, "project/project:2#participant@user/user:2").
		API()

	workspaceID := api.CreateWorkspace(t, "Design")
	for _, key := range []string{"WEB", "APP"} {
		api.CreateProject(t, projects.CreateProject{
			WorkspaceID: workspaceID,
			Key:         key,
			Name:        key,
		})
	}

	bob := api.AsUser(2)

	t.Run("access", func(t *testing.T) {
		res, err := bob.Project(1).Get(t.Context())
		require.NoError(t, err)
		require.Equal(t, http.StatusForbidden, res.StatusCode, "%s", res)

		problem, err := res.DecodeError()
		require.NoError(t, err)
		require.Equal(t, "forbidden", problem.Code)

		res, err = bob.Project(2).Get(t.Context())
		project := requireResponse(t, http.StatusOK, res, err)
		require.Equal(t, "APP", project.Key)
	})

	t.Run("pagination", func(t *testing.T) {
		res, err := bob.Projects(t.Context(), 1, 0)
		page := requireResponse(t, http.StatusOK, res, err)
		require.Len(t, page.Items, 1)
		require.Equal(t, "APP", page.Items[0].Key)

		res, err = bob.Projects(t.Context(), 1, 1)
		page = requireResponse(t, http.StatusOK, res, err)
		require.Empty(t, page.Items)
	})

	t.Run("no access", func(t *testing.T) {
		res, err := api.AsUser(3).Projects(t.Context(), 10, 0)
		page := requireResponse(t, http.StatusOK, res, err)
		require.Equal(t, []projects.Project{}, page.Items)
	})
}
