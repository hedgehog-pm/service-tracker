package project

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type Usecase struct {
	projects projectRepository
	members  memberRepository
}

func New(projects projectRepository, members memberRepository) *Usecase {
	return &Usecase{projects: projects, members: members}
}

func (u *Usecase) Get(ctx context.Context, id int) (domain.Project, error) {
	return u.projects.GetProject(ctx, id)
}

func (u *Usecase) List(ctx context.Context, limit int, offset int) ([]domain.Project, error) {
	return u.projects.ListProjects(ctx, limit, offset)
}

func (u *Usecase) Update(ctx context.Context, id int, name string) (domain.Project, error) {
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
	return u.projects.DeleteProject(ctx, id)
}

func (u *Usecase) ListMembers(ctx context.Context, projectID, limit, offset int) ([]int, error) {
	return u.members.ListProjectMembers(ctx, projectID, limit, offset)
}

func (u *Usecase) AddMember(ctx context.Context, projectID, userID int) error {
	return u.members.AddProjectMember(ctx, projectID, userID)
}

func (u *Usecase) DeleteMember(ctx context.Context, projectID, userID int) error {
	return u.members.DeleteProjectMember(ctx, projectID, userID)
}
