package task

import (
	"context"
	"fmt"

	"github.com/stephenafamo/bob"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/task"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
)

func (r *Postgres) AddTaskAssignee(ctx context.Context, projectID, taskID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.AddTaskAssignee(projectID, taskID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build add task assignee query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapError(fmt.Errorf("add task assignee: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}

func (r *Postgres) DeleteTaskAssignee(ctx context.Context, projectID, taskID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteTaskAssignee(projectID, taskID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build delete task assignee query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapDeleteError(fmt.Errorf("delete task assignee: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}

func (r *Postgres) DeleteProjectAssignees(ctx context.Context, projectID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteProjectAssignees(projectID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build delete project assignees query: %w", err))
	}

	if _, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...); err != nil {
		return postgres.MapError(fmt.Errorf("delete project assignees: %w", err))
	}

	return nil
}

func (r *Postgres) DeleteWorkspaceAssignees(ctx context.Context, workspaceID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteWorkspaceAssignees(workspaceID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build delete workspace assignees query: %w", err))
	}

	if _, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...); err != nil {
		return postgres.MapError(fmt.Errorf("delete workspace assignees: %w", err))
	}

	return nil
}
