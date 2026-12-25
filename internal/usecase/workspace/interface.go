package workspace

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type workspaceRepository interface {
	GetWorkspace(ctx context.Context, workspaceID int) (domain.Workspace, error)
	ListWorkspaces(ctx context.Context, limit int, offset int) ([]domain.Workspace, error)
	UpdateWorkspace(ctx context.Context, workspace domain.Workspace) (domain.Workspace, error)
	DeleteWorkspace(ctx context.Context, workspaceID int) error
}

type memberRepository interface {
	ListWorkspaceMembers(ctx context.Context, workspaceID, limit, offset int) ([]int, error)
	AddWorkspaceMember(ctx context.Context, workspaceID, userID int) error
	DeleteWorkspaceMember(ctx context.Context, workspaceID, userID int) error
}
