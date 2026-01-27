package main

import (
	"os"
	"path/filepath"
	"testing"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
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

func mountExists(mounts []dockeradapter.MountConfig, source, target string, ro bool) bool {
	for _, m := range mounts {
		if m.Source == source && m.Target == target && m.ReadOnly == ro {
			return true
		}
	}
	return false
}

func TestValidateUserIDs(t *testing.T) {
	tests := []struct {
		name    string
		uid     int
		gid     int
		wantErr bool
		errMsg  string
	}{
		{"valid non-root", 1000, 1000, false, ""},
		{"root uid rejected", 0, 1000, true, "UID 0"},
		{"root gid rejected", 1000, 0, true, "GID 0"},
		{"both root rejected", 0, 0, true, "UID 0"},
		{"negative uid allowed", -1, 1000, false, ""},
		{"negative gid allowed", 1000, -1, false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateUserIDs(tt.uid, tt.gid)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.errMsg)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestResolveUserConfigRejectsRoot(t *testing.T) {
	tests := []struct {
		name    string
		uid     int
		gid     int
		wantErr bool
	}{
		{"explicit uid 0 rejected", 0, 1000, true},
		{"explicit gid 0 rejected", 1000, 0, true},
		{"valid explicit ids", 1000, 1000, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := resolveUserConfig("", tt.uid, tt.gid)
			if tt.wantErr && err == nil {
				t.Fatal("expected error for root user/group")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestResolveUserConfigAutoDetect(t *testing.T) {
	// Test auto-detection (no explicit flags)
	info, err := resolveUserConfig("", -1, -1)

	// If running as root, expect error; otherwise expect success
	if err != nil {
		if info != nil {
			t.Fatal("expected nil info on error")
		}
		// Running as root is expected to fail
		return
	}

	if info.UID <= 0 {
		t.Fatalf("expected positive UID, got %d", info.UID)
	}
	if info.GID <= 0 {
		t.Fatalf("expected positive GID, got %d", info.GID)
	}
	if info.Username == "" {
		t.Fatal("expected non-empty username")
	}
}
