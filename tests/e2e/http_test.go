package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	engine "github.com/hedgehog-pm/authzed-codegen/pkg/authz/spicedb"
	"github.com/stretchr/testify/require"

	generated "github.com/hedgehog-pm/service-tracker/internal/generated/api"
)

type Client struct {
	permissions *engine.Engine
	userID      int
	url         string
	http        *http.Client
}

func (c Client) AsUser(id int) *Client {
	c.userID = id

	return &c
}

func newHTTPClient(t testing.TB) *http.Client {
	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	t.Cleanup(client.CloseIdleConnections)

	return client
}

type Response[T any] struct {
	StatusCode int
	Header     http.Header
	Body       []byte
	method     string
	path       string
}

func (r Response[T]) String() string {
	return fmt.Sprintf("%s %s returned %d\n%s", r.method, r.path, r.StatusCode, r.Body)
}

func (r Response[T]) Decode() (T, error) {
	var value T

	if err := json.Unmarshal(r.Body, &value); err != nil {
		return value, fmt.Errorf("decode JSON from %s: %w", r, err)
	}

	return value, nil
}

func (r Response[T]) DecodeError() (generated.Error, error) {
	var value generated.Error

	if err := json.Unmarshal(r.Body, &value); err != nil {
		return value, fmt.Errorf("decode error from %s: %w", r, err)
	}

	return value, nil
}

func requireResponse[T any](t testing.TB, wantStatus int, response Response[T], err error) T {
	t.Helper()

	require.NoError(t, err)
	require.Equal(t, wantStatus, response.StatusCode, "%s", response)

	value, err := response.Decode()
	require.NoError(t, err)

	return value
}

func request[T any](
	ctx context.Context, client *Client, method, path string, body any,
) (Response[T], error) {
	var content io.Reader

	contentType := "application/json"
	if raw, ok := body.([]byte); ok {
		contentType = "application/octet-stream"
		content = bytes.NewReader(raw)
	} else if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return Response[T]{}, fmt.Errorf("encode %s %s: %w", method, path, err)
		}

		content = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, client.url+path, content)
	if err != nil {
		return Response[T]{}, fmt.Errorf("prepare %s %s: %w", method, path, err)
	}

	req.Header.Set("Accept", "application/json")

	req.Header.Set("X-UserId", strconv.Itoa(client.userID))

	if content != nil {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := client.http.Do(req)
	if err != nil {
		return Response[T]{}, fmt.Errorf("send %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response[T]{}, fmt.Errorf("read %s %s response: %w", method, path, err)
	}

	return Response[T]{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       data,
		method:     method,
		path:       path,
	}, nil
}

func (c *Client) expectStatus(t testing.TB, method, path string, body any, status int) {
	t.Helper()
	res, err := request[struct{}](t.Context(), c, method, path, body)
	require.NoError(t, err)
	require.Equal(t, status, res.StatusCode, "%s", res)
}
