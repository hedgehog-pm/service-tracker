package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/project"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
)

func (r *Postgres) ListProjectMembers(ctx context.Context, projectID, limit, offset int) ([]int, error) {
	q := bobgen.ListProjectMembers(offset, limit, projectID)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("build project members query: %w", err))
	}

	members, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrProjectNotFound
	}

	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("list project members: %w", err))
	}

	return members, nil
}

func (r *Postgres) AddProjectMember(ctx context.Context, projectID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.AddProjectMember(projectID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build add project member query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapError(fmt.Errorf("add project member: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrProjectNotFound
	}

	return nil
}

func (r *Postgres) DeleteProjectMember(ctx context.Context, projectID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteProjectMember(projectID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build delete project member query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapDeleteError(fmt.Errorf("delete project member: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrProjectNotFound
	}

	return nil
}

func (r *Postgres) LockProjectMember(ctx context.Context, projectID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.LockProjectMember(projectID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build lock project member query: %w", err))
	}

	if _, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...); err != nil {
		return postgres.MapError(fmt.Errorf("lock project member: %w", err))
	}

	return nil
}

func (r *Postgres) LockWorkspaceProjectMembers(ctx context.Context, workspaceID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.LockWorkspaceProjectMembers(workspaceID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build lock workspace project members query: %w", err))
	}

	if _, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...); err != nil {
		return postgres.MapError(fmt.Errorf("lock workspace project members: %w", err))
	}

	return nil
}

func (r *Postgres) DeleteWorkspaceProjectMembers(ctx context.Context, workspaceID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteWorkspaceProjectMembers(workspaceID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build delete workspace project members query: %w", err))
	}

	if _, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...); err != nil {
		return postgres.MapError(fmt.Errorf("delete workspace project members: %w", err))
	}

	return nil
}
