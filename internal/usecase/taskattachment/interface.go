package taskattachment

import (
	"context"
	"io"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type attachmentRepository interface {
	ListTaskAttachments(ctx context.Context, params Query) ([]domain.TaskAttachment, error)
	GetTaskAttachment(ctx context.Context, projectID, taskID int, id string) (domain.TaskAttachment, error)
	DeleteTaskAttachment(ctx context.Context, projectID, taskID int, id string) error
}

type objectStore interface {
	Open(ctx context.Context, key string) (io.ReadCloser, error)
}
