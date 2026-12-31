package taskattachment

import (
	"context"
	"io"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

type Query struct {
	ProjectID int
	TaskID    int
	Limit     int
	Offset    int
}

type Usecase struct {
	attachments attachmentRepository
	objects     objectStore
}

func New(attachments attachmentRepository, objects objectStore) *Usecase {
	return &Usecase{attachments: attachments, objects: objects}
}

func (u *Usecase) List(ctx context.Context, q Query) ([]domain.TaskAttachment, error) {
	if err := access.Project(q.ProjectID).RequireTaskView(ctx); err != nil {
		return nil, err
	}

	return u.attachments.ListTaskAttachments(ctx, q)
}

func (u *Usecase) Download(ctx context.Context, projectID, taskID int, id string) (domain.TaskAttachment, io.ReadCloser, error) {
	if err := access.Project(projectID).RequireTaskView(ctx); err != nil {
		return domain.TaskAttachment{}, nil, err
	}

	file, err := u.attachments.GetTaskAttachment(ctx, projectID, taskID, id)
	if err != nil {
		return domain.TaskAttachment{}, nil, err
	}

	body, err := u.objects.Open(ctx, file.ID)
	if err != nil {
		return domain.TaskAttachment{}, nil, err
	}

	return file, body, nil
}

func (u *Usecase) Delete(ctx context.Context, projectID, taskID int, id string) error {
	project := access.Project(projectID)
	if err := project.RequireTaskComment(ctx); err != nil {
		return err
	}

	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return domain.ErrUnauthorized
	}

	file, err := u.attachments.GetTaskAttachment(ctx, projectID, taskID, id)
	if err != nil {
		return err
	}

	if file.AuthorID != userID {
		if err := project.RequireProjectAdmin(ctx); err != nil {
			return err
		}
	}

	return u.attachments.DeleteTaskAttachment(ctx, projectID, taskID, id)
}
