package deleteworkspacemember

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
)

type Usecase struct {
	workspaces workspaceRepository
	projects   projectRepository
	tasks      taskRepository
	tx         transactor
}

func New(
	workspaces workspaceRepository,
	projects projectRepository,
	tasks taskRepository,
	tx transactor,
) *Usecase {
	return &Usecase{
		workspaces: workspaces,
		projects:   projects,
		tasks:      tasks,
		tx:         tx,
	}
}

func (u *Usecase) Do(ctx context.Context, workspaceID, userID int) error {
	if err := access.Workspace(workspaceID).RequireAdmin(ctx); err != nil {
		return err
	}

	return u.tx.InTx(ctx, func(ctx context.Context) error {
		if err := u.workspaces.LockWorkspaceMember(ctx, workspaceID, userID); err != nil {
			return err
		}

		if err := u.projects.LockWorkspaceProjectMembers(ctx, workspaceID, userID); err != nil {
			return err
		}

		if err := u.tasks.DeleteWorkspaceAssignees(ctx, workspaceID, userID); err != nil {
			return err
		}

		if err := u.projects.DeleteWorkspaceProjectMembers(ctx, workspaceID, userID); err != nil {
			return err
		}

		return u.workspaces.DeleteWorkspaceMember(ctx, workspaceID, userID)
	})
}
