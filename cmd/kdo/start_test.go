package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/actualyze-ai/kdo/internal/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/spf13/viper"
)

func TestRequireAPIKey(t *testing.T) {
	viper.Reset()
	old := os.Getenv("OPENROUTER_API_KEY")
	_ = os.Unsetenv("OPENROUTER_API_KEY")
	defer func() { _ = os.Setenv("OPENROUTER_API_KEY", old) }()

	_, _, err := requireAPIKey("")
	if err == nil || err != internalErrors.ErrMissingAPIKey {
		t.Fatalf("expected missing api key error")
	}

	viper.Set("api-key", "from-config")
	key, _, err := requireAPIKey("")
	if err != nil || key != "from-config" {
		t.Fatalf("expected api key from config")
	}
}

func TestResolveContainerName(t *testing.T) {
	viper.Reset()
	viper.Set("container-name", "kdo")
	if name := resolveContainerName(false, ""); name != "kdo" {
		t.Fatalf("expected prod default kdo, got %s", name)
	}
	if name := resolveContainerName(true, ""); name != "kdo-dev" {
		t.Fatalf("expected dev default kdo-dev, got %s", name)
	}
	viper.Set("container-name", "custom")
	if name := resolveContainerName(false, ""); name != "custom" {
		t.Fatalf("expected custom name, got %s", name)
	}
}

func TestBuildStartMountsDevMode(t *testing.T) {
	repoRoot := "/tmp/repo"
	workdir := "/tmp/work"
	home := "/tmp/home"
	mounts := buildStartMounts(true, false, repoRoot, workdir, home)

	want := []struct {
		source string
		target string
		ro     bool
	}{
		{workdir, "/workspace", false},
		{filepath.Join(home, ".kdo"), "/root/.kdo", false},
		{filepath.Join(repoRoot, "defaults"), "/root/.opencode", false},
		{filepath.Join(repoRoot, "cmd"), "/app/cmd", false},
		{filepath.Join(repoRoot, "internal"), "/app/internal", false},
		{filepath.Join(repoRoot, "go.mod"), "/app/go.mod", false},
		{filepath.Join(repoRoot, "go.sum"), "/app/go.sum", false},
		{filepath.Join(home, ".ssh"), "/root/.ssh", true},
	}

	for _, expected := range want {
		if !mountExists(mounts, expected.source, expected.target, expected.ro) {
			t.Fatalf("expected mount %s -> %s (ro=%v)", expected.source, expected.target, expected.ro)
		}
	}
}

func mountExists(mounts []docker.MountConfig, source, target string, ro bool) bool {
	for _, m := range mounts {
		if m.Source == source && m.Target == target && m.ReadOnly == ro {
			return true
		}
	}
	return false
}
