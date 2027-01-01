package task

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

func (u *Usecase) Watch(ctx context.Context, projectID, taskID int) error {
	userID, err := watcherID(ctx, projectID)
	if err != nil {
		return err
	}

	return u.tasks.WatchTask(ctx, projectID, taskID, userID)
}

func (u *Usecase) Unwatch(ctx context.Context, projectID, taskID int) error {
	userID, err := watcherID(ctx, projectID)
	if err != nil {
		return err
	}

	return u.tasks.UnwatchTask(ctx, projectID, taskID, userID)
}

func watcherID(ctx context.Context, projectID int) (int, error) {
	if err := access.Project(projectID).RequireTaskView(ctx); err != nil {
		return 0, err
	}

	id, ok := usercontext.UserID(ctx)
	if !ok {
		return 0, domain.ErrUnauthorized
	}

	return id, nil
}
