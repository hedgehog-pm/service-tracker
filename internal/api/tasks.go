package api

import (
	"context"

	"github.com/samber/lo"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/createtask"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/deletetask"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/listtasks"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/task"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskdirectory"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/updatetask"
)

type TaskHandler struct {
	directory  *taskdirectory.Usecase
	tasks      *task.Usecase
	deleteTask *deletetask.Usecase
	createTask *createtask.Usecase
	listTasks  *listtasks.Usecase
	updateTask *updatetask.Usecase
}

func NewTaskHandler(
	tasks *task.Usecase,
	deleteTask *deletetask.Usecase,
	createTask *createtask.Usecase,
	listTasks *listtasks.Usecase,
	directory *taskdirectory.Usecase,
	updateTask *updatetask.Usecase,
) *TaskHandler {
	return &TaskHandler{
		directory:  directory,
		tasks:      tasks,
		deleteTask: deleteTask,
		createTask: createTask,
		listTasks:  listTasks,
		updateTask: updateTask,
	}
}

func (h *TaskHandler) CreateTask(
	ctx context.Context,
	request generated.CreateTaskRequestObject,
) (generated.CreateTaskResponseObject, error) {
	body := request.Body

	params := createtask.Params{
		ProjectID:       request.ProjectID,
		AssigneeIDs:     lo.FromPtr(body.AssigneeIDs),
		Title:           body.Title,
		Description:     lo.FromPtr(body.Description),
		ModuleID:        body.ModuleID,
		TaskTypeID:      body.TaskTypeID,
		PriorityID:      body.PriorityID,
		EstimateSeconds: body.EstimateSeconds,
		DueDate:         dateToDomain(body.DueDate),
	}

	task, err := h.createTask.Do(ctx, params)
	if err != nil {
		return nil, err
	}

	return generated.CreateTask201JSONResponse(taskToAPI(task)), nil
}

func (h *TaskHandler) GetTask(
	ctx context.Context,
	request generated.GetTaskRequestObject,
) (generated.GetTaskResponseObject, error) {
	task, err := h.tasks.Get(ctx, request.ProjectID, request.TaskID)
	if err != nil {
		return nil, err
	}

	return generated.GetTask200JSONResponse(taskToAPI(task)), nil
}

func (h *TaskHandler) ListTasks(
	ctx context.Context,
	request generated.ListTasksRequestObject,
) (generated.ListTasksResponseObject, error) {
	limit, offset := *request.Params.Limit, *request.Params.Offset

	tasks, err := h.listTasks.Do(ctx, listtasks.Query{
		ProjectID:  request.ProjectID,
		StatusID:   request.Params.StatusID,
		ModuleID:   request.Params.ModuleID,
		TaskTypeID: request.Params.TaskTypeID,
		PriorityID: request.Params.PriorityID,
		CreatedBy:  request.Params.CreatedBy,
		AssigneeID: request.Params.AssigneeID,
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		return nil, err
	}

	items := lo.Map(tasks, func(task domain.Task, _ int) generated.Task {
		return taskToAPI(task)
	})

	return generated.ListTasks200JSONResponse(generated.TaskList{
		Items:  items,
		Limit:  limit,
		Offset: offset,
	}), nil
}

func (h *TaskHandler) UpdateTask(
	ctx context.Context,
	request generated.UpdateTaskRequestObject,
) (generated.UpdateTaskResponseObject, error) {
	body := request.Body

	task, err := h.updateTask.Do(ctx, request.ProjectID, request.TaskID, domain.TaskFields{
		Title:           body.Title,
		Description:     body.Description,
		PriorityID:      body.PriorityID,
		ModuleID:        body.ModuleID,
		EstimateSeconds: body.EstimateSeconds,
		DueDate:         dateToDomain(body.DueDate),
	})
	if err != nil {
		return nil, err
	}

	return generated.UpdateTask200JSONResponse(taskToAPI(task)), nil
}

func (h *TaskHandler) DeleteTask(
	ctx context.Context,
	request generated.DeleteTaskRequestObject,
) (generated.DeleteTaskResponseObject, error) {
	if err := h.deleteTask.Do(ctx, request.ProjectID, request.TaskID); err != nil {
		return nil, err
	}

	return generated.DeleteTask204Response{}, nil
}

func (h *TaskHandler) AddTaskAssignee(
	ctx context.Context,
	request generated.AddTaskAssigneeRequestObject,
) (generated.AddTaskAssigneeResponseObject, error) {
	if err := h.tasks.AddAssignee(ctx, request.ProjectID, request.TaskID, request.UserID); err != nil {
		return nil, err
	}

	return generated.AddTaskAssignee204Response{}, nil
}

func (h *TaskHandler) DeleteTaskAssignee(
	ctx context.Context,
	request generated.DeleteTaskAssigneeRequestObject,
) (generated.DeleteTaskAssigneeResponseObject, error) {
	if err := h.tasks.DeleteAssignee(ctx, request.ProjectID, request.TaskID, request.UserID); err != nil {
		return nil, err
	}

	return generated.DeleteTaskAssignee204Response{}, nil
}
