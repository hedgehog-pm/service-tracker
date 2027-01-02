package e2e

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func TestTaskDirectory(t *testing.T) {
	api := StartService(t).API
	member := api.AsUser(2)
	course := api.CreateWorkspace(t, "Course")
	app := api.CreateProject(t, generated.CreateProject{WorkspaceID: course, Key: "APP", Name: "Mobile"})
	hidden := api.CreateProject(t, generated.CreateProject{WorkspaceID: course, Key: "KEY", Name: "Answers"})
	web := api.CreateProject(t, generated.CreateProject{
		WorkspaceID: api.CreateWorkspace(t, "Internship"),
		Key:         "WEB",
		Name:        "Website",
	})

	app.Members().Add(t, 2)
	hidden.Members().Add(t, 2)
	web.Members().Add(t, 2)
	api.SeedPermissions(t, app.Resource().Participant(member.Subject()))
	web.Grant(t, member, contracts.ProjectRoleTaskCreate)

	due := time.Date(2030, 5, 5, 0, 0, 0, 0, time.UTC)
	shared := app.AddTask(t, TaskSpec{Title: "Prototype", DueDate: due, AssigneeIDs: []int{1, 2}})
	later := app.AddTask(t, TaskSpec{Title: "Release", DueDate: due.AddDate(0, 0, 1), AssigneeIDs: []int{2}})
	done := app.AddTask(t, TaskSpec{Title: "Design", DueDate: due.AddDate(0, 0, -1)})
	done.Transition(t, "Start progress", "Complete")

	backlog := app.AddTask(t, TaskSpec{Title: "Ideas"})
	own := member.Project(web.ID).AddTask(t, TaskSpec{Title: "Landing"})
	private := hidden.AddTask(t, TaskSpec{Title: "Solution", DueDate: due.AddDate(0, 0, -2), AssigneeIDs: []int{2}})

	t.Run("assigned", func(t *testing.T) {
		page := member.ExpectDirectory(t, "", shared, later)
		item := page.Items[0]
		require.Equal(t, app.ID, item.ProjectID)
		require.Equal(t, "Mobile", item.ProjectName)
		require.Equal(t, shared.Key, item.Key)
		require.Equal(t, shared.Title, item.Title)
		require.Equal(t, new(1), item.CreatedBy)
		require.Equal(t, shared.DueDate, item.DueDate)
		require.Equal(t, shared.StatusID, item.Status.ID)
		require.Equal(t, shared.PriorityID, item.Priority.ID)
		require.ElementsMatch(t, []int{1, 2}, item.AssigneeIDs)
	})
	t.Run("scope", func(t *testing.T) {
		member.ExpectDirectory(t, "scope=created", own)
		member.ExpectDirectory(t, "scope=all", shared, later, own, backlog, done)
		api.AsUser(3).ExpectDirectory(t, "scope=all")
	})
	t.Run("pagination", func(t *testing.T) {
		member.ExpectDirectory(t, "scope=assigned&limit=1", shared)

		page := member.ExpectDirectory(t, "limit=1&offset=1", later)
		require.Equal(t, 1, page.Limit)
		require.Equal(t, 1, page.Offset)
		member.ExpectDirectory(t, "limit=1&offset=2")
	})
	t.Run("filters", func(t *testing.T) {
		member.ExpectDirectory(t, "scope=all&workspace_id="+strconv.Itoa(course), shared, later, backlog, done)
		member.ExpectDirectory(t, "scope=all&status_id="+strconv.Itoa(done.StatusID), done)
		member.ExpectDirectory(t, "assignee_id=1", shared)
		member.ExpectDirectory(t, "scope=all&q=otyp", shared)
		member.ExpectDirectory(t, "scope=all&q="+later.Key, later)
		member.ExpectDirectory(t, "scope=all&q=site", own)
	})
	t.Run("watch", func(t *testing.T) {
		member.Watch(t, backlog)
		member.Watch(t, backlog)

		page := member.ExpectDirectory(t, "scope=watching", backlog)
		require.True(t, page.Items[0].Watching)
		member.ExpectDirectory(t, "", shared, later)
		api.ExpectDirectory(t, "scope=watching")

		api.Watch(t, backlog)
		member.Unwatch(t, backlog)
		member.Unwatch(t, backlog)
		member.ExpectDirectory(t, "scope=watching")
		api.ExpectDirectory(t, "scope=watching", backlog)

		res, err := request[generated.Task](t.Context(), api, http.MethodGet, backlog.path(), nil)
		require.Equal(t, backlog.Task, requireResponse(t, http.StatusOK, res, err))
	})
	t.Run("access", func(t *testing.T) {
		wrongProject := web.path + "/tasks/" + strconv.Itoa(shared.ID) + "/watch"

		for _, method := range []string{http.MethodPut, http.MethodDelete} {
			member.expectStatus(t, method, private.path()+"/watch", nil, http.StatusForbidden)
			member.expectStatus(t, method, wrongProject, nil, http.StatusNotFound)
		}
	})
	t.Run("cleanup", func(t *testing.T) {
		member.Watch(t, later)
		member.Watch(t, own)
		api.expectStatus(t, http.MethodDelete, later.path(), nil, http.StatusNoContent)
		member.ExpectDirectory(t, "scope=watching", own)
		api.expectStatus(t, http.MethodDelete, web.path, nil, http.StatusNoContent)
		member.ExpectDirectory(t, "scope=watching")
	})
}
