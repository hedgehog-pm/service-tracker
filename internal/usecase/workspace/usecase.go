package workspace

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

func (u *Usecase) Create(ctx context.Context, name string) (domain.Workspace, error) {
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

func (u *Usecase) Get(ctx context.Context, id int) (domain.Workspace, error) {
	return u.workspaces.GetWorkspace(ctx, id)
}

func (u *Usecase) List(ctx context.Context, limit int, offset int) ([]domain.Workspace, error) {
	return u.workspaces.ListWorkspaces(ctx, limit, offset)
}

func (u *Usecase) Update(ctx context.Context, id int, name string) (domain.Workspace, error) {
	value := domain.Workspace{
		ID:   id,
		Name: name,
	}
	if err := value.Validate(); err != nil {
		return domain.Workspace{}, err
	}

	return u.workspaces.UpdateWorkspace(ctx, value)
}

func (u *Usecase) Delete(ctx context.Context, id int) error {
	return u.workspaces.DeleteWorkspace(ctx, id)
}

func (u *Usecase) ListMembers(ctx context.Context, workspaceID, limit, offset int) ([]int, error) {
	if _, err := u.workspaces.GetWorkspace(ctx, workspaceID); err != nil {
		return nil, err
	}

	return u.workspaces.ListWorkspaceMembers(ctx, workspaceID, limit, offset)
}

func (u *Usecase) AddMember(ctx context.Context, workspaceID, userID int) error {
	if _, err := u.workspaces.GetWorkspace(ctx, workspaceID); err != nil {
		return err
	}

	return u.workspaces.AddWorkspaceMember(ctx, workspaceID, userID)
}

func (u *Usecase) DeleteMember(ctx context.Context, workspaceID, userID int) error {
	if _, err := u.workspaces.GetWorkspace(ctx, workspaceID); err != nil {
		return err
	}

	return u.workspaces.DeleteWorkspaceMember(ctx, workspaceID, userID)
}
