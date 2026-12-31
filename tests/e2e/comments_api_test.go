package e2e

import (
	"net/http"
	"strconv"
	"testing"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

type Comments struct {
	client *Client
	path   string
}

func (c *Client) Comments(task *Task) Comments {
	return Comments{client: c, path: task.path() + "/comments"}
}

func (c Comments) pathFor(id int) string {
	return c.path + "/" + strconv.Itoa(id)
}

func (c Comments) Add(t testing.TB, body string) generated.TaskComment {
	t.Helper()
	return c.create(t, generated.CreateTaskComment{Body: body})
}

func (c Comments) Reply(t testing.TB, to generated.TaskComment, body string) generated.TaskComment {
	t.Helper()
	return c.create(t, generated.CreateTaskComment{Body: body, ReplyToID: &to.ID})
}

func (c Comments) create(t testing.TB, body generated.CreateTaskComment) generated.TaskComment {
	t.Helper()
	res, err := request[generated.TaskComment](t.Context(), c.client, http.MethodPost, c.path, body)

	return requireResponse(t, http.StatusCreated, res, err)
}

func (c Comments) Edit(t testing.TB, id int, body string) generated.TaskComment {
	t.Helper()

	update := generated.UpdateTaskComment{Body: body}
	res, err := request[generated.TaskComment](t.Context(), c.client, http.MethodPut, c.pathFor(id), update)

	return requireResponse(t, http.StatusOK, res, err)
}

func (c Comments) Delete(t testing.TB, id int) {
	t.Helper()
	c.client.expectStatus(t, http.MethodDelete, c.pathFor(id), nil, http.StatusNoContent)
}

func (c Comments) List(t testing.TB, limit int) []generated.TaskCommentListItem {
	t.Helper()

	path := c.path + "?limit=" + strconv.Itoa(limit)
	res, err := request[generated.TaskCommentList](t.Context(), c.client, http.MethodGet, path, nil)

	return requireResponse(t, http.StatusOK, res, err).Items
}
