package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUninstallConfigDir(t *testing.T) {
	// Create a temp directory to simulate ~/.kdo
	tmpDir := t.TempDir()
	originalConfigDir := os.Getenv("HOME")
	t.Setenv("HOME", tmpDir)
	defer func() {
		if originalConfigDir != "" {
			_ = os.Setenv("HOME", originalConfigDir)
		}
	}()

	// Create the .kdo directory
	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create test dir: %v", err)
	}

	// Create a test config file
	configFile := filepath.Join(kdoDir, "config.yaml")
	if err := os.WriteFile(configFile, []byte("test: value"), 0o644); err != nil {
		t.Fatalf("failed to create test config: %v", err)
	}

	// Verify directory exists
	if _, err := os.Stat(kdoDir); os.IsNotExist(err) {
		t.Fatal("test setup failed: directory should exist")
	}

	// Run uninstall (not dry run)
	uninstallDryRun = false
	if err := uninstallConfigDir(); err != nil {
		t.Fatalf("uninstallConfigDir failed: %v", err)
	}

	// Verify directory was removed
	if _, err := os.Stat(kdoDir); !os.IsNotExist(err) {
		t.Error("config directory should have been removed")
	}
}

func TestUninstallConfigDirDryRun(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Create the .kdo directory
	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create test dir: %v", err)
	}

	// Run uninstall in dry run mode
	uninstallDryRun = true
	defer func() { uninstallDryRun = false }()

	if err := uninstallConfigDir(); err != nil {
		t.Fatalf("uninstallConfigDir failed: %v", err)
	}

	// Verify directory still exists (dry run)
	if _, err := os.Stat(kdoDir); os.IsNotExist(err) {
		t.Error("config directory should NOT have been removed in dry run")
	}
}

func TestUninstallSessionData(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", tmpDir)

	// Create the kdo state directory
	kdoStateDir := filepath.Join(tmpDir, "kdo", "operational-memory")
	if err := os.MkdirAll(kdoStateDir, 0o755); err != nil {
		t.Fatalf("failed to create test dir: %v", err)
	}

	// Create a test session file
	sessionFile := filepath.Join(kdoStateDir, "test-session.json")
	if err := os.WriteFile(sessionFile, []byte("{}"), 0o644); err != nil {
		t.Fatalf("failed to create test session: %v", err)
	}

	// Run uninstall (not dry run)
	uninstallDryRun = false
	if err := uninstallSessionData(); err != nil {
		t.Fatalf("uninstallSessionData failed: %v", err)
	}

	// Verify directory was removed
	kdoDir := filepath.Join(tmpDir, "kdo")
	if _, err := os.Stat(kdoDir); !os.IsNotExist(err) {
		t.Error("session data directory should have been removed")
	}
}

func TestUninstallSessionDataNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", tmpDir)

	// Don't create the directory - test handling of missing dir
	uninstallDryRun = false
	if err := uninstallSessionData(); err != nil {
		t.Fatalf("uninstallSessionData should not fail for missing dir: %v", err)
	}
}

func TestUninstallDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("XDG_STATE_HOME", tmpDir)

	// Create directories
	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create .kdo dir: %v", err)
	}

	kdoStateDir := filepath.Join(tmpDir, "kdo")
	if err := os.MkdirAll(kdoStateDir, 0o755); err != nil {
		t.Fatalf("failed to create state dir: %v", err)
	}

	// Test with keepSet empty (remove all)
	uninstallDryRun = false
	keepSet := make(map[string]bool)

	if err := uninstallDirectories(keepSet); err != nil {
		t.Fatalf("uninstallDirectories failed: %v", err)
	}

	// Both should be removed
	if _, err := os.Stat(kdoDir); !os.IsNotExist(err) {
		t.Error(".kdo directory should have been removed")
	}
	if _, err := os.Stat(kdoStateDir); !os.IsNotExist(err) {
		t.Error("state directory should have been removed")
	}
}

func TestUninstallDirectoriesWithKeep(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("XDG_STATE_HOME", tmpDir)

	// Create directories
	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create .kdo dir: %v", err)
	}

	kdoStateDir := filepath.Join(tmpDir, "kdo")
	if err := os.MkdirAll(kdoStateDir, 0o755); err != nil {
		t.Fatalf("failed to create state dir: %v", err)
	}

	// Test with keepSet containing config
	uninstallDryRun = false
	keepSet := map[string]bool{"config": true}

	if err := uninstallDirectories(keepSet); err != nil {
		t.Fatalf("uninstallDirectories failed: %v", err)
	}

	// Config should be kept, sessions removed
	if _, err := os.Stat(kdoDir); os.IsNotExist(err) {
		t.Error(".kdo directory should have been kept")
	}
	if _, err := os.Stat(kdoStateDir); !os.IsNotExist(err) {
		t.Error("state directory should have been removed")
	}
}
