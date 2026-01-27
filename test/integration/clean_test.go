//go:build integration

package integration

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
)

func TestCleanDryRun(t *testing.T) {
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
		Name:        "kdo-test-clean",
		Image:       "alpine:latest",
		Cmd:         []string{"sleep", "1"},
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

	repoRoot := findRepoRoot(t)
	binPath := filepath.Join(t.TempDir(), "kdo")
	build := exec.Command("go", "build", "-o", binPath, "./cmd/kdo")
	build.Dir = repoRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}

	cmd := exec.Command(binPath, "clean", "--dry-run")
	cmd.Env = append(os.Environ(), "NO_COLOR=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("clean dry-run failed: %v\n%s", err, out)
	}

	if !strings.Contains(string(out), "kdo-test-clean") {
		t.Fatalf("expected dry-run output to mention container, got %s", out)
	}
}
