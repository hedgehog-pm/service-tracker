package listtasks

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

type Query struct {
	ProjectID  int
	StatusID   *int
	ModuleID   *int
	TaskTypeID *int
	PriorityID *int
	CreatedBy  *int
	AssigneeID *int
	Limit      int
	Offset     int
}

type Usecase struct {
	tasks taskReader
}

func New(tasks taskReader) *Usecase {
	return &Usecase{tasks: tasks}
}

func (u *Usecase) Do(ctx context.Context, query Query) ([]domain.Task, error) {
	if err := access.Project(query.ProjectID).RequireTaskView(ctx); err != nil {
		return nil, err
	}

	if _, err := u.tasks.GetProjectKey(ctx, query.ProjectID); err != nil {
		return nil, err
	}

	return u.tasks.ListTasks(ctx, query)
}
