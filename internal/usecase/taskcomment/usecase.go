package taskcomment

import (
	"context"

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

type ListItem struct {
	domain.TaskComment
	ReplyPreview *Preview
}

type Preview struct {
	AuthorID int
	Body     *string
}

type CreateParams struct {
	ProjectID int
	TaskID    int
	ReplyToID *int
	Body      string
}

type UpdateParams struct {
	ProjectID int
	TaskID    int
	CommentID int
	Body      string
}

type Usecase struct {
	comments commentRepository
}

func New(comments commentRepository) *Usecase {
	return &Usecase{comments: comments}
}

func (u *Usecase) Get(ctx context.Context, projectID, taskID, commentID int) (domain.TaskComment, error) {
	if err := access.Project(projectID).RequireTaskView(ctx); err != nil {
		return domain.TaskComment{}, err
	}

	return u.comments.GetTaskComment(ctx, projectID, taskID, commentID)
}

func (u *Usecase) List(ctx context.Context, query Query) ([]ListItem, error) {
	if err := access.Project(query.ProjectID).RequireTaskView(ctx); err != nil {
		return nil, err
	}

	return u.comments.ListTaskComments(ctx, query)
}

func (u *Usecase) Create(ctx context.Context, params CreateParams) (domain.TaskComment, error) {
	if err := access.Project(params.ProjectID).RequireTaskComment(ctx); err != nil {
		return domain.TaskComment{}, err
	}

	authorID, ok := usercontext.UserID(ctx)
	if !ok {
		return domain.TaskComment{}, domain.ErrUnauthorized
	}

	if err := domain.ValidateCommentBody(params.Body); err != nil {
		return domain.TaskComment{}, err
	}

	return u.comments.InsertTaskComment(ctx, params, authorID)
}

func (u *Usecase) Update(ctx context.Context, params UpdateParams) (domain.TaskComment, error) {
	if err := access.Project(params.ProjectID).RequireTaskComment(ctx); err != nil {
		return domain.TaskComment{}, err
	}

	authorID, ok := usercontext.UserID(ctx)
	if !ok {
		return domain.TaskComment{}, domain.ErrUnauthorized
	}

	if err := domain.ValidateCommentBody(params.Body); err != nil {
		return domain.TaskComment{}, err
	}

	return u.comments.UpdateTaskComment(ctx, params, authorID)
}
