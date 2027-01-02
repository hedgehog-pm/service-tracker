package taskattachment

import (
	"context"
	"fmt"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/taskattachment"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
)

func (r *Postgres) DeleteTaskAttachment(ctx context.Context, projectID, taskID int, id string) error {
	count, err := r.exec(ctx, bobgen.DeleteTaskAttachment(projectID, taskID, id))
	if err != nil {
		return err
	}

	if count == 0 {
		return domain.ErrTaskAttachmentNotFound
	}

	return nil
}

func (r *Postgres) DeleteTaskAttachments(ctx context.Context, taskID int) error {
	_, err := r.exec(ctx, bobgen.DeleteTaskAttachments(taskID))
	return err
}

func (r *Postgres) DeleteProjectAttachments(ctx context.Context, projectID int) error {
	_, err := r.exec(ctx, bobgen.DeleteProjectAttachments(projectID))
	return err
}

func (r *Postgres) QueueObjectDeletion(ctx context.Context, key string, availableAt time.Time) error {
	_, err := r.exec(ctx, bobgen.QueueObjectDeletion(key, availableAt))
	return err
}

func (r *Postgres) FinishObjectDeletion(ctx context.Context, key string) error {
	_, err := r.exec(ctx, bobgen.FinishObjectDeletion(key))
	return err
}

func (r *Postgres) PendingObjectDeletions(ctx context.Context, limit int) ([]string, error) {
	q := bobgen.PendingObjectDeletions(limit)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("build pending object deletions query: %w", err))
	}

	keys, err := pgxscan.All(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("claim pending object deletions: %w", err))
	}

	return keys, nil
}

func (r *Postgres) exec(ctx context.Context, q bob.Query) (int64, error) {
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, postgres.MapError(fmt.Errorf("build attachment deletion query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return 0, postgres.MapDeleteError(fmt.Errorf("update attachment deletion queue: %w", err))
	}

	return result.RowsAffected(), nil
}
