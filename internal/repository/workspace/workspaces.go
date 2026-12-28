package workspace

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/samber/lo"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/workspace"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/workspace"
)

func (r *Postgres) InsertWorkspace(
	ctx context.Context,
	value domain.Workspace,
) (domain.Workspace, error) {
	q := bobgen.InsertWorkspace([]bobgen.InsertWorkspace_Rows{{
		Name: []string{value.Name},
	}})

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.Workspace{}, postgres.MapError(
			fmt.Errorf("build insert workspace query: %w", err),
		)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if err != nil {
		return domain.Workspace{}, postgres.MapError(fmt.Errorf("insert workspace: %w", err))
	}

	return workspaceToDomain(row), nil
}

func (r *Postgres) GetWorkspace(ctx context.Context, id int) (domain.Workspace, error) {
	q := bobgen.GetWorkspace(id)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.Workspace{}, postgres.MapError(
			fmt.Errorf("build get workspace query: %w", err),
		)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Workspace{}, domain.ErrWorkspaceNotFound
	}

	if err != nil {
		return domain.Workspace{}, postgres.MapError(fmt.Errorf("get workspace: %w", err))
	}

	return workspaceToDomain(row), nil
}

func (r *Postgres) UpdateWorkspace(
	ctx context.Context,
	value domain.Workspace,
) (domain.Workspace, error) {
	q := bobgen.UpdateWorkspace(value.Name, value.ID)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.Workspace{}, postgres.MapError(
			fmt.Errorf("build update workspace query: %w", err),
		)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Workspace{}, domain.ErrWorkspaceNotFound
	}

	if err != nil {
		return domain.Workspace{}, postgres.MapError(fmt.Errorf("update workspace: %w", err))
	}

	return workspaceToDomain(row), nil
}

func (r *Postgres) ListWorkspaces(ctx context.Context, params workspace.Query) ([]domain.Workspace, error) {
	q := bobgen.ListWorkspaces(params.IDs, params.Offset, params.Limit)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("build workspaces query: %w", err))
	}

	rows, err := pgxscan.All(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("list workspaces: %w", err))
	}

	items := lo.Map(rows, func(row bobgen.ListWorkspacesRow, _ int) domain.Workspace {
		return workspaceToDomain(row)
	})

	return items, nil
}

func (r *Postgres) DeleteWorkspace(ctx context.Context, id int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteWorkspace(id))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build delete workspace query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapDeleteError(fmt.Errorf("delete workspace: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrWorkspaceNotFound
	}

	return nil
}
