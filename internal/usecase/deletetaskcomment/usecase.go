package deletetaskcomment

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

type Usecase struct {
	comments commentRepository
	tx       transactor
}

func New(comments commentRepository, tx transactor) *Usecase {
	return &Usecase{
		comments: comments,
		tx:       tx,
	}
}

func (u *Usecase) Do(ctx context.Context, projectID, taskID, commentID int) error {
	project := access.Project(projectID)
	if err := project.RequireTaskComment(ctx); err != nil {
		return err
	}

	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return domain.ErrUnauthorized
	}

	comment, err := u.comments.GetTaskComment(ctx, projectID, taskID, commentID)
	if err != nil {
		return err
	}

	if userID != comment.AuthorID {
		if err := project.RequireProjectAdmin(ctx); err != nil {
			return err
		}
	}

	return u.tx.InTx(ctx, func(ctx context.Context) error {
		if err := u.comments.ClearTaskComment(ctx, projectID, taskID, commentID); err != nil {
			return err
		}

		return u.comments.DeleteUnreferencedComment(ctx, commentID)
	})
}
