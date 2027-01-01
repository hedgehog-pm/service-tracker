package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func (task *Task) AddSubtask(t testing.TB, title string) *Task {
	t.Helper()

	child := task.project.AddTask(t, TaskSpec{
		Title:      title,
		TaskTypeID: task.TaskTypeID,
		ParentID:   &task.ID,
	})
	require.Equal(t, &task.ID, child.ParentID)

	return child
}

func (task *Task) SetParent(t testing.TB, parentID *int) {
	t.Helper()

	body := generated.PatchTask{ParentID: parentID}
	task.project.client.expectStatus(t, http.MethodPatch, task.path(), body, http.StatusNoContent)
}

func (task *Task) ExpectLinks(t testing.TB, parent *Task, subtasks ...*Task) {
	t.Helper()

	res, err := request[generated.TaskDetails](t.Context(), task.project.client, http.MethodGet, task.path(), nil)
	details := requireResponse(t, http.StatusOK, res, err)

	if parent == nil {
		require.Nil(t, details.Parent)
		require.Nil(t, details.ParentID)
	} else {
		require.Equal(t, &parent.ID, details.ParentID)
		require.NotNil(t, details.Parent)
		parent.expectPreview(t, *details.Parent)
	}

	require.NotNil(t, details.Subtasks)
	require.Len(t, details.Subtasks, len(subtasks))

	for i, child := range subtasks {
		child.expectPreview(t, details.Subtasks[i])
	}
}

func (task *Task) expectPreview(t testing.TB, preview generated.TaskPreview) {
	t.Helper()

	require.Equal(t, task.ID, preview.ID)
	require.Equal(t, task.Key, preview.Key)
	require.Equal(t, task.Title, preview.Title)
	require.Equal(t, task.StatusID, preview.Status.ID)
	require.NotEmpty(t, preview.Status.Name)
	require.NotEmpty(t, preview.Status.Category)
}
