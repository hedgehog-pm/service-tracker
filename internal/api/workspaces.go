package api

import (
	"context"

	"github.com/samber/lo"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/generated/api/common"
	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api/workspaces"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/createworkspace"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/deleteworkspacemember"
	"github.com/hedgehog-pm/service-tracker/internal/usecase/workspace"
)

type WorkspaceHandler struct {
	workspaces            *workspace.Usecase
	createWorkspace       *createworkspace.Usecase
	deleteWorkspaceMember *deleteworkspacemember.Usecase
}

func NewWorkspaceHandler(
	workspaces *workspace.Usecase,
	createWorkspace *createworkspace.Usecase,
	deleteWorkspaceMember *deleteworkspacemember.Usecase,
) *WorkspaceHandler {
	return &WorkspaceHandler{
		workspaces:            workspaces,
		createWorkspace:       createWorkspace,
		deleteWorkspaceMember: deleteWorkspaceMember,
	}
}

func (h *WorkspaceHandler) CreateWorkspace(
	ctx context.Context,
	request generated.CreateWorkspaceRequestObject,
) (generated.CreateWorkspaceResponseObject, error) {
	body := request.Body

	value, err := h.createWorkspace.Do(ctx, body.Name)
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

func (h *WorkspaceHandler) ListWorkspaceMembers(
	ctx context.Context,
	request generated.ListWorkspaceMembersRequestObject,
) (generated.ListWorkspaceMembersResponseObject, error) {
	limit, offset := *request.Params.Limit, *request.Params.Offset

	members, err := h.workspaces.ListMembers(ctx, request.WorkspaceID, limit, offset)
	if err != nil {
		return nil, err
	}

	items := lo.Map(members, func(userID int, _ int) common.Member {
		return common.Member{UserID: userID}
	})

	return generated.ListWorkspaceMembers200JSONResponse(common.MemberList{
		Items:  items,
		Limit:  limit,
		Offset: offset,
	}), nil
}

func (h *WorkspaceHandler) AddWorkspaceMember(
	ctx context.Context,
	request generated.AddWorkspaceMemberRequestObject,
) (generated.AddWorkspaceMemberResponseObject, error) {
	if err := h.workspaces.AddMember(ctx, request.WorkspaceID, request.Body.UserID); err != nil {
		return nil, err
	}

	return generated.AddWorkspaceMember204Response{}, nil
}

func (h *WorkspaceHandler) DeleteWorkspaceMember(
	ctx context.Context,
	request generated.DeleteWorkspaceMemberRequestObject,
) (generated.DeleteWorkspaceMemberResponseObject, error) {
	if err := h.deleteWorkspaceMember.Do(ctx, request.WorkspaceID, request.UserID); err != nil {
		return nil, err
	}

	return generated.DeleteWorkspaceMember204Response{}, nil
}
