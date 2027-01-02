package api

import (
	"context"

	"github.com/samber/lo"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/taskdirectory"
)

func (h *TaskHandler) ListTaskDirectory(
	ctx context.Context,
	request generated.ListTaskDirectoryRequestObject,
) (generated.ListTaskDirectoryResponseObject, error) {
	params := request.Params
	query := taskdirectory.Query{
		Scope:       string(*params.Scope),
		WorkspaceID: params.WorkspaceID,
		AssigneeID:  params.AssigneeID,
		StatusID:    params.StatusID,
		Search:      lo.FromPtr(params.Q),
		Limit:       *params.Limit,
		Offset:      *params.Offset,
	}

	items, err := h.directory.Do(ctx, query)
	if err != nil {
		return nil, err
	}

	return generated.ListTaskDirectory200JSONResponse{
		Items:  lo.Map(items, directoryItemToAPI),
		Limit:  query.Limit,
		Offset: query.Offset,
	}, nil
}

func directoryItemToAPI(item taskdirectory.Item, _ int) generated.TaskDirectoryItem {
	return generated.TaskDirectoryItem{
		ID:          item.ID,
		ParentID:    item.ParentID,
		ProjectID:   item.ProjectID,
		ProjectName: item.ProjectName,
		Key:         item.Key,
		Title:       item.Title,
		CreatedBy:   item.CreatedBy,
		AssigneeIDs: append([]int{}, item.AssigneeIDs...),
		DueDate:     dateToAPI(item.DueDate),
		Status:      statusToAPI(item.Status),
		Priority:    generated.Priority(item.Priority),
		Watching:    item.Watching,
	}
}

func (h *TaskHandler) WatchTask(
	ctx context.Context,
	request generated.WatchTaskRequestObject,
) (generated.WatchTaskResponseObject, error) {
	if err := h.tasks.Watch(ctx, request.ProjectID, request.TaskID); err != nil {
		return nil, err
	}

	return generated.WatchTask204Response{}, nil
}

func (h *TaskHandler) UnwatchTask(
	ctx context.Context,
	request generated.UnwatchTaskRequestObject,
) (generated.UnwatchTaskResponseObject, error) {
	if err := h.tasks.Unwatch(ctx, request.ProjectID, request.TaskID); err != nil {
		return nil, err
	}

	return generated.UnwatchTask204Response{}, nil
}
