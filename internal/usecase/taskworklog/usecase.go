package taskworklog

import (
	"context"
	"time"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

type Query struct {
	ProjectID int
	TaskID    int
	UserID    *int
	Limit     int
	Offset    int
}

// Usecase ведёт журнал выполненной работы по задачам.
// Каждое добавление трудозатрат создаёт отдельную запись в журнале.
type Usecase struct {
	worklogs taskWorklogRepository
}

func New(worklogs taskWorklogRepository) *Usecase {
	return &Usecase{worklogs: worklogs}
}

// Get возвращает запись, только если она относится к указанной задаче проекта.
func (u *Usecase) Get(ctx context.Context, projectID, taskID, worklogID int) (domain.TaskWorklog, error) {
	if err := access.Project(projectID).RequireWorklogView(ctx); err != nil {
		return domain.TaskWorklog{}, err
	}

	return u.worklogs.GetTaskWorklog(ctx, projectID, taskID, worklogID)
}

// List возвращает страницу записей и сумму времени с учётом фильтра.
// Сумма учитывает и записи за пределами страницы.
func (u *Usecase) List(ctx context.Context, query Query) ([]domain.TaskWorklog, int64, error) {
	if err := access.Project(query.ProjectID).RequireWorklogView(ctx); err != nil {
		return nil, 0, err
	}

	return u.worklogs.ListTaskWorklogs(ctx, query)
}

// Create добавляет запись с серверным временем создания.
// Дата выполненной работы берётся из fields.StartedAt и может отличаться от времени создания.
func (u *Usecase) Create(ctx context.Context, projectID, taskID int, fields domain.TaskWorklogFields) (domain.TaskWorklog, error) {
	if err := access.Project(projectID).RequireWorklogCreate(ctx); err != nil {
		return domain.TaskWorklog{}, err
	}

	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return domain.TaskWorklog{}, domain.ErrUnauthorized
	}

	now := time.Now().UTC()

	return u.worklogs.InsertTaskWorklog(ctx, projectID, domain.TaskWorklog{
		UserID:            &userID,
		TaskID:            taskID,
		TaskWorklogFields: fields,
		CreatedAt:         now,
		UpdatedAt:         now,
	})
}

// Update исправляет дату работы, длительность и комментарий существующей записи.
// Задача и время создания сохраняются, а время изменения задаёт сервер.
func (u *Usecase) Update(ctx context.Context, projectID, taskID, worklogID int, fields domain.TaskWorklogFields) (domain.TaskWorklog, error) {
	if err := access.Project(projectID).RequireWorklogEdit(ctx); err != nil {
		return domain.TaskWorklog{}, err
	}

	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return domain.TaskWorklog{}, domain.ErrUnauthorized
	}

	return u.worklogs.UpdateTaskWorklog(ctx, projectID, domain.TaskWorklog{
		UserID:            &userID,
		ID:                worklogID,
		TaskID:            taskID,
		TaskWorklogFields: fields,
		UpdatedAt:         time.Now().UTC(),
	})
}

// Delete удаляет указанную запись, сохраняя остальные записи журнала.
func (u *Usecase) Delete(ctx context.Context, projectID, taskID, worklogID int) error {
	if err := access.Project(projectID).RequireWorklogDelete(ctx); err != nil {
		return err
	}

	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return domain.ErrUnauthorized
	}

	return u.worklogs.DeleteTaskWorklog(ctx, projectID, taskID, worklogID, userID)
}
