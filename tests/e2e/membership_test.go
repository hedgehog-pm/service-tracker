package e2e

import (
	"net/http"
	"testing"

	contracts "github.com/hedgehog-pm/authz-contracts"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func TestMembership(t *testing.T) {
	service := StartService(t)
	api := service.API

	t.Run("project creator", func(t *testing.T) {
		checkProjectCreator(t, api)
	})
	t.Run("project membership", func(t *testing.T) {
		checkProjectMembership(t, api)
	})
	t.Run("delete project member", func(t *testing.T) {
		checkDeleteProjectMember(t, api)
	})
	t.Run("delete workspace member", func(t *testing.T) {
		checkDeleteWorkspaceMember(t, api)
	})
	t.Run("rollback", func(t *testing.T) {
		checkMembershipRollback(t, service)
	})
}

func checkProjectCreator(t *testing.T, api *Client) {
	workspaceID := api.CreateWorkspace(t, "Product")
	admin := api.AsUser(3)
	api.SeedPermissions(t, testSystem.Administrator(admin.Subject()))

	api.WorkspaceMembers(workspaceID).ExpectUsers(t, 1)
	project := admin.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Key:         "APP",
		Name:        "Mobile app",
	})

	api.WorkspaceMembers(workspaceID).ExpectUsers(t, 1, 3)
	project.Members().ExpectUsers(t, 3)
}

func checkProjectMembership(t *testing.T, api *Client) {
	workspaceID := api.CreateWorkspace(t, "Design")
	workspace := api.WorkspaceMembers(workspaceID)
	project := api.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Key:         "WEB",
		Name:        "Website",
	})
	workspace.Add(t, 2)
	workspace.Add(t, 2)
	project.Members().Add(t, 2)

	owner := api.AsUser(2)
	api.SeedPermissions(t, project.Resource().Owner(owner.Subject()))

	workspace.ExpectUsers(t, 1, 2)
	project.Members().ExpectUsers(t, 1, 2)

	members := owner.Project(project.ID).Members()
	members.Add(t, 4)
	members.Add(t, 4)

	workspace.ExpectUsers(t, 1, 2, 4)
	members.ExpectUsers(t, 1, 2, 4)

	api.AsUser(5).Project(project.ID).Members().ExpectAddStatus(t, 6, http.StatusForbidden)
	workspace.ExpectUsers(t, 1, 2, 4)

	api.SeedPermissions(t,
		contracts.Project("999999").Owner(api.Subject()),
		contracts.Workspace("999999").Administrator(api.Subject()),
	)
	api.Project(999999).Members().ExpectDeleteStatus(t, 2, http.StatusNotFound)
	api.WorkspaceMembers(999999).ExpectDeleteStatus(t, 2, http.StatusNotFound)
}

func checkDeleteProjectMember(t *testing.T, api *Client) {
	workspaceID := api.CreateWorkspace(t, "Engineering")
	workspace := api.WorkspaceMembers(workspaceID)
	workspace.Add(t, 2)

	web := sharedTask(t, api, workspaceID, "WEB")
	mobile := sharedTask(t, api, workspaceID, "MOBILE")
	members := web.project.Members()

	members.Delete(t, 2)
	members.Delete(t, 2)

	members.ExpectUsers(t, 1)
	web.ExpectAddAssigneeStatus(t, 2, http.StatusBadRequest)
	web.ExpectAssignees(t, 1)
	mobile.ExpectAssignees(t, 1, 2)
	workspace.ExpectUsers(t, 1, 2)
}

func checkDeleteWorkspaceMember(t *testing.T, api *Client) {
	workspaceID := api.CreateWorkspace(t, "Engineering")
	workspace := api.WorkspaceMembers(workspaceID)
	workspace.Add(t, 2)

	otherID := api.CreateWorkspace(t, "Support")
	api.WorkspaceMembers(otherID).Add(t, 2)

	web := sharedTask(t, api, workspaceID, "WEB")
	mobile := sharedTask(t, api, workspaceID, "MOBILE")
	support := sharedTask(t, api, otherID, "HELP")

	workspace.Delete(t, 2)
	workspace.Delete(t, 2)

	workspace.ExpectUsers(t, 1)
	web.project.Members().ExpectUsers(t, 1)
	mobile.project.Members().ExpectUsers(t, 1)
	web.ExpectAssignees(t, 1)
	mobile.ExpectAssignees(t, 1)

	support.project.Members().ExpectUsers(t, 1, 2)
	support.ExpectAssignees(t, 1, 2)
}

func checkMembershipRollback(t *testing.T, service Service) {
	api := service.API
	workspaceID := api.CreateWorkspace(t, "Engineering")
	workspace := api.WorkspaceMembers(workspaceID)
	workspace.Add(t, 2)
	task := sharedTask(t, api, workspaceID, "WEB")

	service.ApplyFixture(t, "testdata/protect_member.sql")
	defer service.ApplyFixture(t, "testdata/unprotect_member.sql")

	workspace.ExpectDeleteStatus(t, 2, http.StatusConflict)

	workspace.ExpectUsers(t, 1, 2)
	task.project.Members().ExpectUsers(t, 1, 2)
	task.ExpectAssignees(t, 1, 2)
}

func sharedTask(t *testing.T, api *Client, workspaceID int, key string) *Task {
	t.Helper()

	project := api.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Key:         key,
		Name:        key,
	})
	project.Members().Add(t, 2)

	return project.AddTask(t, TaskSpec{
		Title:       "Shared task",
		AssigneeIDs: []int{1, 2},
	})
}
