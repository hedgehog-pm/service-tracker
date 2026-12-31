package deletetaskcomment

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type commentRepository interface {
	GetTaskComment(ctx context.Context, projectID, taskID, commentID int) (domain.TaskComment, error)
	ClearTaskComment(ctx context.Context, projectID, taskID, commentID int) error
	DeleteUnreferencedComment(ctx context.Context, commentID int) error
}

type transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}
