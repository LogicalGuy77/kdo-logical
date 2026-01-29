package opencode

import (
	"path/filepath"
	"testing"
)

func TestNewBinaryManager(t *testing.T) {
	t.Parallel()

	bm, err := NewBinaryManager()
	if err != nil {
		t.Logf("NewBinaryManager error (may be expected): %v", err)
		return
	}

	if bm == nil {
		t.Error("NewBinaryManager returned nil without error")
	}
}

func TestBinaryManager_GetBinaryPath(t *testing.T) {
	t.Parallel()

	bm, err := NewBinaryManager()
	if err != nil {
		t.Skipf("Skipping on unsupported platform: %v", err)
	}

	path, err := bm.GetBinaryPath()
	if err != nil {
		t.Errorf("GetBinaryPath returned error: %v", err)
	}
	if path == "" {
		t.Error("GetBinaryPath returned empty string")
	}

	base := filepath.Base(path)
	if base != "opencode" && base != "opencode.exe" {
		t.Errorf("GetBinaryPath should end with opencode, got: %s", path)
	}
}

func TestBinaryManager_GetInstalledVersion_NotInstalled(t *testing.T) {
	// Cannot use t.Parallel() with t.Setenv()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	bm, err := NewBinaryManager()
	if err != nil {
		t.Skipf("Skipping on unsupported platform: %v", err)
	}

	_, err = bm.GetInstalledVersion()
	if err == nil {
		t.Error("Expected error for non-installed binary")
	}
}

func TestIsBinaryInstalled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{"non-existent path", "/nonexistent/path/to/binary", false},
		{"empty path", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := IsBinaryInstalled(tt.path)
			if result != tt.expected {
				t.Errorf("IsBinaryInstalled(%q) = %v, want %v", tt.path, result, tt.expected)
			}
		})
	}
}

func TestErrorTypes(t *testing.T) {
	t.Parallel()

	errors := []error{
		ErrBinaryNotInstalled,
		ErrUnsupportedPlatform,
	}

	for _, err := range errors {
		if err == nil {
			t.Error("Error type should not be nil")
		}
	}
}
