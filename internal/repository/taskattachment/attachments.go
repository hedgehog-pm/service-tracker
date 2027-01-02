package taskattachment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/taskattachment"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskattachment"
)

func (r *Postgres) InsertTaskAttachment(ctx context.Context, projectID int, attachment domain.TaskAttachment) error {
	q := bobgen.InsertTaskAttachment(
		projectID,
		attachment.TaskID,
		attachment.ID,
		attachment.AuthorID,
		attachment.Name,
		int(attachment.Size),
		attachment.CreatedAt,
	)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return postgres.MapError(fmt.Errorf("build insert task attachment query: %w", err))
	}

	inserted, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrTaskNotFound
	}

	if err != nil {
		return postgres.MapError(fmt.Errorf("insert task attachment: %w", err))
	}

	if !inserted {
		return domain.NewError(domain.CodeConflict, "attachment upload expired")
	}

	return nil
}

func (r *Postgres) GetTaskAttachment(
	ctx context.Context, projectID, taskID int, id string,
) (domain.TaskAttachment, error) {
	q := bobgen.GetTaskAttachment(projectID, taskID, id)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.TaskAttachment{}, postgres.MapError(fmt.Errorf("build get task attachment query: %w", err))
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.TaskAttachment{}, domain.ErrTaskAttachmentNotFound
	}

	if err != nil {
		return domain.TaskAttachment{}, postgres.MapError(fmt.Errorf("get task attachment: %w", err))
	}

	return domain.TaskAttachment{
		ID:        row.ID,
		TaskID:    row.TaskID,
		AuthorID:  row.AuthorID,
		Name:      row.Name,
		Size:      int64(row.Size),
		CreatedAt: row.CreatedAt,
	}, nil
}

func (r *Postgres) ListTaskAttachments(
	ctx context.Context, params taskattachment.Query,
) ([]domain.TaskAttachment, error) {
	q := bobgen.ListTaskAttachments(params.ProjectID, params.TaskID, params.Offset, params.Limit)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("build list task attachments query: %w", err))
	}

	rows, err := pgxscan.All(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("list task attachments: %w", err))
	}

	if len(rows) == 0 {
		return nil, domain.ErrTaskNotFound
	}

	attachments := make([]domain.TaskAttachment, 0, len(rows))
	for _, row := range rows {
		if !row.ID.Valid {
			continue
		}

		attachments = append(attachments, domain.TaskAttachment{
			ID:        row.ID.V,
			TaskID:    row.TaskID,
			AuthorID:  row.AuthorID.V,
			Name:      row.Name.V,
			Size:      int64(row.Size.V),
			CreatedAt: row.CreatedAt.V,
		})
	}

	return attachments, nil
}
