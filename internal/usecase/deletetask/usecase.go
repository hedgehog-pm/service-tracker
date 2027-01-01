package deletetask

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
)

type Usecase struct {
	tasks       taskRepository
	comments    commentRepository
	attachments attachmentRepository
	tx          transactor
}

func New(tasks taskRepository, comments commentRepository, attachments attachmentRepository, tx transactor) *Usecase {
	return &Usecase{tasks: tasks, comments: comments, attachments: attachments, tx: tx}
}

func (u *Usecase) Do(ctx context.Context, projectID, taskID int) error {
	if err := access.Project(projectID).RequireTaskDelete(ctx); err != nil {
		return err
	}

	return u.tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := u.tasks.GetTaskForUpdate(ctx, projectID, taskID); err != nil {
			return err
		}

		if err := u.tasks.DetachSubtasks(ctx, projectID, taskID); err != nil {
			return err
		}

		if err := u.tasks.DeleteTaskWatchers(ctx, taskID); err != nil {
			return err
		}

		if err := u.comments.DeleteTaskComments(ctx, taskID); err != nil {
			return err
		}

		if err := u.attachments.DeleteTaskAttachments(ctx, taskID); err != nil {
			return err
		}

		return u.tasks.DeleteTask(ctx, projectID, taskID)
	})
}
