package workspace

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type Usecase struct {
	workspaces workspaceRepository
}

func New(workspaces workspaceRepository) *Usecase {
	return &Usecase{workspaces: workspaces}
}

func (u *Usecase) Create(ctx context.Context, name string) (domain.Workspace, error) {
	value := domain.Workspace{Name: name}
	if err := value.Validate(); err != nil {
		return domain.Workspace{}, err
	}

	return u.workspaces.InsertWorkspace(ctx, value)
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
