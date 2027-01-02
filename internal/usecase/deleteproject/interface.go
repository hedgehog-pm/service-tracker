package deleteproject

import "context"

type projectRepository interface {
	LockProject(ctx context.Context, projectID int) error
	DeleteProject(ctx context.Context, projectID int) error
}

type taskRepository interface {
	DeleteProjectWatchers(ctx context.Context, projectID int) error
}

type commentRepository interface {
	DeleteProjectComments(ctx context.Context, projectID int) error
}

type attachmentRepository interface {
	DeleteProjectAttachments(ctx context.Context, projectID int) error
}

type transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}
