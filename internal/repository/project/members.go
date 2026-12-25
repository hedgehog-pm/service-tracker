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
		return nil, postgres.MapError(ctx, fmt.Errorf("build project members query: %w", err))
	}

	members, err := pgxscan.One(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrProjectNotFound
	}

	if err != nil {
		return nil, postgres.MapError(ctx, fmt.Errorf("list project members: %w", err))
	}

	return members, nil
}

func (r *Postgres) AddProjectMember(ctx context.Context, projectID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.AddProjectMember(projectID, userID))
	if err != nil {
		return postgres.MapError(ctx, fmt.Errorf("build add project member query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapError(ctx, fmt.Errorf("add project member: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrProjectNotFound
	}

	return nil
}

func (r *Postgres) DeleteProjectMember(ctx context.Context, projectID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteProjectMember(projectID, userID))
	if err != nil {
		return postgres.MapError(ctx, fmt.Errorf("build delete project member query: %w", err))
	}

	result, err := postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapDeleteError(ctx, fmt.Errorf("delete project member: %w", err))
	}

	if result.RowsAffected() == 0 {
		return domain.ErrProjectNotFound
	}

	return nil
}
