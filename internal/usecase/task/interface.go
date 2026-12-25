package task

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type taskRepository interface {
	GetTask(ctx context.Context, projectID, taskID int) (domain.Task, error)
	DeleteTask(ctx context.Context, projectID, taskID int) error
	AddTaskAssignee(ctx context.Context, projectID, taskID, userID int) error
	DeleteTaskAssignee(ctx context.Context, projectID, taskID, userID int) error
}
