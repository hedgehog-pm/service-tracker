package e2e

import (
	"net/http"
	"testing"

	contracts "github.com/hedgehog-pm/authz-contracts"
	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func TestTaskAttachments(t *testing.T) {
	service := StartService(t, "attachments")
	api := service.API
	workspaceID := api.CreateWorkspace(t, "Course")
	project := api.CreateProject(t, generated.CreateProject{
		WorkspaceID: workspaceID,
		Name:        "Coursework",
		Key:         "LAB",
	})
	task := project.AddTask(t, TaskSpec{Title: "Report"})
	author := api.AsUser(2)
	reader := api.AsUser(3)

	project.Grant(t, author, contracts.ProjectRoleTaskComment)
	api.SeedPermissions(t, project.Resource().Participant(reader.Subject()))

	t.Run("markdown", func(t *testing.T) {
		data := []byte{0, 255, 42, 128}
		file := author.Upload(t, task, "Отчёт 1.pdf", data)
		require.Equal(t, 2, file.AuthorID)
		require.Equal(t, int64(len(data)), file.Size)
		require.Equal(t, "/api"+task.path()+"/attachments/"+file.ID, file.DownloadURL)
		require.Equal(t, []generated.TaskAttachment{file}, reader.Attachments(t, task))

		link := "[Отчёт](" + file.DownloadURL + ")"
		comment := author.Comments(task).Add(t, link)
		require.Equal(t, &link, comment.Body)
		res, err := api.UpdateTask(t.Context(), task, generated.UpdateTask{
			Title:       task.Title,
			PriorityID:  task.PriorityID,
			Description: link,
		})
		updated := requireResponse(t, http.StatusOK, res, err)
		require.Equal(t, link, updated.Description)

		author.Comments(task).Delete(t, comment.ID)
		require.Equal(t, data, reader.Download(t, file))
	})

	t.Run("permissions", func(t *testing.T) {
		file := api.Upload(t, task, "feedback.md", []byte("OK"))
		path := task.path() + "/attachments/" + file.ID
		reader.expectStatus(t, http.MethodPost, attachmentPath(task, file.Name), []byte("No"), http.StatusForbidden)
		api.AsUser(4).expectStatus(t, http.MethodGet, path, nil, http.StatusForbidden)
		author.expectStatus(t, http.MethodDelete, path, nil, http.StatusForbidden)
		other := project.AddTask(t, TaskSpec{Title: "Other"})
		api.expectStatus(t, http.MethodGet, other.path()+"/attachments/"+file.ID, nil, http.StatusNotFound)
		api.expectStatus(t, http.MethodDelete, other.path()+"/attachments/"+file.ID, nil, http.StatusNotFound)
	})

	t.Run("invalid file", func(t *testing.T) {
		author.expectStatus(t, http.MethodPost, attachmentPath(task, "json"), "text", http.StatusUnsupportedMediaType)
		author.expectStatus(t, http.MethodPost, attachmentPath(task, "../report"), []byte("x"), http.StatusBadRequest)
		author.expectStatus(t, http.MethodPost, attachmentPath(task, "empty"), []byte{}, http.StatusBadRequest)
		author.expectStatus(t, http.MethodPost, attachmentPath(task, "big"), make([]byte, 10<<20+1), http.StatusRequestEntityTooLarge)
	})

	t.Run("cleanup", func(t *testing.T) {
		draft := project.AddTask(t, TaskSpec{Title: "Draft"})
		first := author.Upload(t, draft, "report.txt", []byte("a"))
		second := author.Upload(t, draft, "report.txt", []byte("b"))
		third := api.Upload(t, draft, "notes.txt", []byte("c"))
		path := draft.path() + "/attachments/"
		author.expectStatus(t, http.MethodDelete, path+first.ID, nil, http.StatusNoContent)
		reader.expectStatus(t, http.MethodGet, path+first.ID, nil, http.StatusNotFound)
		require.Equal(t, []byte("b"), reader.Download(t, second))
		api.expectStatus(t, http.MethodDelete, path+second.ID, nil, http.StatusNoContent)
		api.expectStatus(t, http.MethodDelete, draft.path(), nil, http.StatusNoContent)
		exam := api.CreateProject(t, generated.CreateProject{
			WorkspaceID: workspaceID,
			Name:        "Exams",
			Key:         "EXAM",
		})
		question := exam.AddTask(t, TaskSpec{Title: "Question"})
		fourth := api.Upload(t, question, "question.txt", []byte("d"))
		api.expectStatus(t, http.MethodDelete, exam.path, nil, http.StatusNoContent)
		service.ExpectRemoved(t, first, second, third, fourth)
	})
}
