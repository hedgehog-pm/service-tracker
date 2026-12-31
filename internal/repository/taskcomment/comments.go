package taskcomment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/taskcomment"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskcomment"
)

func (r *Postgres) GetTaskComment(ctx context.Context, projectID, taskID, commentID int) (domain.TaskComment, error) {
	q := bobgen.GetTaskComment(projectID, taskID, commentID)
	return r.one(ctx, q, q.Scanner, domain.ErrTaskCommentNotFound)
}

func (r *Postgres) InsertTaskComment(ctx context.Context, params taskcomment.CreateParams, authorID int) (domain.TaskComment, error) {
	q := bobgen.InsertTaskComment(authorID, params.ReplyToID, params.Body, time.Now().UTC(), params.ProjectID, params.TaskID)
	if params.ReplyToID != nil {
		return r.one(ctx, q, q.Scanner, domain.ErrTaskCommentNotFound)
	}

	return r.one(ctx, q, q.Scanner, domain.ErrTaskNotFound)
}

func (r *Postgres) UpdateTaskComment(ctx context.Context, params taskcomment.UpdateParams, authorID int) (domain.TaskComment, error) {
	q := bobgen.UpdateTaskComment(params.Body, time.Now().UTC(), params.ProjectID, params.TaskID, params.CommentID, authorID)
	return r.one(ctx, q, q.Scanner, domain.ErrTaskCommentNotFound)
}

func (r *Postgres) one(ctx context.Context, q bob.Query, mapper scan.Mapper[bobgen.GetTaskCommentRow], notFound error) (domain.TaskComment, error) {
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.TaskComment{}, postgres.MapError(fmt.Errorf("build task comment query: %w", err))
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), mapper, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.TaskComment{}, notFound
	}

	if err != nil {
		return domain.TaskComment{}, postgres.MapError(fmt.Errorf("query task comment: %w", err))
	}

	return domain.TaskComment{
		ID:        row.ID,
		TaskID:    row.TaskID,
		AuthorID:  row.AuthorID,
		ReplyToID: nullToPointer(row.ReplyToID),
		Body:      nullToPointer(row.Body),
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *Postgres) ListTaskComments(ctx context.Context, params taskcomment.Query) ([]taskcomment.ListItem, error) {
	q := bobgen.ListTaskComments(params.TaskID, params.Offset, params.Limit, params.ProjectID)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("build list task comments query: %w", err))
	}

	rows, err := pgxscan.All(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("list task comments: %w", err))
	}

	if len(rows) == 0 {
		return nil, domain.ErrTaskNotFound
	}

	items := make([]taskcomment.ListItem, 0, len(rows))
	for _, row := range rows {
		if !row.ID.Valid {
			continue
		}

		comment := domain.TaskComment{
			ID:        row.ID.V,
			TaskID:    row.TaskID,
			AuthorID:  row.AuthorID.V,
			ReplyToID: nullToPointer(row.ReplyToID),
			Body:      nullToPointer(row.Body),
			CreatedAt: row.CreatedAt.V,
			UpdatedAt: row.UpdatedAt.V,
		}

		item := taskcomment.ListItem{TaskComment: comment}
		if row.ReplyAuthorID.Valid {
			item.ReplyPreview = &taskcomment.Preview{
				AuthorID: row.ReplyAuthorID.V,
				Body:     nullToPointer(row.ReplyBody),
			}
		}

		items = append(items, item)
	}

	return items, nil
}

func nullToPointer[T any](value sql.Null[T]) *T {
	if !value.Valid {
		return nil
	}

	return &value.V
}
