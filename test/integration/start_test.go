//go:build integration

package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/docker/docker/api/types"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
)

func TestContainerLabelsAndMounts(t *testing.T) {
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

	tmp := t.TempDir()
	defaultsDir := filepath.Join(tmp, "defaults")
	cmdDir := filepath.Join(tmp, "cmd")
	internalDir := filepath.Join(tmp, "internal")
	workdir := filepath.Join(tmp, "work")
	homeDir := filepath.Join(tmp, "home")
	_ = os.MkdirAll(defaultsDir, 0755)
	_ = os.MkdirAll(cmdDir, 0755)
	_ = os.MkdirAll(internalDir, 0755)
	_ = os.MkdirAll(workdir, 0755)
	_ = os.MkdirAll(filepath.Join(homeDir, ".kdo"), 0755)
	_ = os.MkdirAll(filepath.Join(homeDir, ".ssh"), 0755)
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module test"), 0644)
	_ = os.WriteFile(filepath.Join(tmp, "go.sum"), []byte(""), 0644)

	mounts := []dockeradapter.MountConfig{
		{Source: workdir, Target: "/workspace", ReadOnly: false},
		{Source: filepath.Join(homeDir, ".kdo"), Target: "/root/.kdo", ReadOnly: false},
		{Source: defaultsDir, Target: "/root/.opencode", ReadOnly: false},
		{Source: cmdDir, Target: "/app/cmd", ReadOnly: false},
		{Source: internalDir, Target: "/app/internal", ReadOnly: false},
		{Source: filepath.Join(tmp, "go.mod"), Target: "/app/go.mod", ReadOnly: false},
		{Source: filepath.Join(tmp, "go.sum"), Target: "/app/go.sum", ReadOnly: false},
		{Source: filepath.Join(homeDir, ".ssh"), Target: "/root/.ssh", ReadOnly: true},
	}

	cfg := dockeradapter.ContainerConfig{
		Name:    "kdo-test-start",
		Image:   "alpine:latest",
		DevMode: true,
		EnvVars: map[string]string{
			"OPENROUTER_API_KEY": "test",
			"OPENROUTER_MODEL":   "model",
			"GITHUB_TOKEN":       "token",
			"TAVILY_API_KEY":     "tavily",
		},
		Mounts:      mounts,
		Interactive: false,
	}

	id, err := client.CreateContainer(ctx, cfg)
	if err != nil {
		t.Fatalf("create container failed: %v", err)
	}
	defer client.RemoveContainer(ctx, id, true)

	inspect, err := client.InspectContainer(ctx, id)
	if err != nil {
		t.Fatalf("inspect failed: %v", err)
	}
	if inspect.Config.Labels["com.kodeops.managed"] != "true" {
		t.Fatalf("expected managed label")
	}
	if inspect.Config.Labels["com.kodeops.mode"] != "dev" {
		t.Fatalf("expected dev mode label")
	}

	if !envContains(inspect.Config.Env, "OPENROUTER_API_KEY=test") {
		t.Fatalf("expected OPENROUTER_API_KEY env to be set")
	}
	if !envContains(inspect.Config.Env, "OPENROUTER_MODEL=model") {
		t.Fatalf("expected OPENROUTER_MODEL env to be set")
	}
	if !envContains(inspect.Config.Env, "GITHUB_TOKEN=token") {
		t.Fatalf("expected GITHUB_TOKEN env to be set")
	}
	if !envContains(inspect.Config.Env, "TAVILY_API_KEY=tavily") {
		t.Fatalf("expected TAVILY_API_KEY env to be set")
	}

	if !mountHasTarget(inspect.Mounts, "/root/.opencode") {
		t.Fatalf("expected defaults mount")
	}
	if !mountHasTarget(inspect.Mounts, "/root/.ssh") {
		t.Fatalf("expected ssh mount")
	}
}

func envContains(env []string, value string) bool {
	for _, item := range env {
		if item == value {
			return true
		}
	}
	return false
}

func mountHasTarget(mounts []types.MountPoint, target string) bool {
	for _, mount := range mounts {
		if mount.Destination == target {
			return true
		}
	}
	return false
}
