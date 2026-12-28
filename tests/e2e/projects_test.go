package e2e

import (
	"net/http"
	"strconv"
	"testing"

	contracts "github.com/hedgehog-pm/authz-contracts"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func TestProjectAccess(t *testing.T) {
	service := StartService(t)
	owner := service.API.AsUser(5)
	member := service.API.AsUser(2)
	admin := service.API.AsUser(3)
	outsider := service.API.AsUser(4)

	workspaceID := service.API.CreateWorkspace(t, "Design")
	web := service.API.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Key:         "WEB",
		Name:        "Website",
	})
	app := service.API.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Key:         "APP",
		Name:        "Mobile app",
	})

	workspace := contracts.Workspace(strconv.Itoa(workspaceID))
	service.API.SeedPermissions(t,
		web.Resource().Owner(owner.Subject()),
		app.Resource().Participant(member.Subject()),
		workspace.Administrator(admin.Subject()),
	)

	t.Run("owner", func(t *testing.T) {
		owner.Project(web.ID).ExpectVisible(t)
	})
	t.Run("participant", func(t *testing.T) {
		member.Project(app.ID).ExpectVisible(t)
	})
	t.Run("summary only", func(t *testing.T) {
		project := member.Project(app.ID)
		res, err := project.Summary(t.Context())
		requireResponse(t, http.StatusOK, res, err)
		member.expectStatus(t, http.MethodGet, project.path+"/worklogs", nil, http.StatusForbidden)
	})
	t.Run("create workspace", func(t *testing.T) {
		body := generated.CreateWorkspace{Name: "Support"}
		admin.expectStatus(t, http.MethodPost, "/workspaces", body, http.StatusForbidden)
	})
	t.Run("workspace pagination", func(t *testing.T) {
		id := service.API.CreateWorkspace(t, "Engineering")
		service.API.SeedPermissions(t, contracts.Workspace(strconv.Itoa(id)).Participant(outsider.Subject()))

		outsider.ExpectWorkspacePage(t, 1, 0, id)
		outsider.ExpectWorkspacePage(t, 1, 1)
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
