package e2e

import (
	"net/http"
	"testing"

	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func TestSubtasks(t *testing.T) {
	api := StartService(t).API
	workspace := api.CreateWorkspace(t, "Course")
	project := api.CreateProject(t, generated.CreateProject{WorkspaceID: workspace, Key: "LAB", Name: "Labs"})

	t.Run("detach children", func(t *testing.T) {
		root := project.AddTask(t, TaskSpec{Title: "Lab"})
		draft := root.AddSubtask(t, "Draft")
		review := root.AddSubtask(t, "Review")
		check := draft.AddSubtask(t, "Check")
		step := check.AddSubtask(t, "Run")

		check.Transition(t, "Start progress", "Complete")
		root.ExpectLinks(t, nil, draft, review)
		draft.ExpectLinks(t, root, check)
		check.ExpectLinks(t, draft, step)

		api.expectStatus(t, http.MethodDelete, draft.path(), nil, http.StatusNoContent)
		root.ExpectLinks(t, nil, review)
		check.ExpectLinks(t, nil, step)
		step.ExpectLinks(t, check)
	})
	t.Run("lists", func(t *testing.T) {
		root := project.AddTask(t, TaskSpec{Title: "Model"})
		child := root.AddSubtask(t, "Diagram")

		res, err := project.Tasks(t.Context())
		require.Contains(t, requireResponse(t, http.StatusOK, res, err).Items, child.Task)

		board := project.ExpectOnlyBoard(t)
		response, err := board.Get(t.Context())
		layout := requireResponse(t, http.StatusOK, response, err)
		require.NotEmpty(t, layout.Columns)

		res, err = board.Column(layout.Columns[0]).Tasks(t.Context(), generated.ListBoardColumnTasksParams{})
		require.Contains(t, requireResponse(t, http.StatusOK, res, err).Items, child.Task)

		page := api.ExpectDirectory(t, "scope=created&q=Diagram", child)
		require.Equal(t, &root.ID, page.Items[0].ParentID)
	})
	t.Run("change parent", func(t *testing.T) {
		first := project.AddTask(t, TaskSpec{Title: "Plan"})
		second := project.AddTask(t, TaskSpec{Title: "Release"})
		task := first.AddSubtask(t, "Publish")

		task.SetParent(t, &second.ID)
		first.ExpectLinks(t, nil)
		second.ExpectLinks(t, nil, task)

		res, err := api.UpdateTask(t.Context(), task, generated.UpdateTask{
			Title:      "Publish results",
			PriorityID: task.PriorityID,
		})
		task.Task = requireResponse(t, http.StatusOK, res, err)
		require.Equal(t, &second.ID, task.ParentID)
		task.ExpectLinks(t, second)
		second.ExpectLinks(t, nil, task)

		task.SetParent(t, nil)
		task.ExpectLinks(t, nil)
		second.ExpectLinks(t, nil)
	})
	t.Run("cycle", func(t *testing.T) {
		first := project.AddTask(t, TaskSpec{Title: "A"})
		second := first.AddSubtask(t, "B")

		first.SetParent(t, &second.ID)
		first.ExpectLinks(t, second, second)
		second.ExpectLinks(t, first, first)
	})
	t.Run("access", func(t *testing.T) {
		member := api.AsUser(2)
		parent := project.AddTask(t, TaskSpec{Title: "Exam"})
		task := project.AddTask(t, TaskSpec{Title: "Question"})
		body := generated.PatchTask{ParentID: &parent.ID}

		api.SeedPermissions(t, project.Resource().Participant(member.Subject()))
		member.expectStatus(t, http.MethodPatch, task.path(), body, http.StatusForbidden)
		project.Grant(t, member, contracts.ProjectRoleTaskEdit)
		member.expectStatus(t, http.MethodPatch, task.path(), body, http.StatusNoContent)
		task.ExpectLinks(t, parent)
	})
	t.Run("invalid parent", func(t *testing.T) {
		other := api.CreateProject(t, generated.CreateProject{WorkspaceID: workspace, Key: "WEB", Name: "Website"})
		foreign := other.AddTask(t, TaskSpec{Title: "Page"})
		parent := project.AddTask(t, TaskSpec{Title: "Report"})
		task := parent.AddSubtask(t, "Chart")

		api.expectStatus(t, http.MethodPatch, task.path(), struct{}{}, http.StatusBadRequest)
		api.expectStatus(t, http.MethodPost, project.path+"/tasks", generated.CreateTask{
			Title:      "Invalid",
			TaskTypeID: task.TaskTypeID,
			ParentID:   &foreign.ID,
		}, http.StatusBadRequest)

		body := generated.PatchTask{ParentID: &foreign.ID}
		api.expectStatus(t, http.MethodPatch, task.path(), body, http.StatusBadRequest)
		api.expectStatus(t, http.MethodDelete, foreign.path(), nil, http.StatusNoContent)
		api.expectStatus(t, http.MethodPatch, task.path(), body, http.StatusBadRequest)
		api.expectStatus(t, http.MethodPatch, foreign.path(), generated.PatchTask{}, http.StatusNotFound)
		task.ExpectLinks(t, parent)
	})
}
