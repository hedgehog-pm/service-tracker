package taskcomment

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type commentRepository interface {
	GetTaskComment(ctx context.Context, projectID, taskID, commentID int) (domain.TaskComment, error)
	ListTaskComments(ctx context.Context, query Query) ([]ListItem, error)
	InsertTaskComment(ctx context.Context, params CreateParams, authorID int) (domain.TaskComment, error)
	UpdateTaskComment(ctx context.Context, params UpdateParams, authorID int) (domain.TaskComment, error)
}
