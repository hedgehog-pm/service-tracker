package e2e

import (
	"net/http"
	"testing"

	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func TestTaskComments(t *testing.T) {
	api := StartService(t).API
	workspaceID := api.CreateWorkspace(t, "Course")
	project := api.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Name:        "Coursework",
		Key:         "LAB",
	})
	author := api.AsUser(2)
	reader := api.AsUser(3)

	project.Grant(t, author, contracts.ProjectRoleTaskComment)
	api.SeedPermissions(t, project.Resource().Participant(reader.Subject()))

	t.Run("reply", func(t *testing.T) {
		task := project.AddTask(t, TaskSpec{Title: "Review"})
		comments := author.Comments(task)
		original := comments.Add(t, "Ready")
		reply := api.Comments(task).Reply(t, original, "Thanks")
		edited := comments.Edit(t, original.ID, "Ready now")
		require.Equal(t, 2, edited.AuthorID)

		page := reader.Comments(task).List(t, 1)
		require.Len(t, page, 1)
		require.Equal(t, reply.ID, page[0].ID)
		require.Equal(t, &original.ID, page[0].ReplyToID)
		require.Equal(t, &generated.TaskCommentPreview{
			AuthorID: edited.AuthorID,
			Body:     edited.Body,
		}, page[0].ReplyPreview)

		comments.Delete(t, original.ID)
		page = comments.List(t, 2)
		require.Len(t, page, 2)
		require.True(t, page[1].Deleted)
		require.Nil(t, page[1].Body)
		require.NotNil(t, page[0].ReplyPreview)
		require.True(t, page[0].ReplyPreview.Deleted)
		require.Nil(t, page[0].ReplyPreview.Body)
		require.Equal(t, reply.Body, page[0].Body)

		body := generated.CreateTaskComment{Body: "Late", ReplyToID: &original.ID}
		author.expectStatus(t, http.MethodPost, comments.path, body, http.StatusNotFound)
	})

	t.Run("moderation", func(t *testing.T) {
		task := project.AddTask(t, TaskSpec{Title: "Discussion"})
		comments := api.Comments(task)
		original := author.Comments(task).Add(t, "Question")
		update := generated.UpdateTaskComment{Body: "Changed"}
		api.expectStatus(t, http.MethodPut, comments.pathFor(original.ID), update, http.StatusNotFound)
		comments.Delete(t, original.ID)
		api.expectStatus(t, http.MethodGet, comments.pathFor(original.ID), nil, http.StatusNotFound)
		require.Empty(t, comments.List(t, 10))

		other := comments.Add(t, "Answer")
		author.expectStatus(t, http.MethodDelete, comments.pathFor(other.ID), nil, http.StatusForbidden)
	})

	t.Run("read only", func(t *testing.T) {
		task := project.AddTask(t, TaskSpec{Title: "Feedback"})
		comments := reader.Comments(task)
		comment := api.Comments(task).Add(t, "Done")
		reader.expectStatus(t, http.MethodGet, comments.pathFor(comment.ID), nil, http.StatusOK)

		body := generated.CreateTaskComment{Body: "Hi"}
		reader.expectStatus(t, http.MethodPost, comments.path, body, http.StatusForbidden)
		api.AsUser(4).expectStatus(t, http.MethodGet, comments.path, nil, http.StatusForbidden)
	})

	t.Run("other task", func(t *testing.T) {
		first := project.AddTask(t, TaskSpec{Title: "First"})
		second := project.AddTask(t, TaskSpec{Title: "Second"})
		original := api.Comments(first).Add(t, "Question")
		comments := api.Comments(second)
		body := generated.CreateTaskComment{Body: "Answer", ReplyToID: &original.ID}
		api.expectStatus(t, http.MethodPost, comments.path, body, http.StatusNotFound)
		api.expectStatus(t, http.MethodDelete, comments.pathFor(original.ID), nil, http.StatusNotFound)
		api.expectStatus(t, http.MethodDelete, first.path(), nil, http.StatusNoContent)
	})

	t.Run("delete project", func(t *testing.T) {
		course := api.CreateProject(t, generated.CreateProject{
			WorkspaceID: workspaceID,
			Name:        "Exams",
			Key:         "EXAM",
		})
		task := course.AddTask(t, TaskSpec{Title: "Question"})
		comments := api.Comments(task)
		original := comments.Add(t, "Ready")
		comments.Reply(t, original, "Good")
		api.expectStatus(t, http.MethodDelete, course.path, nil, http.StatusNoContent)
	})
}
