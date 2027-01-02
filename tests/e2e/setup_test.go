package e2e

import (
	"context"
	"io"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/modules/compose"
	"github.com/testcontainers/testcontainers-go/wait"
)

type Service struct {
	API   *Client
	stack *compose.DockerCompose
}

func StartService(t testing.TB, profiles ...string) Service {
	t.Helper()

	if os.Getenv("TRACKER_E2E") != "1" {
		t.Skip("run e2e tests with make test-e2e")
	}

	stack, err := compose.NewDockerComposeWith(
		compose.WithStackFiles("compose.yaml"),
		compose.WithProfiles(profiles...),
	)
	require.NoError(t, err)

	t.Cleanup(func() {
		if t.Failed() {
			logServices(t, stack)
		}

		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 30*time.Second)
		defer cancel()

		err := stack.Down(ctx, compose.RemoveVolumes(true), compose.RemoveImagesLocal)
		assert.NoError(t, err)
		assert.NoError(t, stack.Close())
	})

	stack.WithEnv(map[string]string{"SPICEDB_TOKEN": spiceToken})
	stack.WaitForService("spicedb", wait.ForLog("grpc server started serving"))
	stack.WaitForService("service-tracker", wait.ForListeningPort("8080/tcp"))

	ctx := t.Context()
	require.NoError(t, stack.Up(ctx))

	tracker, err := stack.ServiceContainer(ctx, "service-tracker")
	require.NoError(t, err)

	url, err := tracker.PortEndpoint(ctx, "8080/tcp", "http")
	require.NoError(t, err)

	service := Service{
		API:   &Client{url: url, http: newHTTPClient(t), userID: 1},
		stack: stack,
	}
	service.initPermissions(t)

	return service
}

func (s Service) ApplyFixture(t testing.TB, path string) {
	t.Helper()

	sql, err := os.ReadFile(path)
	require.NoError(t, err)

	db, err := s.stack.ServiceContainer(t.Context(), "postgres")
	require.NoError(t, err)

	args := []string{"psql", "-X", "-v", "ON_ERROR_STOP=1", "-U", "tracker", "-c", string(sql)}
	code, output, err := db.Exec(t.Context(), args, exec.Multiplexed())
	require.NoError(t, err)

	if code == 0 {
		return
	}

	data, err := io.ReadAll(output)
	require.NoError(t, err)
	t.Fatalf("apply fixture %s: %s", path, data)
}

func logServices(t testing.TB, stack *compose.DockerCompose) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 5*time.Second)
	defer cancel()

	for _, name := range []string{"service-tracker", "spicedb", "postgres"} {
		container, err := stack.ServiceContainer(ctx, name)
		if err != nil {
			t.Logf("find %s: %v", name, err)
			continue
		}

		logs, err := container.Logs(ctx)
		if err != nil {
			t.Logf("read %s logs: %v", name, err)
			continue
		}

		t.Logf("%s logs", name)
		_, err = io.Copy(t.Output(), logs)
		assert.NoError(t, err)
		assert.NoError(t, logs.Close())
	}
}
