package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigPathAndDir(t *testing.T) {
	tmp := t.TempDir()
	setHome(t, tmp)

	if got := ConfigDir(); got != filepath.Join(tmp, ".kdo") {
		t.Fatalf("ConfigDir() = %s", got)
	}
	if got := ConfigPath(); got != filepath.Join(tmp, ".kdo", "config.yaml") {
		t.Fatalf("ConfigPath() = %s", got)
	}
}

func TestSaveAndRemoveConfig(t *testing.T) {
	tmp := t.TempDir()
	setHome(t, tmp)

	if err := SaveConfig("image", "ghcr.io/actualyze-ai/kdo"); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	path := ConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading config failed: %v", err)
	}
	if !strings.Contains(string(data), "image:") {
		t.Fatalf("expected image key in config, got: %s", string(data))
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat config failed: %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("expected file mode 0600, got %v", mode)
	}

	if removeErr := RemoveConfig("image"); removeErr != nil {
		t.Fatalf("RemoveConfig failed: %v", removeErr)
	}
	data, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading config failed: %v", err)
	}
	if strings.Contains(string(data), "image:") {
		t.Fatalf("expected image key removed, got: %s", string(data))
	}
}

func setHome(t *testing.T, dir string) {
	t.Helper()
	oldHome := os.Getenv("HOME")
	if err := os.Setenv("HOME", dir); err != nil {
		t.Fatalf("failed to set HOME: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Setenv("HOME", oldHome)
	})
}
