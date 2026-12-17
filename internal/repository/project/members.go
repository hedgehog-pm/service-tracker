package project

import (
	"context"
	"fmt"

	"github.com/samber/lo"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/scan/pgxscan"

	bobgen "github.com/hedgehog-pm/service-tracker/internal/generated/bob/project"
	"github.com/hedgehog-pm/service-tracker/internal/storage/postgres"
)

func (r *Postgres) ListProjectMembers(ctx context.Context, projectID, limit, offset int) ([]int, error) {
	q := bobgen.ListProjectMembers(projectID, offset, limit)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return nil, postgres.MapError(ctx, fmt.Errorf("build project members query: %w", err))
	}

	rows, err := pgxscan.All(ctx, postgres.Executor(ctx, r.db), q.Scanner, query, args...)
	if err != nil {
		return nil, postgres.MapError(ctx, fmt.Errorf("list project members: %w", err))
	}

	return lo.Map(rows, func(row bobgen.ListProjectMembersRow, _ int) int {
		return row.UserID
	}), nil
}

func (r *Postgres) AddProjectMember(ctx context.Context, projectID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.AddProjectMember(userID, projectID))
	if err != nil {
		return postgres.MapError(ctx, fmt.Errorf("build add project member query: %w", err))
	}

	_, err = postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapError(ctx, fmt.Errorf("add project member: %w", err))
	}

	return nil
}

func (r *Postgres) DeleteProjectMember(ctx context.Context, projectID, userID int) error {
	query, args, err := bob.Build(ctx, bobgen.DeleteProjectMember(projectID, userID))
	if err != nil {
		return postgres.MapError(ctx, fmt.Errorf("build delete project member query: %w", err))
	}

	_, err = postgres.Executor(ctx, r.db).Exec(ctx, query, args...)
	if err != nil {
		return postgres.MapDeleteError(ctx, fmt.Errorf("delete project member: %w", err))
	}

	return nil
}
