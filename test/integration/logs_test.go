//go:build integration

package integration

import (
	"bufio"
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/docker/docker/pkg/stdcopy"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
)

func TestLogsTail(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	client, err := dockeradapter.NewCompatClient()
	if err != nil {
		t.Fatalf("failed to create docker client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	_ = client.PullImage(ctx, "alpine:latest", nil)

	cfg := dockeradapter.ContainerConfig{
		Name:        "kdo-test-logs",
		Image:       "alpine:latest",
		Cmd:         []string{"sh", "-c", "echo hello && sleep 2"},
		DevMode:     false,
		Interactive: false,
	}

	id, err := client.CreateContainer(ctx, cfg)
	if err != nil {
		t.Fatalf("create container failed: %v", err)
	}
	defer client.RemoveContainer(ctx, id, true)

	if err := client.StartContainer(ctx, id); err != nil {
		t.Fatalf("start container failed: %v", err)
	}

	time.Sleep(500 * time.Millisecond)

	reader, err := client.GetContainerLogs(ctx, id, dockeradapter.LogOptions{Tail: "10"})
	if err != nil {
		t.Fatalf("logs failed: %v", err)
	}
	defer reader.Close()

	buf := &strings.Builder{}
	writer := bufio.NewWriter(buf)
	_, _ = stdcopy.StdCopy(writer, writer, reader)
	writer.Flush()

	if !strings.Contains(buf.String(), "hello") {
		t.Fatalf("expected log output to contain hello, got %s", buf.String())
	}
}
