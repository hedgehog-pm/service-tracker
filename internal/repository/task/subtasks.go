package task

import (
	"context"
	"fmt"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/task"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/task"
)

func (r *Postgres) GetTaskDetails(ctx context.Context, projectID, taskID int) (task.Details, error) {
	value, err := r.GetTask(ctx, projectID, taskID)
	if err != nil {
		return task.Details{}, err
	}

	q := bobgen.ListTaskPreviews(projectID, taskID, pointerToNull(value.ParentID))

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return task.Details{}, postgres.MapError(fmt.Errorf("build task previews query: %w", err))
	}

	rows, err := pgxscan.All(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if err != nil {
		return task.Details{}, postgres.MapError(fmt.Errorf("list task previews: %w", err))
	}

	details := task.Details{Task: value}

	for _, row := range rows {
		preview := task.Preview{
			ID:    row.ID,
			Key:   row.TaskKey,
			Title: row.Title,
			Status: domain.Status{
				ID:       row.StatusID,
				Name:     row.StatusName,
				Category: row.StatusCategory,
			},
		}

		if value.ParentID != nil && row.ID == *value.ParentID {
			details.Parent = &preview
		}

		if row.ParentID.Valid && row.ParentID.V == taskID {
			details.Subtasks = append(details.Subtasks, preview)
		}
	}

	return details, nil
}

func (r *Postgres) SetTaskParent(ctx context.Context, projectID, taskID int, parentID *int) error {
	q := bobgen.SetTaskParent(pointerToNull(parentID), projectID, taskID)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return postgres.MapError(fmt.Errorf("build set task parent query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapError(fmt.Errorf("set task parent: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}

func (r *Postgres) DetachSubtasks(ctx context.Context, projectID, taskID int) error {
	query, args, err := bob.Build(ctx, bobgen.DetachSubtasks(projectID, taskID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build detach subtasks query: %w", err))
	}

	if _, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...); err != nil {
		return postgres.MapError(fmt.Errorf("detach subtasks: %w", err))
	}

	return nil
}
