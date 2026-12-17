package workspace

import (
	"context"
	"fmt"

	"github.com/samber/lo"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/workspace"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
)

func (r *Postgres) ListWorkspaceMembers(ctx context.Context, workspaceID, limit, offset int) ([]int, error) {
	q := bobgen.ListWorkspaceMembers(workspaceID, offset, limit)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return nil, postgres.MapError(ctx, fmt.Errorf("build workspace members query: %w", err))
	}

	rows, err := pgxscan.All(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if err != nil {
		return nil, postgres.MapError(ctx, fmt.Errorf("list workspace members: %w", err))
	}

	return lo.Map(rows, func(row bobgen.ListWorkspaceMembersRow, _ int) int {
		return row.UserID
	}), nil
}

func (r *Postgres) AddWorkspaceMember(ctx context.Context, workspaceID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.AddWorkspaceMember(userID, workspaceID))
	if err != nil {
		return postgres.MapError(ctx, fmt.Errorf("build add workspace member query: %w", err))
	}

	_, err = postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapError(ctx, fmt.Errorf("add workspace member: %w", err))
	}

	return nil
}

func (r *Postgres) DeleteWorkspaceMember(ctx context.Context, workspaceID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteWorkspaceMember(workspaceID, userID))
	if err != nil {
		return postgres.MapError(ctx, fmt.Errorf("build delete workspace member query: %w", err))
	}

	_, err = postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapDeleteError(ctx, fmt.Errorf("delete workspace member: %w", err))
	}

	return nil
}
