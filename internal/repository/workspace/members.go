package workspace

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/workspace"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
)

func (r *Postgres) ListWorkspaceMembers(ctx context.Context, workspaceID, limit, offset int) ([]int, error) {
	q := bobgen.ListWorkspaceMembers(offset, limit, workspaceID)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("build workspace members query: %w", err))
	}

	members, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrWorkspaceNotFound
	}

	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("list workspace members: %w", err))
	}

	return members, nil
}

func (r *Postgres) AddWorkspaceMember(ctx context.Context, workspaceID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.AddWorkspaceMember(workspaceID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build add workspace member query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapError(fmt.Errorf("add workspace member: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrWorkspaceNotFound
	}

	return nil
}

func (r *Postgres) DeleteWorkspaceMember(ctx context.Context, workspaceID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteWorkspaceMember(workspaceID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build delete workspace member query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapDeleteError(fmt.Errorf("delete workspace member: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrWorkspaceNotFound
	}

	return nil
}

func (r *Postgres) LockWorkspaceMember(ctx context.Context, workspaceID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.LockWorkspaceMember(workspaceID, userID))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build lock workspace member query: %w", err))
	}

	if _, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...); err != nil {
		return postgres.MapError(fmt.Errorf("lock workspace member: %w", err))
	}

	return nil
}
