//go:build integration

package integration

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
)

func TestExecCommand(t *testing.T) {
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
		Name:        "kdo-test-exec",
		Image:       "alpine:latest",
		Cmd:         []string{"sleep", "30"},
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

	stdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe failed: %v", err)
	}
	os.Stdout = w
	defer func() {
		os.Stdout = stdout
		_ = r.Close()
	}()

	err = client.ExecInContainer(ctx, id, []string{"echo", "hello"}, dockeradapter.ExecOptions{Interactive: false, TTY: false})
	if err != nil {
		t.Fatalf("exec failed: %v", err)
	}

	_ = w.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)
	if !bytes.Contains(buf.Bytes(), []byte("hello")) {
		t.Fatalf("expected exec output to contain hello")
	}

	time.Sleep(100 * time.Millisecond)
}
