package taskcomment

import (
	"context"
	"fmt"

	"github.com/stephenafamo/bob"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/taskcomment"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
)

func (r *Postgres) ClearTaskComment(ctx context.Context, projectID, taskID, commentID int) error {
	count, err := r.exec(ctx, bobgen.ClearTaskComment(projectID, taskID, commentID))
	if err != nil {
		return err
	}

	if count == 0 {
		return domain.ErrTaskCommentNotFound
	}

	return nil
}

func (r *Postgres) DeleteUnreferencedComment(ctx context.Context, commentID int) error {
	_, err := r.exec(ctx, bobgen.DeleteUnreferencedComment(commentID))
	return err
}

func (r *Postgres) DeleteTaskComments(ctx context.Context, taskID int) error {
	_, err := r.exec(ctx, bobgen.DeleteTaskComments(taskID))
	return err
}

func (r *Postgres) DeleteProjectComments(ctx context.Context, projectID int) error {
	_, err := r.exec(ctx, bobgen.DeleteProjectComments(projectID))
	return err
}

func (r *Postgres) exec(ctx context.Context, q bob.Query) (int64, error) {
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, postgres.MapError(fmt.Errorf("build delete task comments query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return 0, postgres.MapDeleteError(fmt.Errorf("delete task comments: %w", err))
	}

	return result.RowsAffected(), nil
}
