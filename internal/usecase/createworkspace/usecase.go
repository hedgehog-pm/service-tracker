package createworkspace

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

type Usecase struct {
	workspaces workspaceRepository
	transactor transactor
}

func New(workspaces workspaceRepository, transactor transactor) *Usecase {
	return &Usecase{workspaces: workspaces, transactor: transactor}
}

func (u *Usecase) Do(ctx context.Context, name string) (domain.Workspace, error) {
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
