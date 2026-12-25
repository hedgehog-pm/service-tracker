package deleteprojectmember

import "context"

type projectRepository interface {
	LockProjectMember(ctx context.Context, projectID, userID int) error
	DeleteProjectMember(ctx context.Context, projectID, userID int) error
}

type taskRepository interface {
	DeleteProjectAssignees(ctx context.Context, projectID, userID int) error
}

type transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}
