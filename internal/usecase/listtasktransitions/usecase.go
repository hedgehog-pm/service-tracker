package listtasktransitions

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

// Usecase получения доступных переходов задачи.
//
// Переходы выбираются по [domain.Task.WorkflowID] и текущему [domain.Task.StatusID].
// Список отражает состояние на момент чтения и не резервирует переход.
type Usecase struct {
	tasks       taskReader
	transitions transitionReader
}

func New(tasks taskReader, transitions transitionReader) *Usecase {
	return &Usecase{
		tasks:       tasks,
		transitions: transitions,
	}
}

func (u *Usecase) Do(ctx context.Context, projectID, taskID int) ([]domain.Transition, error) {
	if err := access.Project(projectID).RequireTaskView(ctx); err != nil {
		return nil, err
	}

	task, err := u.tasks.GetTask(ctx, projectID, taskID)
	if err != nil {
		return nil, err
	}

	return u.transitions.ListTransitions(ctx, task.WorkflowID, task.StatusID)
}
