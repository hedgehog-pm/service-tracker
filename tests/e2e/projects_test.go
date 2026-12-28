package e2e

import (
	"strconv"
	"testing"

	contracts "github.com/hedgehog-pm/authz-contracts"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func TestProjectAccess(t *testing.T) {
	service := StartService(t)
	owner := service.API.AsUser(1)
	member := service.API.AsUser(2)
	admin := service.API.AsUser(3)
	outsider := service.API.AsUser(4)

	workspaceID := owner.CreateWorkspace(t, "Design")
	web := owner.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Key:         "WEB",
		Name:        "Website",
	})
	app := owner.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Key:         "APP",
		Name:        "Mobile app",
	})

	workspace := contracts.Workspace(strconv.Itoa(workspaceID))
	service.SeedPermissions(t,
		web.Resource().Workspace(workspace),
		app.Resource().Workspace(workspace),
		web.Resource().Owner(owner.Subject()),
		app.Resource().Participant(member.Subject()),
		workspace.Administrator(admin.Subject()),
	)

	t.Run("owner", func(t *testing.T) {
		web.ExpectVisible(t)
	})
	t.Run("participant", func(t *testing.T) {
		member.Project(app.ID).ExpectVisible(t)
	})
	t.Run("forbidden", func(t *testing.T) {
		member.Project(web.ID).ExpectForbidden(t)
	})
	t.Run("workspace admin", func(t *testing.T) {
		admin.ExpectProjects(t, web.ID, app.ID)
	})
	t.Run("pagination", func(t *testing.T) {
		member.ExpectProjectPage(t, 1, 0, app.ID)
		member.ExpectProjectPage(t, 1, 1)
	})
	t.Run("no access", func(t *testing.T) {
		outsider.ExpectProjects(t)
	})
}
