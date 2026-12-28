package workspace

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type Query struct {
	IDs    []int
	Limit  int
	Offset int
}

type Usecase struct {
	workspaces workspaceRepository
	members    memberRepository
}

func New(workspaces workspaceRepository, members memberRepository) *Usecase {
	return &Usecase{workspaces: workspaces, members: members}
}

func (u *Usecase) Get(ctx context.Context, id int) (domain.Workspace, error) {
	if err := access.Workspace(id).RequireView(ctx); err != nil {
		return domain.Workspace{}, err
	}

	return u.workspaces.GetWorkspace(ctx, id)
}

func (u *Usecase) List(ctx context.Context, limit int, offset int) ([]domain.Workspace, error) {
	ids, err := access.VisibleWorkspaces(ctx)
	if err != nil {
		return nil, err
	}

	return u.workspaces.ListWorkspaces(ctx, Query{IDs: ids, Limit: limit, Offset: offset})
}

func (u *Usecase) Update(ctx context.Context, id int, name string) (domain.Workspace, error) {
	if err := access.Workspace(id).RequireAdmin(ctx); err != nil {
		return domain.Workspace{}, err
	}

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
	if err := access.Workspace(id).RequireAdmin(ctx); err != nil {
		return err
	}

	return u.workspaces.DeleteWorkspace(ctx, id)
}

func (u *Usecase) ListMembers(ctx context.Context, workspaceID, limit, offset int) ([]int, error) {
	if err := access.Workspace(workspaceID).RequireView(ctx); err != nil {
		return nil, err
	}

	return u.members.ListWorkspaceMembers(ctx, workspaceID, limit, offset)
}

func (u *Usecase) AddMember(ctx context.Context, workspaceID, userID int) error {
	if err := access.Workspace(workspaceID).RequireAdmin(ctx); err != nil {
		return err
	}

	return u.members.AddWorkspaceMember(ctx, workspaceID, userID)
}
