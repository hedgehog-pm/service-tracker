package e2e

import (
	"net/http"
	"testing"

	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/stretchr/testify/assert"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func TestTaskAssignees(t *testing.T) {
	api := StartService(t).API

	t.Run("invalid assignee", func(t *testing.T) {
		checkInvalidAssignee(t, api)
	})
	t.Run("task update", func(t *testing.T) {
		checkTaskAttribution(t, api)
	})
}

func checkInvalidAssignee(t *testing.T, api *Client) {
	project := api.CreateProject(t, generated.CreateProject{
		WorkspaceID: api.CreateWorkspace(t, "Design"),
		Key:         "WEB",
		Name:        "Website",
	})

	project.ExpectInvalidAssignee(t, generated.CreateTask{
		Title:       "Should not be created",
		TaskTypeID:  project.TaskType(t, "Task").ID,
		AssigneeIDs: &[]int{1, 2},
	})

	response, err := project.Tasks(t.Context())
	list := requireResponse(t, http.StatusOK, response, err)
	assert.Empty(t, list.Items)
}

func checkTaskAttribution(t *testing.T, api *Client) {
	author := api.AsUser(1)
	assignee := api.AsUser(2)

	workspaceID := author.CreateWorkspace(t, "Engineering")
	author.WorkspaceMembers(workspaceID).Add(t, 2)

	project := author.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Key:         "APP",
		Name:        "Mobile app",
	})
	project.Members().Add(t, 2)

	role := contracts.ProjectRole("editor")
	assignment := contracts.ProjectAssignment("app-editor")
	api.SeedPermissions(t,
		project.Resource().Participant(assignee.Subject()),
		project.Resource().RoleAssignment(assignment),
		assignment.AssignedUser(assignee.Subject()),
		assignment.Role(role),
		role.TaskEdit(),
	)

	task := project.AddTask(t, TaskSpec{Title: "Unassigned"})
	assert.Empty(t, task.AssigneeIDs)
	assert.Equal(t, new(1), task.CreatedBy)

	task.AddAssignee(t, 2)
	task.AddAssignee(t, 2)
	task.ExpectAssignees(t, 2)

	response, err := assignee.UpdateTask(t.Context(), task, generated.UpdateTask{
		Title:      "Updated by the assignee",
		PriorityID: task.PriorityID,
	})
	updated := requireResponse(t, http.StatusOK, response, err)
	assert.Equal(t, task.CreatedBy, updated.CreatedBy)
	assert.Equal(t, []int{2}, updated.AssigneeIDs)

	task.DeleteAssignee(t, 2)
	task.DeleteAssignee(t, 2)
	task.ExpectAssignees(t)
}
