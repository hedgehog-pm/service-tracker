package deletetask

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type taskRepository interface {
	DetachSubtasks(ctx context.Context, projectID, taskID int) error
	DeleteTaskWatchers(ctx context.Context, taskID int) error
	GetTaskForUpdate(ctx context.Context, projectID, taskID int) (domain.Task, error)
	DeleteTask(ctx context.Context, projectID, taskID int) error
}

type commentRepository interface {
	DeleteTaskComments(ctx context.Context, taskID int) error
}

type attachmentRepository interface {
	DeleteTaskAttachments(ctx context.Context, taskID int) error
}

type transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}
