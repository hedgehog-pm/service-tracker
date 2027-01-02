package e2e

import (
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/exec"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

func attachmentPath(task *Task, name string) string {
	return task.path() + "/attachments?name=" + url.QueryEscape(name)
}

func (c *Client) Upload(t testing.TB, task *Task, name string, data []byte) generated.TaskAttachment {
	t.Helper()
	res, err := request[generated.TaskAttachment](t.Context(), c, http.MethodPost, attachmentPath(task, name), data)

	return requireResponse(t, http.StatusCreated, res, err)
}

func (c *Client) Attachments(t testing.TB, task *Task) []generated.TaskAttachment {
	t.Helper()
	res, err := request[generated.TaskAttachmentList](t.Context(), c, http.MethodGet, task.path()+"/attachments", nil)

	return requireResponse(t, http.StatusOK, res, err).Items
}

func (c *Client) Download(t testing.TB, file generated.TaskAttachment) []byte {
	t.Helper()
	res, err := request[struct{}](t.Context(), c, http.MethodGet, strings.TrimPrefix(file.DownloadURL, "/api"), nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, "application/octet-stream", res.Header.Get("Content-Type"))
	require.Equal(t, "nosniff", res.Header.Get("X-Content-Type-Options"))
	require.Equal(t, "private, no-store", res.Header.Get("Cache-Control"))
	disposition, params, err := mime.ParseMediaType(res.Header.Get("Content-Disposition"))
	require.NoError(t, err)
	require.Equal(t, "attachment", disposition)
	require.Equal(t, file.Name, params["filename"])

	return res.Body
}

func (s Service) ExpectRemoved(t testing.TB, files ...generated.TaskAttachment) {
	t.Helper()
	container, err := s.stack.ServiceContainer(t.Context(), "s3")
	require.NoError(t, err)

	for _, file := range files {
		require.Eventually(t, func() bool {
			cmd := []string{"sh", "-ec", `curl -sSI -o /dev/null -w '%{http_code}' \
 --aws-sigv4 aws:amz:us-east-1:s3 \
 -u "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY" \
 "http://127.0.0.1:8333/$S3_BUCKET/$1"`, "head", file.ID}

			code, out, err := container.Exec(t.Context(), cmd, exec.Multiplexed())
			if err != nil || code != 0 {
				return false
			}

			status, err := io.ReadAll(out)

			return err == nil && string(status) == "404"
		}, 20*time.Second, time.Second, "object %s", file.ID)
	}
}
