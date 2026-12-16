package task

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type Usecase struct {
	tasks taskRepository
}

func New(tasks taskRepository) *Usecase {
	return &Usecase{tasks: tasks}
}

func (u *Usecase) Get(ctx context.Context, projectID, taskID int) (domain.Task, error) {
	return u.tasks.GetTask(ctx, projectID, taskID)
}

func (u *Usecase) Delete(ctx context.Context, projectID, taskID int) error {
	return u.tasks.DeleteTask(ctx, projectID, taskID)
}

func (u *Usecase) AddAssignee(ctx context.Context, projectID, taskID, userID int) error {
	if _, err := u.tasks.GetTask(ctx, projectID, taskID); err != nil {
		return err
	}

	return u.tasks.AddTaskAssignee(ctx, projectID, taskID, userID)
}

func (u *Usecase) DeleteAssignee(ctx context.Context, projectID, taskID, userID int) error {
	if _, err := u.tasks.GetTask(ctx, projectID, taskID); err != nil {
		return err
	}

	return u.tasks.DeleteTaskAssignee(ctx, projectID, taskID, userID)
}
