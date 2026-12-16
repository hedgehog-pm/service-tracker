package api

import (
	"context"

	"github.com/samber/lo"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api/workspaces"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/workspace"
)

type WorkspaceHandler struct {
	workspaces *workspace.Usecase
}

func NewWorkspaceHandler(workspaces *workspace.Usecase) *WorkspaceHandler {
	return &WorkspaceHandler{workspaces: workspaces}
}

func (h *WorkspaceHandler) CreateWorkspace(
	ctx context.Context,
	request generated.CreateWorkspaceRequestObject,
) (generated.CreateWorkspaceResponseObject, error) {
	body := request.Body

	value, err := h.workspaces.Create(ctx, body.Name)
	if err != nil {
		return nil, err
	}

	return generated.CreateWorkspace201JSONResponse(workspaceToAPI(value)), nil
}

func (h *WorkspaceHandler) GetWorkspace(
	ctx context.Context,
	request generated.GetWorkspaceRequestObject,
) (generated.GetWorkspaceResponseObject, error) {
	value, err := h.workspaces.Get(ctx, request.WorkspaceID)
	if err != nil {
		return nil, err
	}

	return generated.GetWorkspace200JSONResponse(workspaceToAPI(value)), nil
}

func (h *WorkspaceHandler) UpdateWorkspace(
	ctx context.Context,
	request generated.UpdateWorkspaceRequestObject,
) (generated.UpdateWorkspaceResponseObject, error) {
	value, err := h.workspaces.Update(ctx, request.WorkspaceID, request.Body.Name)
	if err != nil {
		return nil, err
	}

	return generated.UpdateWorkspace200JSONResponse(workspaceToAPI(value)), nil
}

func (h *WorkspaceHandler) ListWorkspaces(
	ctx context.Context,
	request generated.ListWorkspacesRequestObject,
) (generated.ListWorkspacesResponseObject, error) {
	limit, offset := *request.Params.Limit, *request.Params.Offset

	values, err := h.workspaces.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	items := lo.Map(values, func(value domain.Workspace, _ int) generated.Workspace {
		return workspaceToAPI(value)
	})

	return generated.ListWorkspaces200JSONResponse(generated.WorkspaceList{
		Items:  items,
		Limit:  limit,
		Offset: offset,
	}), nil
}

func (h *WorkspaceHandler) DeleteWorkspace(
	ctx context.Context,
	request generated.DeleteWorkspaceRequestObject,
) (generated.DeleteWorkspaceResponseObject, error) {
	if err := h.workspaces.Delete(ctx, request.WorkspaceID); err != nil {
		return nil, err
	}

	return generated.DeleteWorkspace204Response{}, nil
}

func workspaceToAPI(value domain.Workspace) generated.Workspace {
	return generated.Workspace{
		ID:   value.ID,
		Name: value.Name,
	}
}
