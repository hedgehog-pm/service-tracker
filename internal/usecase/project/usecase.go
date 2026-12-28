package project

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
	projects projectRepository
	members  memberRepository
}

func New(projects projectRepository, members memberRepository) *Usecase {
	return &Usecase{projects: projects, members: members}
}

func (u *Usecase) Get(ctx context.Context, id int) (domain.Project, error) {
	if err := access.Project(id).RequireView(ctx); err != nil {
		return domain.Project{}, err
	}

	return u.projects.GetProject(ctx, id)
}

func (u *Usecase) List(ctx context.Context, limit int, offset int) ([]domain.Project, error) {
	ids, err := access.VisibleProjects(ctx)
	if err != nil {
		return nil, err
	}

	return u.projects.ListProjects(ctx, Query{IDs: ids, Limit: limit, Offset: offset})
}

func (u *Usecase) Update(ctx context.Context, id int, name string) (domain.Project, error) {
	if err := access.Project(id).RequireEdit(ctx); err != nil {
		return domain.Project{}, err
	}

	value := domain.Project{
		ID:   id,
		Name: name,
	}
	if err := value.Validate(); err != nil {
		return domain.Project{}, err
	}

	return u.projects.UpdateProject(ctx, value)
}

func (u *Usecase) Delete(ctx context.Context, id int) error {
	if err := access.Project(id).RequireDelete(ctx); err != nil {
		return err
	}

	return u.projects.DeleteProject(ctx, id)
}

func (u *Usecase) ListMembers(ctx context.Context, projectID, limit, offset int) ([]int, error) {
	if err := access.Project(projectID).RequireMemberView(ctx); err != nil {
		return nil, err
	}

	return u.members.ListProjectMembers(ctx, projectID, limit, offset)
}

func (u *Usecase) AddMember(ctx context.Context, projectID, userID int) error {
	if err := access.Project(projectID).RequireProjectAdmin(ctx); err != nil {
		return err
	}

	return u.members.AddProjectMember(ctx, projectID, userID)
}
