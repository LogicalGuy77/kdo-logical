//go:build integration

package integration

import (
	"context"
	"os"
	"testing"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
)

func TestStatusModeDetection(t *testing.T) {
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
		Name:        "kdo-test-status",
		Image:       "alpine:latest",
		Cmd:         []string{"sleep", "60"},
		DevMode:     true,
		Interactive: false,
	}

	id, err := client.CreateContainer(ctx, cfg)
	if err != nil {
		t.Fatalf("create container failed: %v", err)
	}
	defer client.RemoveContainer(ctx, id, true)

	containers, err := client.ListKDOContainers(ctx, true)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}

	found := false
	for _, ctr := range containers {
		if ctr.Name == "kdo-test-status" {
			found = true
			if ctr.Mode != "dev" {
				t.Fatalf("expected dev mode, got %s", ctr.Mode)
			}
		}
	}
	if !found {
		t.Fatalf("expected container in list")
	}
}
