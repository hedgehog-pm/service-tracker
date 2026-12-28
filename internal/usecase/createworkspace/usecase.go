package createworkspace

import (
	"context"

	contracts "github.com/hedgehog-pm/authz-contracts"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

type Usecase struct {
	system     contracts.System
	workspaces workspaceRepository
	transactor transactor
}

func New(workspaces workspaceRepository, transactor transactor, systemID string) *Usecase {
	return &Usecase{system: contracts.System(systemID), workspaces: workspaces, transactor: transactor}
}

func (u *Usecase) Do(ctx context.Context, name string) (domain.Workspace, error) {
	if err := u.system.RequireWorkspaceCreate(ctx); err != nil {
		return domain.Workspace{}, err
	}

	value := domain.Workspace{Name: name}
	if err := value.Validate(); err != nil {
		return domain.Workspace{}, err
	}

	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return domain.Workspace{}, domain.ErrUnauthorized
	}

	err := u.transactor.InTx(ctx, func(ctx context.Context) error {
		var err error

		value, err = u.workspaces.InsertWorkspace(ctx, value)
		if err != nil {
			return err
		}

		return u.workspaces.AddWorkspaceMember(ctx, value.ID, userID)
	})
	if err != nil {
		return domain.Workspace{}, err
	}

	return value, nil
}
