package deleteobjects

import (
	"context"
	"errors"
	"time"
)

type Usecase struct {
	queue   queue
	objects objectStore
}

func New(q queue, objects objectStore) *Usecase {
	return &Usecase{queue: q, objects: objects}
}

func (u *Usecase) Do(ctx context.Context) error {
	keys, err := u.queue.PendingObjectDeletions(ctx, 10)
	if err != nil {
		return err
	}

	var failures []error

	for _, key := range keys {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if err := u.remove(ctx, key); err != nil {
			failures = append(failures, err)
		}
	}

	return errors.Join(failures...)
}

func (u *Usecase) remove(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := u.objects.Delete(ctx, key); err != nil {
		return err
	}

	return u.queue.FinishObjectDeletion(ctx, key)
}
