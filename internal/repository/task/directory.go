package task

import (
	"context"
	"fmt"

	"github.com/samber/lo"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/task"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskdirectory"
)

func (r *Postgres) ListTaskDirectory(
	ctx context.Context, projectIDs []int, userID int, query taskdirectory.Query,
) ([]taskdirectory.Item, error) {
	q := bobgen.ListTaskDirectory(
		userID,
		projectIDs,
		query.Scope,
		query.WorkspaceID,
		query.AssigneeID,
		query.StatusID,
		query.Search,
		query.Offset,
		query.Limit,
	)

	statement, args, err := bob.Build(ctx, q)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("build task directory query: %w", err))
	}

	rows, err := pgxscan.All(ctx, postgres.Executor(ctx, r.db), q.Scanner, statement, args...)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("read task directory: %w", err))
	}

	return lo.Map(rows, func(row bobgen.ListTaskDirectoryRow, _ int) taskdirectory.Item {
		return taskdirectory.Item{
			ID:          row.ID,
			ParentID:    nullToPointer(row.ParentID),
			ProjectID:   row.ProjectID,
			ProjectName: row.ProjectName,
			Key:         row.TaskKey,
			Title:       row.Title,
			CreatedBy:   nullToPointer(row.CreatedBy),
			AssigneeIDs: row.AssigneeIds,
			DueDate:     nullToPointer(row.DueDate),
			Status: domain.Status{
				ID:       row.StatusID,
				Name:     row.StatusName,
				Category: row.StatusCategory,
			},
			Priority: domain.Priority{
				ID:       row.PriorityID,
				Name:     row.PriorityName,
				Position: row.PriorityPosition,
			},
			Watching: row.Watching,
		}
	}), nil
}

func (r *Postgres) WatchTask(ctx context.Context, projectID, taskID, userID int) error {
	return r.updateWatcher(ctx, bobgen.WatchTask(projectID, taskID, userID))
}

func (r *Postgres) UnwatchTask(ctx context.Context, projectID, taskID, userID int) error {
	return r.updateWatcher(ctx, bobgen.UnwatchTask(projectID, taskID, userID))
}

func (r *Postgres) updateWatcher(ctx context.Context, q bob.Query) error {
	count, err := r.execWatchers(ctx, q)
	if err != nil {
		return err
	}

	if count == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}

func (r *Postgres) DeleteTaskWatchers(ctx context.Context, taskID int) error {
	_, err := r.execWatchers(ctx, bobgen.DeleteTaskWatchers(taskID))
	return err
}

func (r *Postgres) DeleteProjectWatchers(ctx context.Context, projectID int) error {
	_, err := r.execWatchers(ctx, bobgen.DeleteProjectWatchers(projectID))
	return err
}

func (r *Postgres) execWatchers(ctx context.Context, q bob.Query) (int64, error) {
	statement, args, err := bob.Build(ctx, q)
	if err != nil {
		return 0, postgres.MapError(fmt.Errorf("build task watchers query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, statement, args...)
	if err != nil {
		return 0, postgres.MapError(fmt.Errorf("update task watchers: %w", err))
	}

	return result.RowsAffected(), nil
}
