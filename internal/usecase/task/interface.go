package task

import "context"

type taskReader interface {
	GetTaskDetails(ctx context.Context, projectID, taskID int) (Details, error)
}

type taskRepository interface {
	WatchTask(ctx context.Context, projectID, taskID, userID int) error
	UnwatchTask(ctx context.Context, projectID, taskID, userID int) error
	SetTaskParent(ctx context.Context, projectID, taskID int, parentID *int) error
	AddTaskAssignee(ctx context.Context, projectID, taskID, userID int) error
	DeleteTaskAssignee(ctx context.Context, projectID, taskID, userID int) error
}
