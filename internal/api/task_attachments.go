package api

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/samber/lo"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskattachment"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/uploadattachment"
)

type TaskAttachmentHandler struct {
	attachments *taskattachment.Usecase
	upload      *uploadattachment.Usecase
}

func NewTaskAttachmentHandler(attachments *taskattachment.Usecase, upload *uploadattachment.Usecase) *TaskAttachmentHandler {
	return &TaskAttachmentHandler{attachments: attachments, upload: upload}
}

func (h *TaskAttachmentHandler) UploadTaskAttachment(
	ctx context.Context, request generated.UploadTaskAttachmentRequestObject,
) (generated.UploadTaskAttachmentResponseObject, error) {
	if h == nil {
		return nil, echo.ErrNotFound
	}

	file, err := h.upload.Do(ctx, uploadattachment.Params{
		ProjectID: request.ProjectID,
		TaskID:    request.TaskID,
		Name:      request.Params.Name,
		Body:      request.Body,
	})
	if errors.Is(err, uploadattachment.ErrTooLarge) {
		return nil, echo.NewHTTPError(http.StatusRequestEntityTooLarge, err.Error())
	}

	if err != nil {
		return nil, err
	}

	return generated.UploadTaskAttachment201JSONResponse(attachmentToAPI(request.ProjectID, file)), nil
}

func (h *TaskAttachmentHandler) ListTaskAttachments(
	ctx context.Context, request generated.ListTaskAttachmentsRequestObject,
) (generated.ListTaskAttachmentsResponseObject, error) {
	if h == nil {
		return nil, echo.ErrNotFound
	}

	query := taskattachment.Query{
		ProjectID: request.ProjectID,
		TaskID:    request.TaskID,
		Limit:     *request.Params.Limit,
		Offset:    *request.Params.Offset,
	}

	files, err := h.attachments.List(ctx, query)
	if err != nil {
		return nil, err
	}

	return generated.ListTaskAttachments200JSONResponse{
		Items: lo.Map(files, func(file domain.TaskAttachment, _ int) generated.TaskAttachment {
			return attachmentToAPI(request.ProjectID, file)
		}),
		Limit:  query.Limit,
		Offset: query.Offset,
	}, nil
}

func (h *TaskAttachmentHandler) DownloadTaskAttachment(
	ctx context.Context, request generated.DownloadTaskAttachmentRequestObject,
) (generated.DownloadTaskAttachmentResponseObject, error) {
	if h == nil {
		return nil, echo.ErrNotFound
	}

	file, body, err := h.attachments.Download(ctx, request.ProjectID, request.TaskID, request.AttachmentID)
	if err != nil {
		return nil, err
	}

	return generated.DownloadTaskAttachment200ApplicationOctetStreamResponse{
		Body:          body,
		ContentLength: file.Size,
		Headers: generated.DownloadTaskAttachment200ResponseHeaders{
			ContentDisposition:  mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}),
			CacheControl:        "private, no-store",
			XContentTypeOptions: "nosniff",
		},
	}, nil
}

func (h *TaskAttachmentHandler) DeleteTaskAttachment(
	ctx context.Context, request generated.DeleteTaskAttachmentRequestObject,
) (generated.DeleteTaskAttachmentResponseObject, error) {
	if h == nil {
		return nil, echo.ErrNotFound
	}

	if err := h.attachments.Delete(ctx, request.ProjectID, request.TaskID, request.AttachmentID); err != nil {
		return nil, err
	}

	return generated.DeleteTaskAttachment204Response{}, nil
}

func attachmentToAPI(projectID int, file domain.TaskAttachment) generated.TaskAttachment {
	return generated.TaskAttachment{
		ID:          file.ID,
		TaskID:      file.TaskID,
		AuthorID:    file.AuthorID,
		Name:        file.Name,
		Size:        file.Size,
		CreatedAt:   file.CreatedAt,
		DownloadURL: fmt.Sprintf("/api/projects/%d/tasks/%d/attachments/%s", projectID, file.TaskID, file.ID),
	}
}
