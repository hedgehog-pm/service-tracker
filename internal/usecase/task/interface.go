package task

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type taskRepository interface {
	WatchTask(ctx context.Context, projectID, taskID, userID int) error
	UnwatchTask(ctx context.Context, projectID, taskID, userID int) error
	GetTask(ctx context.Context, projectID, taskID int) (domain.Task, error)
	AddTaskAssignee(ctx context.Context, projectID, taskID, userID int) error
	DeleteTaskAssignee(ctx context.Context, projectID, taskID, userID int) error
}
