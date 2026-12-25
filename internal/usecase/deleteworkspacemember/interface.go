package deleteworkspacemember

import "context"

type workspaceRepository interface {
	LockWorkspaceMember(ctx context.Context, workspaceID, userID int) error
	DeleteWorkspaceMember(ctx context.Context, workspaceID, userID int) error
}

type projectRepository interface {
	LockWorkspaceProjectMembers(ctx context.Context, workspaceID, userID int) error
	DeleteWorkspaceProjectMembers(ctx context.Context, workspaceID, userID int) error
}

type taskRepository interface {
	DeleteWorkspaceAssignees(ctx context.Context, workspaceID, userID int) error
}

type transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}
