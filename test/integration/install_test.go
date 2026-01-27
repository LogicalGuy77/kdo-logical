//go:build integration

package integration

import (
	"context"
	"os"
	"testing"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
)

func TestInstallPullImage(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}
	if os.Getenv("KDO_INTEGRATION_PULL") == "" {
		t.Skip("KDO_INTEGRATION_PULL not set")
	}

	client, err := dockeradapter.NewCompatClient()
	if err != nil {
		t.Fatalf("failed to create docker client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	image := "ghcr.io/actualyze-ai/kdo:latest"

	if err := client.PullImage(ctx, image, nil); err != nil {
		t.Fatalf("pull failed: %v", err)
	}

	exists, err := client.ImageExists(ctx, image)
	if err != nil {
		t.Fatalf("image exists check failed: %v", err)
	}
	if !exists {
		t.Fatalf("expected image to exist after pull")
	}
}
