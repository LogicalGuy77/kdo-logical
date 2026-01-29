package opencode

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateWorkspace_ValidDir(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	err := ValidateWorkspace(tmpDir)
	if err != nil {
		t.Errorf("ValidateWorkspace() error = %v for valid dir", err)
	}
}

func TestValidateWorkspace_NotExists(t *testing.T) {
	t.Parallel()

	err := ValidateWorkspace("/nonexistent/path/12345")
	if err == nil {
		t.Error("ValidateWorkspace() should error for non-existent path")
	}
}

func TestValidateWorkspace_EmptyPath(t *testing.T) {
	t.Parallel()

	err := ValidateWorkspace("")
	if err == nil {
		t.Error("ValidateWorkspace() should error for empty path")
	}
}

func TestValidateWorkspace_NotDir(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "file.txt")
	if err := os.WriteFile(filePath, []byte("test"), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	err := ValidateWorkspace(filePath)
	if err == nil {
		t.Error("ValidateWorkspace() should error for file path")
	}
}

func TestResolveWorkspace_EmptyPath(t *testing.T) {
	t.Parallel()

	path, err := ResolveWorkspace("")
	if err != nil {
		t.Fatalf("ResolveWorkspace() error = %v", err)
	}

	cwd, _ := os.Getwd()
	if path != cwd {
		t.Errorf("ResolveWorkspace('') = %s, want %s", path, cwd)
	}
}

func TestResolveWorkspace_RelativePath(t *testing.T) {
	t.Parallel()

	path, err := ResolveWorkspace(".")
	if err != nil {
		t.Fatalf("ResolveWorkspace() error = %v", err)
	}

	if !filepath.IsAbs(path) {
		t.Errorf("ResolveWorkspace('.') = %s, want absolute path", path)
	}
}

func TestHasWorkspaceConfig(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	// Initially no config
	if HasWorkspaceConfig(tmpDir) {
		t.Error("HasWorkspaceConfig() = true for dir without .kdo")
	}

	// Create .kdo directory
	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.Mkdir(kdoDir, 0o755); err != nil {
		t.Fatalf("Failed to create .kdo dir: %v", err)
	}

	if !HasWorkspaceConfig(tmpDir) {
		t.Error("HasWorkspaceConfig() = false for dir with .kdo")
	}
}

func TestHasDotenvFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	// Initially no .env
	if HasDotenvFile(tmpDir) {
		t.Error("HasDotenvFile() = true for dir without .env")
	}

	// Create .env file
	envPath := filepath.Join(tmpDir, ".env")
	if err := os.WriteFile(envPath, []byte("KEY=value"), 0o644); err != nil {
		t.Fatalf("Failed to create .env file: %v", err)
	}

	if !HasDotenvFile(tmpDir) {
		t.Error("HasDotenvFile() = false for dir with .env")
	}
}

func TestGetWorkspaceInfo(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	// Create .kdo and .env
	if err := os.Mkdir(filepath.Join(tmpDir, ".kdo"), 0o755); err != nil {
		t.Fatalf("Failed to create .kdo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte("KEY=val"), 0o644); err != nil {
		t.Fatalf("Failed to create .env: %v", err)
	}

	info, err := GetWorkspaceInfo(tmpDir)
	if err != nil {
		t.Fatalf("GetWorkspaceInfo() error = %v", err)
	}

	if !info.HasConfig {
		t.Error("HasConfig should be true")
	}
	if !info.HasDotenv {
		t.Error("HasDotenv should be true")
	}
	if info.AbsolutePath == "" {
		t.Error("AbsolutePath should not be empty")
	}
}

func TestGetWorkspaceInfo_InvalidPath(t *testing.T) {
	t.Parallel()

	_, err := GetWorkspaceInfo("/nonexistent/path/12345")
	if err == nil {
		t.Error("GetWorkspaceInfo() should error for invalid path")
	}
}
