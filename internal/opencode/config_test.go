package opencode

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewConfigManager(t *testing.T) {
	t.Parallel()

	cm, err := NewConfigManager()
	if err != nil {
		t.Fatalf("NewConfigManager() error = %v", err)
	}

	if cm == nil {
		t.Error("NewConfigManager() returned nil")
	}
}

func TestConfigManager_GetGlobalConfigPath(t *testing.T) {
	t.Parallel()

	cm, err := NewConfigManager()
	if err != nil {
		t.Fatalf("NewConfigManager() error = %v", err)
	}

	path := cm.GetGlobalConfigPath()
	if path == "" {
		t.Error("GetGlobalConfigPath() returned empty string")
	}

	// Should end with .kdo
	if filepath.Base(path) != ".kdo" {
		t.Errorf("GetGlobalConfigPath() = %s, want path ending with .kdo", path)
	}
}

func TestConfigManager_GetWorkspaceConfigPath(t *testing.T) {
	t.Parallel()

	cm, err := NewConfigManager()
	if err != nil {
		t.Fatalf("NewConfigManager() error = %v", err)
	}

	tests := []struct {
		name          string
		workspacePath string
		wantSuffix    string
	}{
		{"simple path", "/home/user/project", ".kdo"},
		{"nested path", "/home/user/projects/myapp", ".kdo"},
		{"relative path", ".", ".kdo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := cm.GetWorkspaceConfigPath(tt.workspacePath)
			if filepath.Base(result) != tt.wantSuffix {
				t.Errorf("GetWorkspaceConfigPath() = %s, want suffix %s", result, tt.wantSuffix)
			}
		})
	}
}

func TestConfigManager_EnsureGlobalConfigDir(t *testing.T) {
	// Cannot use t.Parallel() with t.Setenv()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	cm, err := NewConfigManager()
	if err != nil {
		t.Fatalf("NewConfigManager() error = %v", err)
	}

	err = cm.EnsureGlobalConfigDir()
	if err != nil {
		t.Fatalf("EnsureGlobalConfigDir() error = %v", err)
	}

	// Verify directory was created
	globalPath := cm.GetGlobalConfigPath()
	info, err := os.Stat(globalPath)
	if err != nil {
		t.Fatalf("Global config dir not created: %v", err)
	}
	if !info.IsDir() {
		t.Error("Global config path is not a directory")
	}

	// Verify subdirectories were created
	subdirs := []string{"agents", "commands", "skills", "templates"}
	for _, subdir := range subdirs {
		path := filepath.Join(globalPath, subdir)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("Subdirectory %s not created: %v", subdir, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("Subdirectory %s is not a directory", subdir)
		}
	}
}

func TestConfigManager_GlobalConfigExists(t *testing.T) {
	// Cannot use t.Parallel() with t.Setenv()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	cm, err := NewConfigManager()
	if err != nil {
		t.Fatalf("NewConfigManager() error = %v", err)
	}

	// Should not exist initially
	if cm.GlobalConfigExists() {
		t.Error("GlobalConfigExists() = true, want false before creation")
	}

	// Create the directory
	err = cm.EnsureGlobalConfigDir()
	if err != nil {
		t.Fatalf("EnsureGlobalConfigDir() error = %v", err)
	}

	// Should exist now
	if !cm.GlobalConfigExists() {
		t.Error("GlobalConfigExists() = false, want true after creation")
	}
}

func TestConfigManager_InitializeGlobalConfig(t *testing.T) {
	// Cannot use t.Parallel() with t.Setenv()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	cm, err := NewConfigManager()
	if err != nil {
		t.Fatalf("NewConfigManager() error = %v", err)
	}

	// InitializeGlobalConfig uses embedded.ExtractDefaults internally
	err = cm.InitializeGlobalConfig()
	if err != nil {
		t.Fatalf("InitializeGlobalConfig() error = %v", err)
	}

	// Verify directories were created
	globalPath := cm.GetGlobalConfigPath()
	expectedDirs := []string{"agents", "commands", "skills", "templates"}

	for _, dir := range expectedDirs {
		path := filepath.Join(globalPath, dir)
		info, statErr := os.Stat(path)
		if statErr != nil {
			t.Errorf("Expected directory %s not found: %v", dir, statErr)
			continue
		}
		if !info.IsDir() {
			t.Errorf("Expected %s to be a directory", dir)
		}
	}

	// Verify at least some files were extracted (from embedded defaults)
	agentsDir := filepath.Join(globalPath, "agents")
	entries, readErr := os.ReadDir(agentsDir)
	if readErr != nil {
		t.Fatalf("Failed to read agents directory: %v", readErr)
	}
	if len(entries) == 0 {
		t.Error("Expected agents directory to contain files from embedded defaults")
	}
}

func TestGetConfigPaths(t *testing.T) {
	t.Parallel()

	paths, err := GetConfigPaths("/home/user/project")
	if err != nil {
		t.Fatalf("GetConfigPaths() error = %v", err)
	}

	if paths.GlobalConfig == "" {
		t.Error("GlobalConfig is empty")
	}

	if paths.WorkspaceConfig != "/home/user/project/.kdo" {
		t.Errorf("WorkspaceConfig = %s, want /home/user/project/.kdo", paths.WorkspaceConfig)
	}

	if !filepath.IsAbs(paths.BinaryDir) || filepath.Base(paths.BinaryDir) != "bin" {
		t.Errorf("BinaryDir = %s, want absolute path ending with bin", paths.BinaryDir)
	}
}
