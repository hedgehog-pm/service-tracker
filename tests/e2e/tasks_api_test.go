package e2e

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	openapiTypes "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

type Task struct {
	generated.Task
	project Project
}

type TaskSpec struct {
	ParentID        *int
	AssigneeIDs     []int
	Title           string
	TaskTypeID      int
	DueDate         time.Time
	EstimateSeconds *int
}

func (p Project) AddTask(t testing.TB, spec TaskSpec) *Task {
	t.Helper()

	taskTypeID := spec.TaskTypeID
	if taskTypeID == 0 {
		taskTypeID = p.TaskType(t, "Task").ID
	}

	body := generated.CreateTask{
		ParentID:        spec.ParentID,
		Title:           spec.Title,
		TaskTypeID:      taskTypeID,
		EstimateSeconds: spec.EstimateSeconds,
	}
	if spec.AssigneeIDs != nil {
		body.AssigneeIDs = &spec.AssigneeIDs
	}

	if !spec.DueDate.IsZero() {
		body.DueDate = &openapiTypes.Date{Time: spec.DueDate}
	}

	return &Task{Task: p.CreateTask(t, body), project: p}
}

func (task *Task) AssignToModule(t testing.TB, module generated.Module) {
	t.Helper()

	body := generated.UpdateTask{
		Title:           task.Title,
		Description:     task.Description,
		ModuleID:        &module.ID,
		DueDate:         task.DueDate,
		PriorityID:      task.PriorityID,
		EstimateSeconds: task.EstimateSeconds,
	}
	response, err := request[generated.Task](
		t.Context(),
		task.project.client,
		http.MethodPut,
		task.path(),
		body,
	)
	task.Task = requireResponse(t, http.StatusOK, response, err)
}

func (task *Task) Transition(t testing.TB, names ...string) {
	t.Helper()

	path := task.path() + "/transitions"

	for _, name := range names {
		transition := task.project.Transition(t, task.ID, name)
		response, err := request[generated.Task](
			t.Context(),
			task.project.client,
			http.MethodPost,
			path,
			generated.TransitionTask{TransitionID: transition.ID},
		)
		task.Task = requireResponse(t, http.StatusOK, response, err)
	}
}

func (task *Task) path() string {
	return task.project.path + "/tasks/" + strconv.Itoa(task.ID)
}

func (task *Task) AddAssignee(t testing.TB, userID int) {
	t.Helper()

	task.ExpectAddAssigneeStatus(t, userID, http.StatusNoContent)
}

func (task *Task) ExpectAddAssigneeStatus(t testing.TB, userID, status int) {
	t.Helper()

	path := task.path() + "/assignees/" + strconv.Itoa(userID)
	task.project.client.expectStatus(t, http.MethodPut, path, nil, status)
}

func (task *Task) DeleteAssignee(t testing.TB, userID int) {
	t.Helper()

	path := task.path() + "/assignees/" + strconv.Itoa(userID)
	task.project.client.expectStatus(t, http.MethodDelete, path, nil, http.StatusNoContent)
}

func (task *Task) ExpectAssignees(t testing.TB, ids ...int) {
	t.Helper()

	response, err := request[generated.Task](t.Context(), task.project.client, http.MethodGet, task.path(), nil)
	current := requireResponse(t, http.StatusOK, response, err)
	require.ElementsMatch(t, ids, current.AssigneeIDs)
}

func (c *Client) UpdateTask(ctx context.Context, task *Task, body generated.UpdateTask) (Response[generated.Task], error) {
	return request[generated.Task](ctx, c, http.MethodPut, task.path(), body)
}

func (p Project) Tasks(ctx context.Context) (Response[generated.TaskList], error) {
	return request[generated.TaskList](ctx, p.client, http.MethodGet, p.path+"/tasks", nil)
}

func (p Project) ExpectInvalidAssignee(t testing.TB, body generated.CreateTask) {
	t.Helper()

	p.client.expectStatus(t, http.MethodPost, p.path+"/tasks", body, http.StatusBadRequest)
}
