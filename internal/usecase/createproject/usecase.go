package createproject

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

type Params struct {
	WorkspaceID int
	Key         string
	Name        string
}

// Usecase создания проекта.
//
//   - [domain.Project.WorkflowSchemeID] берётся из схемы workflow по умолчанию.
//   - [domain.Project.PrioritySchemeID] берётся из схемы приоритетов по умолчанию.
//
// В проекте сохраняются ID схем, поэтому смена схем по умолчанию не меняет созданный проект.
type Usecase struct {
	projects        projectRepository
	workspaces      workspaceRepository
	boards          boardRepository
	workflowSchemes workflowSchemeReader
	prioritySchemes prioritySchemeReader
	transactor      transactor
}

func New(
	projects projectRepository,
	workspaces workspaceRepository,
	boards boardRepository,
	workflowSchemes workflowSchemeReader,
	prioritySchemes prioritySchemeReader,
	transactor transactor,
) *Usecase {
	return &Usecase{
		projects:        projects,
		workspaces:      workspaces,
		boards:          boards,
		workflowSchemes: workflowSchemes,
		prioritySchemes: prioritySchemes,
		transactor:      transactor,
	}
}

func (u *Usecase) Do(ctx context.Context, params Params) (domain.Project, error) {
	if err := access.Workspace(params.WorkspaceID).RequireProjectCreate(ctx); err != nil {
		return domain.Project{}, err
	}

	project := domain.Project{
		WorkspaceID: params.WorkspaceID,
		Key:         params.Key,
		Name:        params.Name,
		NextNumber:  1,
	}
	if err := project.Validate(); err != nil {
		return domain.Project{}, err
	}

	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return domain.Project{}, domain.ErrUnauthorized
	}

	err := u.transactor.InTx(ctx, func(ctx context.Context) error {
		var err error

		project, err = u.insertProject(ctx, project)
		if err != nil {
			return err
		}

		if err := u.workspaces.AddWorkspaceMember(ctx, project.WorkspaceID, userID); err != nil {
			return err
		}

		if err := u.projects.AddProjectMember(ctx, project.ID, userID); err != nil {
			return err
		}

		return u.boards.InsertDefaultBoard(ctx, project.ID)
	})
	if err != nil {
		return domain.Project{}, err
	}

	return project, nil
}

func (u *Usecase) insertProject(
	ctx context.Context,
	project domain.Project,
) (domain.Project, error) {
	workflowSchemeID, err := u.workflowSchemes.GetDefaultWorkflowScheme(ctx)
	if err != nil {
		return domain.Project{}, err
	}

	prioritySchemeID, err := u.prioritySchemes.GetDefaultPriorityScheme(ctx)
	if err != nil {
		return domain.Project{}, err
	}

	project.WorkflowSchemeID = workflowSchemeID
	project.PrioritySchemeID = prioritySchemeID

	return u.projects.InsertProject(ctx, project)
}
