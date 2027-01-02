package uploadattachment

import (
	"context"
	"io"
	"time"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type taskRepository interface {
	GetTask(ctx context.Context, projectID, taskID int) (domain.Task, error)
}

type attachmentRepository interface {
	QueueObjectDeletion(ctx context.Context, key string, availableAt time.Time) error
	InsertTaskAttachment(ctx context.Context, projectID int, attachment domain.TaskAttachment) error
}

type objectStore interface {
	Put(ctx context.Context, key string, body io.Reader, size int64) error
}
