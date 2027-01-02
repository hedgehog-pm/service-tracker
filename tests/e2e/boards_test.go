package e2e

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func TestBoardTaskFlow(t *testing.T) {
	api := StartService(t).API

	project := api.CreateProject(t, generated.CreateProject{
		WorkspaceID: api.CreateWorkspace(t, "Test workspace"),
		Key:         "FLOW",
		Name:        "Board task flow",
	})

	columns := project.ExpectOnlyBoard(t).ExpectLayout(t, "Основная",
		ColumnSpec{
			Name:     "Открытые",
			Statuses: []string{"Open"},
		},
		ColumnSpec{
			Name:     "В работе",
			Statuses: []string{"In Progress"},
		},
		ColumnSpec{
			Name:     "Готово",
			Statuses: []string{"Done"},
		},
	)
	open := columns["Открытые"]
	inProgress := columns["В работе"]
	done := columns["Готово"]

	taskType := project.TaskType(t, "Task")
	a := project.CreateTask(t, generated.CreateTask{
		Title:      "A",
		TaskTypeID: taskType.ID,
	})
	b := project.CreateTask(t, generated.CreateTask{
		Title:      "B",
		TaskTypeID: taskType.ID,
	})
	open.ExpectTasks(t, a, b)

	open.Move(t, b, MoveOptions{
		Before: &a,
	})
	open.ExpectTasks(t, b, a)

	inProgress.Move(t, a, MoveOptions{
		Transition: "Start progress",
	})
	open.ExpectTasks(t, b)
	inProgress.ExpectTasks(t, a)

	inProgress.Move(t, b, MoveOptions{
		Transition: "Start progress",
	})
	open.ExpectTasks(t)
	inProgress.ExpectTasks(t, a, b)

	done.Move(t, a, MoveOptions{
		Transition: "Complete",
	})
	inProgress.ExpectTasks(t, b)
	done.ExpectTasks(t, a)

	t.Run("assignee", func(t *testing.T) {
		project.Members().Add(t, 2)

		project.AddTask(t, TaskSpec{Title: "Lab A"})
		project.AddTask(t, TaskSpec{Title: "Report", AssigneeIDs: []int{2}})
		project.AddTask(t, TaskSpec{Title: "Lab B", AssigneeIDs: []int{2}})

		shared := project.AddTask(t, TaskSpec{Title: "Lab C", AssigneeIDs: []int{1, 2}})
		project.AddTask(t, TaskSpec{Title: "Lab D", AssigneeIDs: []int{2}})

		response, err := open.Tasks(t.Context(), generated.ListBoardColumnTasksParams{
			AssigneeID: new(2),
			Q:          new("Lab"),
			Limit:      new(1),
			Offset:     new(1),
		})
		page := requireResponse(t, http.StatusOK, response, err)

		require.Len(t, page.Items, 1)
		require.Equal(t, shared.ID, page.Items[0].ID)
		require.Equal(t, []int{1, 2}, page.Items[0].AssigneeIDs)
	})
}

func TestProjectGetsBoardForWorkflowScheme(t *testing.T) {
	service := StartService(t)
	service.ApplyFixture(t, "testdata/review_workflow.sql")
	api := service.API

	project := api.CreateProject(t, generated.CreateProject{
		WorkspaceID: api.CreateWorkspace(t, "Test workspace"),
		Key:         "REVIEW",
		Name:        "Project with review",
	})
	project.ExpectOnlyBoard(t).ExpectLayout(t, "Доска с проверкой",
		ColumnSpec{
			Name:     "К работе",
			Statuses: []string{"Open"},
		},
		ColumnSpec{
			Name:     "В работе",
			Statuses: []string{"In Progress"},
		},
		ColumnSpec{
			Name:     "На проверке",
			Statuses: []string{"Review"},
		},
		ColumnSpec{
			Name:     "Готово",
			Statuses: []string{"Done"},
		},
	)
}
