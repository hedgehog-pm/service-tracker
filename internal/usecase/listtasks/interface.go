package listtasks

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type taskReader interface {
	GetProjectKey(ctx context.Context, projectID int) (string, error)
	ListTasks(
		ctx context.Context,
		projectID int,
		statusID, moduleID, taskTypeID, priorityID, createdBy, assigneeID *int,
		limit, offset int,
	) ([]domain.Task, error)
}
