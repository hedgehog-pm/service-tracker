package deleteobjects

import "context"

type queue interface {
	PendingObjectDeletions(ctx context.Context, limit int) ([]string, error)
	FinishObjectDeletion(ctx context.Context, key string) error
}

type objectStore interface {
	Delete(ctx context.Context, key string) error
}
