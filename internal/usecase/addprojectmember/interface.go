package addprojectmember

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type projectRepository interface {
	GetProject(ctx context.Context, projectID int) (domain.Project, error)
	AddProjectMember(ctx context.Context, projectID, userID int) error
}

type workspaceRepository interface {
	AddWorkspaceMember(ctx context.Context, workspaceID, userID int) error
}

type transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}
