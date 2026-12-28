package createworkspace

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type workspaceRepository interface {
	InsertWorkspace(ctx context.Context, workspace domain.Workspace) (domain.Workspace, error)
	AddWorkspaceMember(ctx context.Context, workspaceID, userID int) error
}

type transactor interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type systemIDProvider interface {
	SystemID() string
}
