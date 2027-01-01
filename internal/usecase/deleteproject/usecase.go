package deleteproject

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
)

type Usecase struct {
	tasks       taskRepository
	projects    projectRepository
	comments    commentRepository
	attachments attachmentRepository
	tx          transactor
}

func New(
	projects projectRepository,
	tasks taskRepository,
	comments commentRepository,
	attachments attachmentRepository,
	tx transactor,
) *Usecase {
	return &Usecase{
		projects:    projects,
		tasks:       tasks,
		comments:    comments,
		attachments: attachments,
		tx:          tx,
	}
}

func (u *Usecase) Do(ctx context.Context, projectID int) error {
	if err := access.Project(projectID).RequireDelete(ctx); err != nil {
		return err
	}

	return u.tx.InTx(ctx, func(ctx context.Context) error {
		if err := u.projects.LockProject(ctx, projectID); err != nil {
			return err
		}

		if err := u.tasks.DeleteProjectWatchers(ctx, projectID); err != nil {
			return err
		}

		if err := u.comments.DeleteProjectComments(ctx, projectID); err != nil {
			return err
		}

		if err := u.attachments.DeleteProjectAttachments(ctx, projectID); err != nil {
			return err
		}

		return u.projects.DeleteProject(ctx, projectID)
	})
}
