package project

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type projectRepository interface {
	GetProject(ctx context.Context, projectID int) (domain.Project, error)
	ListProjects(ctx context.Context, limit int, offset int) ([]domain.Project, error)
	UpdateProject(ctx context.Context, project domain.Project) (domain.Project, error)
	DeleteProject(ctx context.Context, projectID int) error
}

type memberRepository interface {
	ListProjectMembers(ctx context.Context, projectID, limit, offset int) ([]int, error)
	AddProjectMember(ctx context.Context, projectID, userID int) error
	DeleteProjectMember(ctx context.Context, projectID, userID int) error
}
