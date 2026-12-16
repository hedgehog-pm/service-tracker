package workspace

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type workspaceRepository interface {
	InsertWorkspace(ctx context.Context, workspace domain.Workspace) (domain.Workspace, error)
	GetWorkspace(ctx context.Context, workspaceID int) (domain.Workspace, error)
	ListWorkspaces(ctx context.Context, limit int, offset int) ([]domain.Workspace, error)
	UpdateWorkspace(ctx context.Context, workspace domain.Workspace) (domain.Workspace, error)
	DeleteWorkspace(ctx context.Context, workspaceID int) error
	ListWorkspaceMembers(ctx context.Context, workspaceID, limit, offset int) ([]int, error)
	AddWorkspaceMember(ctx context.Context, workspaceID, userID int) error
	DeleteWorkspaceMember(ctx context.Context, workspaceID, userID int) error
}

type transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}
