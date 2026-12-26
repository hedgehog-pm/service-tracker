package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/samber/lo"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/project"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/project"
)

func (r *Postgres) InsertProject(
	ctx context.Context,
	value domain.Project,
) (domain.Project, error) {
	q := bobgen.InsertProject([]bobgen.InsertProject_Rows{{
		WorkspaceID:      value.WorkspaceID,
		Key:              value.Key,
		Name:             value.Name,
		NextNumber:       value.NextNumber,
		WorkflowSchemeID: value.WorkflowSchemeID,
		PrioritySchemeID: value.PrioritySchemeID,
	}})

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.Project{}, postgres.MapError(
			fmt.Errorf("build insert project query: %w", err),
		)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if err != nil {
		return domain.Project{}, postgres.MapError(fmt.Errorf("insert project: %w", err))
	}

	return projectToDomain(row), nil
}

func (r *Postgres) GetProject(ctx context.Context, id int) (domain.Project, error) {
	q := bobgen.GetProject(id)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.Project{}, postgres.MapError(
			fmt.Errorf("build get project query: %w", err),
		)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Project{}, domain.ErrProjectNotFound
	}

	if err != nil {
		return domain.Project{}, postgres.MapError(fmt.Errorf("get project: %w", err))
	}

	return projectToDomain(row), nil
}

func (r *Postgres) UpdateProject(
	ctx context.Context,
	value domain.Project,
) (domain.Project, error) {
	q := bobgen.UpdateProject(value.Name, value.ID)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return domain.Project{}, postgres.MapError(
			fmt.Errorf("build update project query: %w", err),
		)
	}

	row, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Project{}, domain.ErrProjectNotFound
	}

	if err != nil {
		return domain.Project{}, postgres.MapError(fmt.Errorf("update project: %w", err))
	}

	return projectToDomain(row), nil
}

func (r *Postgres) ListProjects(ctx context.Context, params project.Query) ([]domain.Project, error) {
	q := bobgen.ListProjects(params.IDs, params.Offset, params.Limit)

	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("build projects query: %w", err))
	}

	rows, err := pgxscan.All(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if err != nil {
		return nil, postgres.MapError(fmt.Errorf("list projects: %w", err))
	}

	items := lo.Map(rows, func(row bobgen.ListProjectsRow, _ int) domain.Project {
		return projectToDomain(row)
	})

	return items, nil
}

func (r *Postgres) DeleteProject(ctx context.Context, id int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteProject(id))
	if err != nil {
		return postgres.MapError(fmt.Errorf("build delete project query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapDeleteError(fmt.Errorf("delete project: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrProjectNotFound
	}

	return nil
}
