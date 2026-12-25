package deleteprojectmember

import "context"

type Usecase struct {
	projects projectRepository
	tasks    taskRepository
	tx       transactor
}

func New(
	projects projectRepository,
	tasks taskRepository,
	tx transactor,
) *Usecase {
	return &Usecase{
		projects: projects,
		tasks:    tasks,
		tx:       tx,
	}
}

func (u *Usecase) Do(ctx context.Context, projectID, userID int) error {
	return u.tx.InTx(ctx, func(ctx context.Context) error {
		if err := u.projects.LockProjectMember(ctx, projectID, userID); err != nil {
			return err
		}

		if err := u.tasks.DeleteProjectAssignees(ctx, projectID, userID); err != nil {
			return err
		}

		return u.projects.DeleteProjectMember(ctx, projectID, userID)
	})
}
