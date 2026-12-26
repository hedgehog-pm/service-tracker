package project

import (
	"context"
	"fmt"
	"strconv"

	contracts "github.com/hedgehog-pm/authz-contracts"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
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
	if err := contracts.Project(strconv.Itoa(id)).RequireView(ctx); err != nil {
		return domain.Project{}, err
	}

	return u.projects.GetProject(ctx, id)
}

func (u *Usecase) List(ctx context.Context, limit int, offset int) ([]domain.Project, error) {
	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return nil, domain.ErrUnauthorized
	}

	visible, err := contracts.LookupViewProjectResources(ctx, contracts.CheckProjectViewInputs{
		User: []contracts.User{contracts.User(strconv.Itoa(userID))},
	})
	if err != nil {
		return nil, err
	}

	query := Query{
		IDs:    make([]int, 0, len(visible.Definite)),
		Limit:  limit,
		Offset: offset,
	}
	for _, project := range visible.Definite {
		id, err := strconv.Atoi(string(project))
		if err != nil || strconv.Itoa(id) != string(project) {
			return nil, fmt.Errorf("invalid project ID from SpiceDB: %q", project)
		}

		query.IDs = append(query.IDs, id)
	}

	return u.projects.ListProjects(ctx, query)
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
