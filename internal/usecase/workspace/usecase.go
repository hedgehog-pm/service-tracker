package workspace

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type Usecase struct {
	workspaces workspaceRepository
	members    memberRepository
}

func New(workspaces workspaceRepository, members memberRepository) *Usecase {
	return &Usecase{workspaces: workspaces, members: members}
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
	return u.members.ListWorkspaceMembers(ctx, workspaceID, limit, offset)
}

func (u *Usecase) AddMember(ctx context.Context, workspaceID, userID int) error {
	return u.members.AddWorkspaceMember(ctx, workspaceID, userID)
}

func (u *Usecase) DeleteMember(ctx context.Context, workspaceID, userID int) error {
	return u.members.DeleteWorkspaceMember(ctx, workspaceID, userID)
}
