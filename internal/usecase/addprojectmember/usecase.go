package addprojectmember

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
)

type Usecase struct {
	projects   projectRepository
	workspaces workspaceRepository
	tx         transactor
}

func New(projects projectRepository, workspaces workspaceRepository, tx transactor) *Usecase {
	return &Usecase{projects: projects, workspaces: workspaces, tx: tx}
}

func (u *Usecase) Do(ctx context.Context, projectID, userID int) error {
	if err := access.Project(projectID).RequireProjectAdmin(ctx); err != nil {
		return err
	}

	return u.tx.InTx(ctx, func(ctx context.Context) error {
		project, err := u.projects.GetProject(ctx, projectID)
		if err != nil {
			return err
		}

		if err := u.workspaces.AddWorkspaceMember(ctx, project.WorkspaceID, userID); err != nil {
			return err
		}

		return u.projects.AddProjectMember(ctx, projectID, userID)
	})
}
