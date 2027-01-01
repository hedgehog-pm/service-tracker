package taskdirectory

import (
	"context"
	"strings"
	"time"

	"github.com/hedgehog-pm/service-tracker/internal/access"
	"github.com/hedgehog-pm/service-tracker/internal/domain"
	"github.com/hedgehog-pm/service-tracker/internal/usercontext"
)

type Query struct {
	Scope       string
	WorkspaceID *int
	AssigneeID  *int
	StatusID    *int
	Search      string
	Limit       int
	Offset      int
}

type Item struct {
	ID          int
	ParentID    *int
	ProjectID   int
	ProjectName string
	Key         string
	Title       string
	CreatedBy   *int
	AssigneeIDs []int
	DueDate     *time.Time
	Status      domain.Status
	Priority    domain.Priority
	Watching    bool
}

type Usecase struct {
	tasks taskReader
}

func New(tasks taskReader) *Usecase {
	return &Usecase{tasks: tasks}
}

func (u *Usecase) Do(ctx context.Context, query Query) ([]Item, error) {
	userID, ok := usercontext.UserID(ctx)
	if !ok {
		return nil, domain.ErrUnauthorized
	}

	ids, err := access.TaskViewProjects(ctx, userID)
	if err != nil {
		return nil, err
	}

	if len(ids) == 0 {
		return []Item{}, nil
	}

	query.Search = strings.TrimSpace(query.Search)

	return u.tasks.ListTaskDirectory(ctx, ids, userID, query)
}
