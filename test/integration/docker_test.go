//go:build integration

package integration

import (
	"context"
	"os"
	"testing"
	"time"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
)

func TestDockerPing(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}
	client, err := dockeradapter.NewCompatClient()
	if err != nil {
		t.Fatalf("failed to create docker client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx); err != nil {
		t.Fatalf("docker ping failed: %v", err)
	}
}
