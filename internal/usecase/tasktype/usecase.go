package tasktype

import (
	"context"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
)

// Usecase получения доступных типов задач проекта.
//
// Типы задач выбираются из схемы в [domain.Project.WorkflowSchemeID].
// [domain.TaskTypeWithInitialStatus.InitialStatus] берётся из workflow,
// выбранного для типа задачи в этой схеме.
type Usecase struct {
	taskTypes taskTypeReader
	projects  projectReader
}

func New(taskTypes taskTypeReader, projects projectReader) *Usecase {
	return &Usecase{
		taskTypes: taskTypes,
		projects:  projects,
	}
}

func (u *Usecase) List(
	ctx context.Context,
	projectID int,
) ([]domain.TaskTypeWithInitialStatus, error) {
	if err := access.Project(projectID).RequireView(ctx); err != nil {
		return nil, err
	}

	project, err := u.projects.GetProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return u.taskTypes.ListTaskTypes(ctx, project.WorkflowSchemeID)
}
