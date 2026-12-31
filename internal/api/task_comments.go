package api

import (
	"context"

	"github.com/samber/lo"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/deletetaskcomment"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskcomment"
)

type TaskCommentHandler struct {
	comments      *taskcomment.Usecase
	deleteComment *deletetaskcomment.Usecase
}

func NewTaskCommentHandler(comments *taskcomment.Usecase, deleteComment *deletetaskcomment.Usecase) *TaskCommentHandler {
	return &TaskCommentHandler{
		comments:      comments,
		deleteComment: deleteComment,
	}
}

func (h *TaskCommentHandler) GetTaskComment(
	ctx context.Context,
	request generated.GetTaskCommentRequestObject,
) (generated.GetTaskCommentResponseObject, error) {
	comment, err := h.comments.Get(ctx, request.ProjectID, request.TaskID, request.CommentID)
	if err != nil {
		return nil, err
	}

	return generated.GetTaskComment200JSONResponse(commentToAPI(comment)), nil
}

func (h *TaskCommentHandler) CreateTaskComment(
	ctx context.Context,
	request generated.CreateTaskCommentRequestObject,
) (generated.CreateTaskCommentResponseObject, error) {
	comment, err := h.comments.Create(ctx, taskcomment.CreateParams{
		ProjectID: request.ProjectID,
		TaskID:    request.TaskID,
		ReplyToID: request.Body.ReplyToID,
		Body:      request.Body.Body,
	})
	if err != nil {
		return nil, err
	}

	return generated.CreateTaskComment201JSONResponse(commentToAPI(comment)), nil
}

func (h *TaskCommentHandler) UpdateTaskComment(
	ctx context.Context,
	request generated.UpdateTaskCommentRequestObject,
) (generated.UpdateTaskCommentResponseObject, error) {
	comment, err := h.comments.Update(ctx, taskcomment.UpdateParams{
		ProjectID: request.ProjectID,
		TaskID:    request.TaskID,
		CommentID: request.CommentID,
		Body:      request.Body.Body,
	})
	if err != nil {
		return nil, err
	}

	return generated.UpdateTaskComment200JSONResponse(commentToAPI(comment)), nil
}

func (h *TaskCommentHandler) DeleteTaskComment(
	ctx context.Context,
	request generated.DeleteTaskCommentRequestObject,
) (generated.DeleteTaskCommentResponseObject, error) {
	if err := h.deleteComment.Do(ctx, request.ProjectID, request.TaskID, request.CommentID); err != nil {
		return nil, err
	}

	return generated.DeleteTaskComment204Response{}, nil
}

func (h *TaskCommentHandler) ListTaskComments(
	ctx context.Context,
	request generated.ListTaskCommentsRequestObject,
) (generated.ListTaskCommentsResponseObject, error) {
	limit, offset := *request.Params.Limit, *request.Params.Offset

	comments, err := h.comments.List(ctx, taskcomment.Query{
		ProjectID: request.ProjectID,
		TaskID:    request.TaskID,
		Limit:     limit,
		Offset:    offset,
	})
	if err != nil {
		return nil, err
	}

	return generated.ListTaskComments200JSONResponse{
		Items:  lo.Map(comments, commentListItemToAPI),
		Limit:  limit,
		Offset: offset,
	}, nil
}

func commentToAPI(comment domain.TaskComment) generated.TaskComment {
	return generated.TaskComment{
		ID:        comment.ID,
		TaskID:    comment.TaskID,
		AuthorID:  comment.AuthorID,
		Body:      comment.Body,
		Deleted:   comment.Body == nil,
		ReplyToID: comment.ReplyToID,
		CreatedAt: comment.CreatedAt,
		UpdatedAt: comment.UpdatedAt,
	}
}

func commentListItemToAPI(item taskcomment.ListItem, _ int) generated.TaskCommentListItem {
	value := generated.TaskCommentListItem{
		ID:        item.ID,
		TaskID:    item.TaskID,
		AuthorID:  item.AuthorID,
		Body:      item.Body,
		Deleted:   item.Body == nil,
		ReplyToID: item.ReplyToID,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
	if preview := item.ReplyPreview; preview != nil {
		value.ReplyPreview = &generated.TaskCommentPreview{
			AuthorID: preview.AuthorID,
			Body:     preview.Body,
			Deleted:  preview.Body == nil,
		}
	}

	return value
}
