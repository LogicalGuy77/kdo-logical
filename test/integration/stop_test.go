//go:build integration

package integration

import (
	"context"
	"os"
	"testing"
	"time"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
)

func TestStopContainerGraceful(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	client, err := dockeradapter.NewCompatClient()
	if err != nil {
		t.Fatalf("failed to create docker client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	if err := client.PullImage(ctx, "alpine:latest", nil); err != nil {
		t.Fatalf("failed to pull alpine: %v", err)
	}

	cfg := dockeradapter.ContainerConfig{
		Name:        "kdo-test-stop",
		Image:       "alpine:latest",
		Cmd:         []string{"sleep", "60"},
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

	if err := client.StopContainer(ctx, id, 1); err != nil {
		t.Fatalf("stop container failed: %v", err)
	}

	inspect, err := client.InspectContainer(ctx, id)
	if err != nil {
		t.Fatalf("inspect failed: %v", err)
	}
	if inspect.State != nil && inspect.State.Running {
		t.Fatalf("expected container to be stopped")
	}
}

func TestStopContainerForce(t *testing.T) {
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
		Name:        "kdo-test-stop-force",
		Image:       "alpine:latest",
		Cmd:         []string{"sleep", "60"},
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

	if err := client.StopContainer(ctx, id, 0); err != nil {
		t.Fatalf("force stop failed: %v", err)
	}

	time.Sleep(500 * time.Millisecond)
	inspect, err := client.InspectContainer(ctx, id)
	if err != nil {
		t.Fatalf("inspect failed: %v", err)
	}
	if inspect.State != nil && inspect.State.Running {
		t.Fatalf("expected container to be stopped")
	}
}
