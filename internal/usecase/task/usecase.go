package task

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
)

type Usecase struct {
	reader taskReader
	tasks  taskRepository
}

func New(tasks taskRepository, reader taskReader) *Usecase {
	return &Usecase{tasks: tasks, reader: reader}
}

func (u *Usecase) Get(ctx context.Context, projectID, taskID int) (Details, error) {
	if err := access.Project(projectID).RequireTaskView(ctx); err != nil {
		return Details{}, err
	}

	return u.reader.GetTaskDetails(ctx, projectID, taskID)
}

func (u *Usecase) SetParent(ctx context.Context, projectID, taskID int, parentID *int) error {
	if err := access.Project(projectID).RequireTaskEdit(ctx); err != nil {
		return err
	}

	return u.tasks.SetTaskParent(ctx, projectID, taskID, parentID)
}

func (u *Usecase) AddAssignee(ctx context.Context, projectID, taskID, userID int) error {
	if err := access.Project(projectID).RequireTaskEdit(ctx); err != nil {
		return err
	}

	return u.tasks.AddTaskAssignee(ctx, projectID, taskID, userID)
}

func (u *Usecase) DeleteAssignee(ctx context.Context, projectID, taskID, userID int) error {
	if err := access.Project(projectID).RequireTaskEdit(ctx); err != nil {
		return err
	}

	return u.tasks.DeleteTaskAssignee(ctx, projectID, taskID, userID)
}
