//go:build mage

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ============================================================================
// Unit Tests for findGitHooksDir()
// ============================================================================
//
// These tests verify the Git repository detection functionality.
// Tests use findGitHooksDirFrom() helper for testability with temp directories.
//
// **Validates: Requirements 1.2**

// TestFindGitHooksDirFrom_ValidGitRepository tests that findGitHooksDirFrom
// correctly locates the .git/hooks directory in a valid Git repository.
func TestFindGitHooksDirFrom_ValidGitRepository(t *testing.T) {
	t.Run("finds hooks dir in current directory", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		result, err := findGitHooksDirFrom(baseDir)

		assertNoError(t, err)
		assertPathEquals(t, result, hooksDir)
	})

	t.Run("finds hooks dir in parent directory", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)
		subDir := filepath.Join(baseDir, "src", "pkg")
		createDir(t, subDir)

		result, err := findGitHooksDirFrom(subDir)

		assertNoError(t, err)
		assertPathEquals(t, result, hooksDir)
	})

	t.Run("finds hooks dir in deeply nested subdirectory", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)
		deepDir := filepath.Join(baseDir, "a", "b", "c", "d", "e")
		createDir(t, deepDir)

		result, err := findGitHooksDirFrom(deepDir)

		assertNoError(t, err)
		assertPathEquals(t, result, hooksDir)
	})
}

// TestFindGitHooksDirFrom_NonGitDirectory tests that findGitHooksDirFrom
// returns an appropriate error when not in a Git repository.
func TestFindGitHooksDirFrom_NonGitDirectory(t *testing.T) {
	t.Run("returns error for directory without .git", func(t *testing.T) {
		baseDir := t.TempDir()
		srcDir := filepath.Join(baseDir, "src")
		createDir(t, srcDir)

		result, err := findGitHooksDirFrom(srcDir)

		assertErrorContains(t, err, "not a git repository")
		assertEmptyString(t, result)
	})

	t.Run("returns error for empty directory", func(t *testing.T) {
		baseDir := t.TempDir()

		result, err := findGitHooksDirFrom(baseDir)

		assertErrorContains(t, err, "not a git repository")
		assertEmptyString(t, result)
	})

	t.Run("returns error when .git is a file not directory", func(t *testing.T) {
		baseDir := t.TempDir()
		gitFile := filepath.Join(baseDir, ".git")
		createFile(t, gitFile, "gitdir: /some/path")

		result, err := findGitHooksDirFrom(baseDir)

		assertErrorContains(t, err, "not a git repository")
		assertEmptyString(t, result)
	})
}

// TestFindGitHooksDir_UsesCurrentDirectory tests that findGitHooksDir
// uses the current working directory as the starting point.
// This test runs in the actual kdo repository which has a .git directory.
func TestFindGitHooksDir_UsesCurrentDirectory(t *testing.T) {
	result, err := findGitHooksDir()
	if err != nil {
		t.Skipf("skipping test: not in a git repository: %v", err)
	}

	if !strings.Contains(result, ".git") || !strings.Contains(result, "hooks") {
		t.Errorf("findGitHooksDir() = %q, want path containing .git/hooks", result)
	}

	if !filepath.IsAbs(result) {
		t.Errorf("findGitHooksDir() = %q, want absolute path", result)
	}
}

// ============================================================================
// Test Helpers
// ============================================================================

// createDir creates a directory with all parent directories.
func createDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("failed to create directory %s: %v", path, err)
	}
}

// createFile creates a file with the given content.
func createFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to create file %s: %v", path, err)
	}
}

// assertNoError fails the test if err is not nil.
func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

// assertErrorContains fails the test if err is nil or doesn't contain substr.
func assertErrorContains(t *testing.T, err error, substr string) {
	t.Helper()
	if err == nil {
		t.Errorf("expected error containing %q, got nil", substr)
		return
	}
	if !strings.Contains(err.Error(), substr) {
		t.Errorf("error %q does not contain %q", err.Error(), substr)
	}
}

// assertPathEquals fails the test if the paths are not equal.
func assertPathEquals(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
}

// assertEmptyString fails the test if s is not empty.
func assertEmptyString(t *testing.T, s string) {
	t.Helper()
	if s != "" {
		t.Errorf("expected empty string, got %q", s)
	}
}

// ============================================================================
// Unit Tests for readHookFile()
// ============================================================================
//
// These tests verify the hook file reading functionality.
// Tests use temp directories for isolation.
//
// **Validates: Requirements 1.3**

// TestReadHookFile_ExistingFile tests that readHookFile correctly reads
// the content of an existing hook file.
func TestReadHookFile_ExistingFile(t *testing.T) {
	t.Run("reads existing hook file content", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-commit"
		expectedContent := "#!/bin/sh\necho 'Hello from hook'\n"
		createFile(t, filepath.Join(hooksDir, hookName), expectedContent)

		content, err := readHookFile(hooksDir, hookName)

		assertNoError(t, err)
		assertEqual(t, content, expectedContent)
	})

	t.Run("reads hook file with kdo markers", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-push"
		expectedContent := "#!/bin/sh\n# KDO-HOOKS-START\nmage hooks:prePush\n# KDO-HOOKS-END\n"
		createFile(t, filepath.Join(hooksDir, hookName), expectedContent)

		content, err := readHookFile(hooksDir, hookName)

		assertNoError(t, err)
		assertEqual(t, content, expectedContent)
	})

	t.Run("reads hook file with mixed content", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-commit"
		expectedContent := "#!/bin/sh\n# Git LFS hook\ngit lfs pre-commit\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n"
		createFile(t, filepath.Join(hooksDir, hookName), expectedContent)

		content, err := readHookFile(hooksDir, hookName)

		assertNoError(t, err)
		assertEqual(t, content, expectedContent)
	})

	t.Run("reads empty hook file", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-commit"
		createFile(t, filepath.Join(hooksDir, hookName), "")

		content, err := readHookFile(hooksDir, hookName)

		assertNoError(t, err)
		assertEmptyString(t, content)
	})
}

// TestReadHookFile_NonExistentFile tests that readHookFile returns an empty
// string (not an error) when the hook file doesn't exist.
func TestReadHookFile_NonExistentFile(t *testing.T) {
	t.Run("returns empty string for non-existent file", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-commit"

		content, err := readHookFile(hooksDir, hookName)

		assertNoError(t, err)
		assertEmptyString(t, content)
	})

	t.Run("returns empty string for non-existent directory", func(t *testing.T) {
		hooksDir := filepath.Join(t.TempDir(), "nonexistent", "hooks")
		hookName := "pre-push"

		content, err := readHookFile(hooksDir, hookName)

		assertNoError(t, err)
		assertEmptyString(t, content)
	})

	t.Run("returns empty string for different hook types", func(t *testing.T) {
		hooksDir := t.TempDir()

		for _, hookName := range []string{"pre-commit", "pre-push", "post-commit"} {
			content, err := readHookFile(hooksDir, hookName)

			assertNoError(t, err)
			assertEmptyString(t, content)
		}
	})
}

// ============================================================================
// Unit Tests for writeHookFile()
// ============================================================================
//
// These tests verify the hook file writing functionality.
// Tests use temp directories for isolation.
//
// **Validates: Requirements 1.5**

// TestWriteHookFile_CreatesFileWithCorrectPermissions tests that writeHookFile
// creates hook files with executable permissions (0755).
func TestWriteHookFile_CreatesFileWithCorrectPermissions(t *testing.T) {
	t.Run("creates file with 0755 permissions", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-commit"
		content := "#!/bin/sh\necho 'test'\n"

		err := writeHookFile(hooksDir, hookName, content)

		assertNoError(t, err)
		assertFilePermissions(t, filepath.Join(hooksDir, hookName), 0o755)
	})

	t.Run("creates pre-push hook with correct permissions", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-push"
		content := "#!/bin/sh\nmage hooks:prePush\n"

		err := writeHookFile(hooksDir, hookName, content)

		assertNoError(t, err)
		assertFilePermissions(t, filepath.Join(hooksDir, hookName), 0o755)
	})
}

// TestWriteHookFile_CreatesFileWithCorrectContent tests that writeHookFile
// writes the expected content to the hook file.
func TestWriteHookFile_CreatesFileWithCorrectContent(t *testing.T) {
	t.Run("writes content correctly", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-commit"
		expectedContent := "#!/bin/sh\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n"

		err := writeHookFile(hooksDir, hookName, expectedContent)

		assertNoError(t, err)
		assertFileContent(t, filepath.Join(hooksDir, hookName), expectedContent)
	})

	t.Run("writes empty content", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-commit"

		err := writeHookFile(hooksDir, hookName, "")

		assertNoError(t, err)
		assertFileContent(t, filepath.Join(hooksDir, hookName), "")
	})

	t.Run("writes multiline content with special characters", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-push"
		expectedContent := "#!/bin/sh\n# Special chars: $VAR \"quotes\" 'single'\nif [ -z \"$1\" ]; then\n    exit 1\nfi\n"

		err := writeHookFile(hooksDir, hookName, expectedContent)

		assertNoError(t, err)
		assertFileContent(t, filepath.Join(hooksDir, hookName), expectedContent)
	})
}

// TestWriteHookFile_OverwritesExistingFile tests that writeHookFile
// correctly overwrites an existing hook file.
func TestWriteHookFile_OverwritesExistingFile(t *testing.T) {
	t.Run("overwrites existing file", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-commit"
		originalContent := "#!/bin/sh\necho 'original'\n"
		newContent := "#!/bin/sh\necho 'new'\n"

		// Create original file
		createFile(t, filepath.Join(hooksDir, hookName), originalContent)

		// Overwrite with new content
		err := writeHookFile(hooksDir, hookName, newContent)

		assertNoError(t, err)
		assertFileContent(t, filepath.Join(hooksDir, hookName), newContent)
		assertFilePermissions(t, filepath.Join(hooksDir, hookName), 0o755)
	})

	t.Run("overwrites file and updates permissions", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookName := "pre-commit"
		hookPath := filepath.Join(hooksDir, hookName)

		// Create file with non-executable permissions
		createFile(t, hookPath, "original")
		if err := os.Chmod(hookPath, 0o644); err != nil {
			t.Fatalf("failed to set permissions: %v", err)
		}

		// Write should update permissions to 0755
		err := writeHookFile(hooksDir, hookName, "new content")

		assertNoError(t, err)
		assertFilePermissions(t, hookPath, 0o755)
	})
}

// TestWriteHookFile_CreatesHooksDirectory tests that writeHookFile
// creates the hooks directory if it doesn't exist.
func TestWriteHookFile_CreatesHooksDirectory(t *testing.T) {
	t.Run("creates hooks directory if not exists", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		hookName := "pre-commit"
		content := "#!/bin/sh\necho 'test'\n"

		err := writeHookFile(hooksDir, hookName, content)

		assertNoError(t, err)
		assertDirectoryExists(t, hooksDir)
		assertFileContent(t, filepath.Join(hooksDir, hookName), content)
	})

	t.Run("creates nested hooks directory", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, "deep", "nested", ".git", "hooks")
		hookName := "pre-push"
		content := "#!/bin/sh\nmage hooks:prePush\n"

		err := writeHookFile(hooksDir, hookName, content)

		assertNoError(t, err)
		assertDirectoryExists(t, hooksDir)
		assertFileContent(t, filepath.Join(hooksDir, hookName), content)
	})
}

// ============================================================================
// Additional Test Helpers for File Operations
// ============================================================================

// assertEqual fails the test if got != want.
func assertEqual(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// assertFilePermissions fails the test if the file doesn't have the expected permissions.
func assertFilePermissions(t *testing.T, path string, expectedPerm os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat file %s: %v", path, err)
	}
	// Mask to get only permission bits
	actualPerm := info.Mode().Perm()
	if actualPerm != expectedPerm {
		t.Errorf("file %s has permissions %o, want %o", path, actualPerm, expectedPerm)
	}
}

// assertFileContent fails the test if the file content doesn't match expected.
func assertFileContent(t *testing.T, path, expectedContent string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file %s: %v", path, err)
	}
	if string(content) != expectedContent {
		t.Errorf("file %s content = %q, want %q", path, string(content), expectedContent)
	}
}

// assertDirectoryExists fails the test if the directory doesn't exist.
func assertDirectoryExists(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("directory %s does not exist: %v", path, err)
	}
	if !info.IsDir() {
		t.Errorf("%s is not a directory", path)
	}
}

// ============================================================================
// Unit Tests for hasKdoSection()
// ============================================================================
//
// These tests verify the marker detection functionality.
//
// **Validates: Requirements 6.2**

// TestHasKdoSection_WithMarkers tests that hasKdoSection correctly detects
// content that contains both start and end markers.
func TestHasKdoSection_WithMarkers(t *testing.T) {
	t.Run("returns true when both markers present", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n"

		result := hasKdoSection(content)

		assertTrue(t, result, "expected hasKdoSection to return true")
	})

	t.Run("returns true with markers and other content", func(t *testing.T) {
		content := "#!/bin/sh\n# Git LFS hook\ngit lfs pre-commit\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n# More content\n"

		result := hasKdoSection(content)

		assertTrue(t, result, "expected hasKdoSection to return true")
	})

	t.Run("returns true with markers at start of content", func(t *testing.T) {
		content := "# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n"

		result := hasKdoSection(content)

		assertTrue(t, result, "expected hasKdoSection to return true")
	})

	t.Run("returns true with markers and empty section", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\n# KDO-HOOKS-END\n"

		result := hasKdoSection(content)

		assertTrue(t, result, "expected hasKdoSection to return true")
	})

	t.Run("returns true with markers on same line", func(t *testing.T) {
		content := "# KDO-HOOKS-START# KDO-HOOKS-END"

		result := hasKdoSection(content)

		assertTrue(t, result, "expected hasKdoSection to return true")
	})
}

// TestHasKdoSection_WithoutMarkers tests that hasKdoSection correctly returns
// false when markers are missing or incomplete.
func TestHasKdoSection_WithoutMarkers(t *testing.T) {
	t.Run("returns false for empty content", func(t *testing.T) {
		content := ""

		result := hasKdoSection(content)

		assertFalse(t, result, "expected hasKdoSection to return false")
	})

	t.Run("returns false when no markers present", func(t *testing.T) {
		content := "#!/bin/sh\necho 'Hello'\n"

		result := hasKdoSection(content)

		assertFalse(t, result, "expected hasKdoSection to return false")
	})

	t.Run("returns false when only start marker present", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\nmage hooks:preCommit\n"

		result := hasKdoSection(content)

		assertFalse(t, result, "expected hasKdoSection to return false")
	})

	t.Run("returns false when only end marker present", func(t *testing.T) {
		content := "#!/bin/sh\nmage hooks:preCommit\n# KDO-HOOKS-END\n"

		result := hasKdoSection(content)

		assertFalse(t, result, "expected hasKdoSection to return false")
	})

	t.Run("returns false for Git LFS hook without kdo markers", func(t *testing.T) {
		content := "#!/bin/sh\ncommand -v git-lfs >/dev/null 2>&1 || { echo >&2 \"Git LFS not installed.\"; exit 1; }\ngit lfs pre-push \"$@\"\n"

		result := hasKdoSection(content)

		assertFalse(t, result, "expected hasKdoSection to return false")
	})

	t.Run("returns false for partial marker text", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS\n# HOOKS-END\n"

		result := hasKdoSection(content)

		assertFalse(t, result, "expected hasKdoSection to return false")
	})

	t.Run("returns false for case-sensitive mismatch", func(t *testing.T) {
		content := "#!/bin/sh\n# kdo-hooks-start\nmage hooks:preCommit\n# kdo-hooks-end\n"

		result := hasKdoSection(content)

		assertFalse(t, result, "expected hasKdoSection to return false")
	})
}

// ============================================================================
// Additional Test Helpers for Marker Handling
// ============================================================================

// assertTrue fails the test if condition is false.
func assertTrue(t *testing.T, condition bool, msg string) {
	t.Helper()
	if !condition {
		t.Error(msg)
	}
}

// assertFalse fails the test if condition is true.
func assertFalse(t *testing.T, condition bool, msg string) {
	t.Helper()
	if condition {
		t.Error(msg)
	}
}

// ============================================================================
// Unit Tests for extractKdoSection()
// ============================================================================
//
// These tests verify the kdo section extraction functionality.
//
// **Validates: Requirements 2.1**

// TestExtractKdoSection_WithValidMarkers tests that extractKdoSection correctly
// extracts the kdo-managed section when both markers are present.
func TestExtractKdoSection_WithValidMarkers(t *testing.T) {
	t.Run("extracts section with both markers", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n"
		expected := "# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END"

		result := extractKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("extracts section at start of content", func(t *testing.T) {
		content := "# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\nmore content"
		expected := "# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END"

		result := extractKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("extracts section with content before and after", func(t *testing.T) {
		content := "#!/bin/sh\ngit lfs pre-commit\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n# trailing"
		expected := "# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END"

		result := extractKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("extracts empty section between markers", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\n# KDO-HOOKS-END\n"
		expected := "# KDO-HOOKS-START\n# KDO-HOOKS-END"

		result := extractKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("extracts section with markers on same line", func(t *testing.T) {
		content := "# KDO-HOOKS-START# KDO-HOOKS-END"
		expected := "# KDO-HOOKS-START# KDO-HOOKS-END"

		result := extractKdoSection(content)

		assertEqual(t, result, expected)
	})
}

// TestExtractKdoSection_WithInvalidMarkers tests that extractKdoSection returns
// an empty string when markers are missing or invalid.
func TestExtractKdoSection_WithInvalidMarkers(t *testing.T) {
	t.Run("returns empty for content without markers", func(t *testing.T) {
		content := "#!/bin/sh\necho 'Hello'\n"

		result := extractKdoSection(content)

		assertEmptyString(t, result)
	})

	t.Run("returns empty for empty content", func(t *testing.T) {
		content := ""

		result := extractKdoSection(content)

		assertEmptyString(t, result)
	})

	t.Run("returns empty when only start marker present", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\nmage hooks:preCommit\n"

		result := extractKdoSection(content)

		assertEmptyString(t, result)
	})

	t.Run("returns empty when only end marker present", func(t *testing.T) {
		content := "#!/bin/sh\nmage hooks:preCommit\n# KDO-HOOKS-END\n"

		result := extractKdoSection(content)

		assertEmptyString(t, result)
	})

	t.Run("returns empty when end marker before start marker", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-END\nmage hooks:preCommit\n# KDO-HOOKS-START\n"

		result := extractKdoSection(content)

		assertEmptyString(t, result)
	})
}

// ============================================================================
// Unit Tests for removeKdoSection()
// ============================================================================
//
// These tests verify the kdo section removal functionality.
//
// **Validates: Requirements 2.1, 2.2**

// TestRemoveKdoSection_WithValidMarkers tests that removeKdoSection correctly
// removes the kdo-managed section while preserving other content.
func TestRemoveKdoSection_WithValidMarkers(t *testing.T) {
	t.Run("removes section preserving content before", func(t *testing.T) {
		content := "#!/bin/sh\ngit lfs pre-commit\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n"
		expected := "#!/bin/sh\ngit lfs pre-commit\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("removes section preserving content after", func(t *testing.T) {
		content := "# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n#!/bin/sh\necho 'after'\n"
		expected := "#!/bin/sh\necho 'after'\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("removes section preserving content before and after", func(t *testing.T) {
		content := "#!/bin/sh\ngit lfs pre-commit\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\necho 'after'\n"
		expected := "#!/bin/sh\ngit lfs pre-commit\necho 'after'\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("removes entire content when only kdo section exists", func(t *testing.T) {
		content := "# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n"
		expected := ""

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("removes section without trailing newline", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END"
		expected := "#!/bin/sh\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("removes empty section between markers", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\n# KDO-HOOKS-END\necho 'after'\n"
		expected := "#!/bin/sh\necho 'after'\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("preserves Git LFS hook content", func(t *testing.T) {
		content := "#!/bin/sh\ncommand -v git-lfs >/dev/null 2>&1 || { echo >&2 \"Git LFS not installed.\"; exit 1; }\ngit lfs pre-push \"$@\"\n# KDO-HOOKS-START\nmage hooks:prePush\n# KDO-HOOKS-END\n"
		expected := "#!/bin/sh\ncommand -v git-lfs >/dev/null 2>&1 || { echo >&2 \"Git LFS not installed.\"; exit 1; }\ngit lfs pre-push \"$@\"\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})
}

// TestRemoveKdoSection_WithInvalidMarkers tests that removeKdoSection returns
// the original content unchanged when markers are missing or invalid.
func TestRemoveKdoSection_WithInvalidMarkers(t *testing.T) {
	t.Run("returns original content when no markers present", func(t *testing.T) {
		content := "#!/bin/sh\necho 'Hello'\n"

		result := removeKdoSection(content)

		assertEqual(t, result, content)
	})

	t.Run("returns original content for empty string", func(t *testing.T) {
		content := ""

		result := removeKdoSection(content)

		assertEqual(t, result, content)
	})

	t.Run("returns original content when only start marker present", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\nmage hooks:preCommit\n"

		result := removeKdoSection(content)

		assertEqual(t, result, content)
	})

	t.Run("returns original content when only end marker present", func(t *testing.T) {
		content := "#!/bin/sh\nmage hooks:preCommit\n# KDO-HOOKS-END\n"

		result := removeKdoSection(content)

		assertEqual(t, result, content)
	})

	t.Run("returns original content when end marker before start marker", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-END\nmage hooks:preCommit\n# KDO-HOOKS-START\n"

		result := removeKdoSection(content)

		assertEqual(t, result, content)
	})

	t.Run("returns original content for Git LFS hook without kdo markers", func(t *testing.T) {
		content := "#!/bin/sh\ncommand -v git-lfs >/dev/null 2>&1 || { echo >&2 \"Git LFS not installed.\"; exit 1; }\ngit lfs pre-push \"$@\"\n"

		result := removeKdoSection(content)

		assertEqual(t, result, content)
	})
}

// TestRemoveKdoSection_NewlineHandling tests that removeKdoSection properly
// handles newlines to avoid formatting issues.
func TestRemoveKdoSection_NewlineHandling(t *testing.T) {
	t.Run("avoids triple newlines after removal", func(t *testing.T) {
		content := "#!/bin/sh\n\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n\necho 'after'\n"

		result := removeKdoSection(content)

		// Should not have triple newlines
		if strings.Contains(result, "\n\n\n") {
			t.Errorf("result contains triple newlines: %q", result)
		}
	})

	t.Run("preserves single newlines in remaining content", func(t *testing.T) {
		content := "#!/bin/sh\nline1\nline2\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\nline3\nline4\n"
		expected := "#!/bin/sh\nline1\nline2\nline3\nline4\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})
}

// ============================================================================
// Additional Edge Case Tests for Marker Handling
// ============================================================================
//
// These tests cover additional edge cases for marker handling functions
// to ensure robustness across various input scenarios.
//
// **Validates: Requirements 2.1, 2.2, 6.2**

// TestHasKdoSection_EdgeCases tests edge cases for hasKdoSection.
func TestHasKdoSection_EdgeCases(t *testing.T) {
	t.Run("returns true with unicode content between markers", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\n# 日本語コメント\nmage hooks:preCommit\n# KDO-HOOKS-END\n"

		result := hasKdoSection(content)

		assertTrue(t, result, "expected hasKdoSection to return true with unicode content")
	})

	t.Run("returns true with special shell characters between markers", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\nif [ \"$VAR\" = \"value\" ]; then\n    exit $?\nfi\n# KDO-HOOKS-END\n"

		result := hasKdoSection(content)

		assertTrue(t, result, "expected hasKdoSection to return true with special shell characters")
	})

	t.Run("returns true when markers are substrings of longer text", func(t *testing.T) {
		// Note: The implementation uses strings.Contains, so markers embedded
		// in longer strings will still be detected. This is acceptable behavior
		// since the markers are designed to be on their own lines in practice.
		content := "#!/bin/sh\n# KDO-HOOKS-STARTING\n# KDO-HOOKS-ENDING\n"

		result := hasKdoSection(content)

		// This returns true because "# KDO-HOOKS-START" is a substring of "# KDO-HOOKS-STARTING"
		// and "# KDO-HOOKS-END" is a substring of "# KDO-HOOKS-ENDING"
		assertTrue(t, result, "expected hasKdoSection to return true when markers are substrings")
	})

	t.Run("returns true with markers embedded in longer lines", func(t *testing.T) {
		content := "#!/bin/sh\necho '# KDO-HOOKS-START'\necho '# KDO-HOOKS-END'\n"

		result := hasKdoSection(content)

		assertTrue(t, result, "expected hasKdoSection to return true with embedded markers")
	})
}

// TestExtractKdoSection_EdgeCases tests edge cases for extractKdoSection.
func TestExtractKdoSection_EdgeCases(t *testing.T) {
	t.Run("extracts first section when multiple sections exist", func(t *testing.T) {
		content := "# KDO-HOOKS-START\nfirst\n# KDO-HOOKS-END\n# KDO-HOOKS-START\nsecond\n# KDO-HOOKS-END\n"
		// Should extract from first START to first END
		expected := "# KDO-HOOKS-START\nfirst\n# KDO-HOOKS-END"

		result := extractKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("extracts section with unicode content", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\n# 日本語\nmage hooks:preCommit\n# KDO-HOOKS-END\n"
		expected := "# KDO-HOOKS-START\n# 日本語\nmage hooks:preCommit\n# KDO-HOOKS-END"

		result := extractKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("extracts section with tabs and spaces", func(t *testing.T) {
		content := "#!/bin/sh\n# KDO-HOOKS-START\n\t  mage hooks:preCommit\n# KDO-HOOKS-END\n"
		expected := "# KDO-HOOKS-START\n\t  mage hooks:preCommit\n# KDO-HOOKS-END"

		result := extractKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("extracts section with Windows line endings", func(t *testing.T) {
		content := "#!/bin/sh\r\n# KDO-HOOKS-START\r\nmage hooks:preCommit\r\n# KDO-HOOKS-END\r\n"
		expected := "# KDO-HOOKS-START\r\nmage hooks:preCommit\r\n# KDO-HOOKS-END"

		result := extractKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("extracts section with very long content", func(t *testing.T) {
		longContent := strings.Repeat("echo 'line'\n", 1000)
		content := "#!/bin/sh\n# KDO-HOOKS-START\n" + longContent + "# KDO-HOOKS-END\n"
		expected := "# KDO-HOOKS-START\n" + longContent + "# KDO-HOOKS-END"

		result := extractKdoSection(content)

		assertEqual(t, result, expected)
	})
}

// TestRemoveKdoSection_EdgeCases tests edge cases for removeKdoSection.
func TestRemoveKdoSection_EdgeCases(t *testing.T) {
	t.Run("removes first section when multiple sections exist", func(t *testing.T) {
		content := "before\n# KDO-HOOKS-START\nfirst\n# KDO-HOOKS-END\nmiddle\n# KDO-HOOKS-START\nsecond\n# KDO-HOOKS-END\nafter\n"
		// Should remove from first START to first END
		expected := "before\nmiddle\n# KDO-HOOKS-START\nsecond\n# KDO-HOOKS-END\nafter\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("preserves unicode content outside markers", func(t *testing.T) {
		content := "#!/bin/sh\n# 日本語コメント\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n# 中文注释\n"
		expected := "#!/bin/sh\n# 日本語コメント\n# 中文注释\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("preserves content with special shell characters", func(t *testing.T) {
		content := "#!/bin/sh\nif [ \"$VAR\" = \"value\" ]; then\n    exit $?\nfi\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n"
		expected := "#!/bin/sh\nif [ \"$VAR\" = \"value\" ]; then\n    exit $?\nfi\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("handles content with only whitespace before markers", func(t *testing.T) {
		content := "   \n\t\n# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n"
		expected := "   \n\t\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("handles content with only whitespace after markers", func(t *testing.T) {
		content := "# KDO-HOOKS-START\nmage hooks:preCommit\n# KDO-HOOKS-END\n   \n\t\n"
		expected := "   \n\t\n"

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})

	t.Run("preserves complex Git LFS hook with multiple commands", func(t *testing.T) {
		gitLFSContent := `#!/bin/sh
command -v git-lfs >/dev/null 2>&1 || { echo >&2 "\nThis repository is configured for Git LFS but 'git-lfs' was not found on your path. If you no longer wish to use Git LFS, remove this hook by deleting .git/hooks/pre-push.\n"; exit 2; }
git lfs pre-push "$@"
`
		content := gitLFSContent + "# KDO-HOOKS-START\nmage hooks:prePush\n# KDO-HOOKS-END\n"
		expected := gitLFSContent

		result := removeKdoSection(content)

		assertEqual(t, result, expected)
	})
}

// ============================================================================
// Unit Tests for generatePreCommitScript()
// ============================================================================
//
// These tests verify the pre-commit hook script generation functionality.
// The generated script must contain specific elements for proper operation.
//
// **Validates: Requirements 6.1, 6.2, 6.4**

// TestGeneratePreCommitScript_ContainsRequiredElements tests that the generated
// pre-commit script contains all required elements for proper operation.
func TestGeneratePreCommitScript_ContainsRequiredElements(t *testing.T) {
	script := generatePreCommitScript()

	t.Run("starts with shebang", func(t *testing.T) {
		if !strings.HasPrefix(script, "#!/bin/sh") {
			t.Errorf("script does not start with shebang, got: %q", script[:min(20, len(script))])
		}
	})

	t.Run("contains KDO-HOOKS-START marker", func(t *testing.T) {
		if !strings.Contains(script, kdoHooksStartMarker) {
			t.Errorf("script does not contain %s marker", kdoHooksStartMarker)
		}
	})

	t.Run("contains KDO-HOOKS-END marker", func(t *testing.T) {
		if !strings.Contains(script, kdoHooksEndMarker) {
			t.Errorf("script does not contain %s marker", kdoHooksEndMarker)
		}
	})

	t.Run("contains mage availability check", func(t *testing.T) {
		if !strings.Contains(script, "command -v mage") {
			t.Errorf("script does not contain mage availability check")
		}
	})

	t.Run("contains correct mage target invocation", func(t *testing.T) {
		if !strings.Contains(script, "mage hooks:preCommit") {
			t.Errorf("script does not contain 'mage hooks:preCommit' invocation")
		}
	})

	t.Run("contains exit code propagation", func(t *testing.T) {
		if !strings.Contains(script, "exit_code=$?") {
			t.Errorf("script does not capture exit code")
		}
		if !strings.Contains(script, "exit $exit_code") {
			t.Errorf("script does not propagate exit code")
		}
	})
}

// TestGeneratePreCommitScript_MarkerOrdering tests that the markers are in
// the correct order in the generated pre-commit script.
func TestGeneratePreCommitScript_MarkerOrdering(t *testing.T) {
	script := generatePreCommitScript()

	startIdx := strings.Index(script, kdoHooksStartMarker)
	endIdx := strings.Index(script, kdoHooksEndMarker)

	t.Run("start marker appears before end marker", func(t *testing.T) {
		if startIdx == -1 {
			t.Fatalf("start marker not found in script")
		}
		if endIdx == -1 {
			t.Fatalf("end marker not found in script")
		}
		if startIdx >= endIdx {
			t.Errorf("start marker (at %d) should appear before end marker (at %d)", startIdx, endIdx)
		}
	})

	t.Run("mage invocation is between markers", func(t *testing.T) {
		mageIdx := strings.Index(script, "mage hooks:preCommit")
		if mageIdx == -1 {
			t.Fatalf("mage invocation not found in script")
		}
		if mageIdx < startIdx || mageIdx > endIdx {
			t.Errorf("mage invocation (at %d) should be between markers (start: %d, end: %d)", mageIdx, startIdx, endIdx)
		}
	})
}

// TestGeneratePreCommitScript_ErrorHandling tests that the generated pre-commit
// script includes proper error handling for mage availability.
func TestGeneratePreCommitScript_ErrorHandling(t *testing.T) {
	script := generatePreCommitScript()

	t.Run("displays helpful error when mage not found", func(t *testing.T) {
		if !strings.Contains(script, "Error: mage not found") {
			t.Errorf("script does not contain helpful error message for missing mage")
		}
	})

	t.Run("includes mage installation instructions", func(t *testing.T) {
		if !strings.Contains(script, "go install github.com/actualyze-ai/mage@latest") {
			t.Errorf("script does not contain mage installation instructions")
		}
	})

	t.Run("exits with error code when mage not found", func(t *testing.T) {
		// Check that there's an exit 1 after the mage not found check
		if !strings.Contains(script, "exit 1") {
			t.Errorf("script does not exit with error code when mage not found")
		}
	})
}

// TestGeneratePreCommitScript_Documentation tests that the generated pre-commit
// script includes documentation comments.
func TestGeneratePreCommitScript_Documentation(t *testing.T) {
	script := generatePreCommitScript()

	t.Run("contains managed by kdo comment", func(t *testing.T) {
		if !strings.Contains(script, "Managed by kdo") {
			t.Errorf("script does not contain 'Managed by kdo' comment")
		}
	})

	t.Run("contains uninstall instructions", func(t *testing.T) {
		if !strings.Contains(script, "mage hooks:uninstall") {
			t.Errorf("script does not contain uninstall instructions")
		}
	})
}

// ============================================================================
// Unit Tests for generatePrePushScript()
// ============================================================================
//
// These tests verify the pre-push hook script generation functionality.
// The generated script must contain specific elements for proper operation.
//
// **Validates: Requirements 6.1, 6.2, 6.4**

// TestGeneratePrePushScript_ContainsRequiredElements tests that the generated
// pre-push script contains all required elements for proper operation.
func TestGeneratePrePushScript_ContainsRequiredElements(t *testing.T) {
	script := generatePrePushScript()

	t.Run("starts with shebang", func(t *testing.T) {
		if !strings.HasPrefix(script, "#!/bin/sh") {
			t.Errorf("script does not start with shebang, got: %q", script[:min(20, len(script))])
		}
	})

	t.Run("contains KDO-HOOKS-START marker", func(t *testing.T) {
		if !strings.Contains(script, kdoHooksStartMarker) {
			t.Errorf("script does not contain %s marker", kdoHooksStartMarker)
		}
	})

	t.Run("contains KDO-HOOKS-END marker", func(t *testing.T) {
		if !strings.Contains(script, kdoHooksEndMarker) {
			t.Errorf("script does not contain %s marker", kdoHooksEndMarker)
		}
	})

	t.Run("contains mage availability check", func(t *testing.T) {
		if !strings.Contains(script, "command -v mage") {
			t.Errorf("script does not contain mage availability check")
		}
	})

	t.Run("contains correct mage target invocation", func(t *testing.T) {
		if !strings.Contains(script, "mage hooks:prePush") {
			t.Errorf("script does not contain 'mage hooks:prePush' invocation")
		}
	})

	t.Run("contains exit code propagation", func(t *testing.T) {
		if !strings.Contains(script, "exit_code=$?") {
			t.Errorf("script does not capture exit code")
		}
		if !strings.Contains(script, "exit $exit_code") {
			t.Errorf("script does not propagate exit code")
		}
	})
}

// TestGeneratePrePushScript_MarkerOrdering tests that the markers are in
// the correct order in the generated pre-push script.
func TestGeneratePrePushScript_MarkerOrdering(t *testing.T) {
	script := generatePrePushScript()

	startIdx := strings.Index(script, kdoHooksStartMarker)
	endIdx := strings.Index(script, kdoHooksEndMarker)

	t.Run("start marker appears before end marker", func(t *testing.T) {
		if startIdx == -1 {
			t.Fatalf("start marker not found in script")
		}
		if endIdx == -1 {
			t.Fatalf("end marker not found in script")
		}
		if startIdx >= endIdx {
			t.Errorf("start marker (at %d) should appear before end marker (at %d)", startIdx, endIdx)
		}
	})

	t.Run("mage invocation is between markers", func(t *testing.T) {
		mageIdx := strings.Index(script, "mage hooks:prePush")
		if mageIdx == -1 {
			t.Fatalf("mage invocation not found in script")
		}
		if mageIdx < startIdx || mageIdx > endIdx {
			t.Errorf("mage invocation (at %d) should be between markers (start: %d, end: %d)", mageIdx, startIdx, endIdx)
		}
	})
}

// TestGeneratePrePushScript_ErrorHandling tests that the generated pre-push
// script includes proper error handling for mage availability.
func TestGeneratePrePushScript_ErrorHandling(t *testing.T) {
	script := generatePrePushScript()

	t.Run("displays helpful error when mage not found", func(t *testing.T) {
		if !strings.Contains(script, "Error: mage not found") {
			t.Errorf("script does not contain helpful error message for missing mage")
		}
	})

	t.Run("includes mage installation instructions", func(t *testing.T) {
		if !strings.Contains(script, "go install github.com/actualyze-ai/mage@latest") {
			t.Errorf("script does not contain mage installation instructions")
		}
	})

	t.Run("exits with error code when mage not found", func(t *testing.T) {
		// Check that there's an exit 1 after the mage not found check
		if !strings.Contains(script, "exit 1") {
			t.Errorf("script does not exit with error code when mage not found")
		}
	})
}

// TestGeneratePrePushScript_Documentation tests that the generated pre-push
// script includes documentation comments.
func TestGeneratePrePushScript_Documentation(t *testing.T) {
	script := generatePrePushScript()

	t.Run("contains managed by kdo comment", func(t *testing.T) {
		if !strings.Contains(script, "Managed by kdo") {
			t.Errorf("script does not contain 'Managed by kdo' comment")
		}
	})

	t.Run("contains uninstall instructions", func(t *testing.T) {
		if !strings.Contains(script, "mage hooks:uninstall") {
			t.Errorf("script does not contain uninstall instructions")
		}
	})
}

// ============================================================================
// Comparison Tests for Pre-Commit and Pre-Push Scripts
// ============================================================================
//
// These tests verify that both scripts have consistent structure while
// differing only in the specific mage target they invoke.

// TestGeneratedScripts_ConsistentStructure tests that both generated scripts
// have the same structure, differing only in the mage target invocation.
func TestGeneratedScripts_ConsistentStructure(t *testing.T) {
	preCommitScript := generatePreCommitScript()
	prePushScript := generatePrePushScript()

	t.Run("both scripts start with same shebang", func(t *testing.T) {
		preCommitShebang := strings.Split(preCommitScript, "\n")[0]
		prePushShebang := strings.Split(prePushScript, "\n")[0]
		if preCommitShebang != prePushShebang {
			t.Errorf("shebangs differ: pre-commit=%q, pre-push=%q", preCommitShebang, prePushShebang)
		}
	})

	t.Run("both scripts have same marker structure", func(t *testing.T) {
		// Both should have exactly one start and one end marker
		preCommitStartCount := strings.Count(preCommitScript, kdoHooksStartMarker)
		preCommitEndCount := strings.Count(preCommitScript, kdoHooksEndMarker)
		prePushStartCount := strings.Count(prePushScript, kdoHooksStartMarker)
		prePushEndCount := strings.Count(prePushScript, kdoHooksEndMarker)

		if preCommitStartCount != 1 || preCommitEndCount != 1 {
			t.Errorf("pre-commit script has unexpected marker count: start=%d, end=%d", preCommitStartCount, preCommitEndCount)
		}
		if prePushStartCount != 1 || prePushEndCount != 1 {
			t.Errorf("pre-push script has unexpected marker count: start=%d, end=%d", prePushStartCount, prePushEndCount)
		}
	})

	t.Run("both scripts have same error handling structure", func(t *testing.T) {
		// Both should have the same mage availability check
		preCommitHasMageCheck := strings.Contains(preCommitScript, "command -v mage")
		prePushHasMageCheck := strings.Contains(prePushScript, "command -v mage")

		if !preCommitHasMageCheck || !prePushHasMageCheck {
			t.Errorf("mage availability check missing: pre-commit=%v, pre-push=%v", preCommitHasMageCheck, prePushHasMageCheck)
		}
	})

	t.Run("scripts differ only in mage target", func(t *testing.T) {
		// Replace the specific mage target with a placeholder and compare
		normalizedPreCommit := strings.Replace(preCommitScript, "mage hooks:preCommit", "mage hooks:TARGET", 1)
		normalizedPrePush := strings.Replace(prePushScript, "mage hooks:prePush", "mage hooks:TARGET", 1)

		if normalizedPreCommit != normalizedPrePush {
			t.Errorf("scripts differ in more than just the mage target")
		}
	})
}

// TestGeneratedScripts_ValidShellSyntax tests that the generated scripts
// use valid shell syntax patterns.
func TestGeneratedScripts_ValidShellSyntax(t *testing.T) {
	scripts := map[string]string{
		"pre-commit": generatePreCommitScript(),
		"pre-push":   generatePrePushScript(),
	}

	for name, script := range scripts {
		t.Run(name+"_uses_portable_shell_constructs", func(t *testing.T) {
			// Should use #!/bin/sh for portability, not #!/bin/bash
			if strings.Contains(script, "#!/bin/bash") {
				t.Errorf("%s script uses bash shebang instead of portable sh", name)
			}

			// Should use [ ] for tests, not [[ ]] (bash-specific)
			if strings.Contains(script, "[[") {
				t.Errorf("%s script uses bash-specific [[ ]] syntax", name)
			}

			// Should use $? for exit code, which is POSIX compliant
			if !strings.Contains(script, "$?") {
				t.Errorf("%s script does not use $? for exit code capture", name)
			}
		})

		t.Run(name+"_has_proper_exit_handling", func(t *testing.T) {
			// Should have conditional exit based on exit code
			if !strings.Contains(script, "if [ $exit_code -ne 0 ]") {
				t.Errorf("%s script does not have proper exit code check", name)
			}
		})
	}
}

// TestGeneratedScripts_CanBeExtractedAndRemoved tests that the generated
// scripts work correctly with the extract and remove functions.
func TestGeneratedScripts_CanBeExtractedAndRemoved(t *testing.T) {
	scripts := map[string]string{
		"pre-commit": generatePreCommitScript(),
		"pre-push":   generatePrePushScript(),
	}

	for name, script := range scripts {
		t.Run(name+"_can_be_detected", func(t *testing.T) {
			if !hasKdoSection(script) {
				t.Errorf("hasKdoSection returned false for generated %s script", name)
			}
		})

		t.Run(name+"_can_be_extracted", func(t *testing.T) {
			extracted := extractKdoSection(script)
			if extracted == "" {
				t.Errorf("extractKdoSection returned empty for generated %s script", name)
			}
			// Extracted section should contain the markers
			if !strings.Contains(extracted, kdoHooksStartMarker) {
				t.Errorf("extracted section missing start marker for %s script", name)
			}
			if !strings.Contains(extracted, kdoHooksEndMarker) {
				t.Errorf("extracted section missing end marker for %s script", name)
			}
		})

		t.Run(name+"_can_be_removed", func(t *testing.T) {
			// Add some content before and after the script
			combined := "#!/bin/sh\n# Existing content\n" + script + "# More content\n"
			removed := removeKdoSection(combined)

			// Should still have the existing content
			if !strings.Contains(removed, "# Existing content") {
				t.Errorf("removeKdoSection removed existing content for %s script", name)
			}
			if !strings.Contains(removed, "# More content") {
				t.Errorf("removeKdoSection removed trailing content for %s script", name)
			}

			// Should not have the kdo markers anymore
			if strings.Contains(removed, kdoHooksStartMarker) {
				t.Errorf("removeKdoSection left start marker for %s script", name)
			}
			if strings.Contains(removed, kdoHooksEndMarker) {
				t.Errorf("removeKdoSection left end marker for %s script", name)
			}
		})
	}
}

// ============================================================================
// Unit Tests for Hooks.Install()
// ============================================================================
//
// These tests verify the hook installation functionality.
// Tests use temp directories for isolation.
//
// **Validates: Requirements 1.1, 1.3, 1.4, 1.5**

// TestHooksInstall_CleanRepository tests that Hooks.Install() correctly
// installs hooks in a clean repository (no existing hooks).
func TestHooksInstall_CleanRepository(t *testing.T) {
	t.Run("installs both hooks in clean repository", func(t *testing.T) {
		// Create a temp directory with .git/hooks structure
		baseDir := t.TempDir()
		gitDir := filepath.Join(baseDir, ".git")
		hooksDir := filepath.Join(gitDir, "hooks")
		createDir(t, gitDir)

		// Create a test install function that uses our temp directory
		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		// Verify both hooks were created
		assertFileExists(t, filepath.Join(hooksDir, "pre-commit"))
		assertFileExists(t, filepath.Join(hooksDir, "pre-push"))

		// Verify hooks have executable permissions
		assertFilePermissions(t, filepath.Join(hooksDir, "pre-commit"), 0o755)
		assertFilePermissions(t, filepath.Join(hooksDir, "pre-push"), 0o755)

		// Verify hooks contain kdo markers
		preCommitContent := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		prePushContent := readFileContent(t, filepath.Join(hooksDir, "pre-push"))

		assertTrue(t, hasKdoSection(preCommitContent), "pre-commit should have kdo section")
		assertTrue(t, hasKdoSection(prePushContent), "pre-push should have kdo section")
	})

	t.Run("creates hooks directory if not exists", func(t *testing.T) {
		baseDir := t.TempDir()
		gitDir := filepath.Join(baseDir, ".git")
		hooksDir := filepath.Join(gitDir, "hooks")
		createDir(t, gitDir) // Create .git but not hooks

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)
		assertDirectoryExists(t, hooksDir)
		assertFileExists(t, filepath.Join(hooksDir, "pre-commit"))
		assertFileExists(t, filepath.Join(hooksDir, "pre-push"))
	})
}

// TestHooksInstall_ExistingHooks tests that Hooks.Install() correctly
// preserves existing hook content when installing.
func TestHooksInstall_ExistingHooks(t *testing.T) {
	t.Run("preserves existing Git LFS pre-push hook", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create existing Git LFS hook
		gitLFSContent := `#!/bin/sh
command -v git-lfs >/dev/null 2>&1 || { echo >&2 "Git LFS not installed."; exit 1; }
git lfs pre-push "$@"
`
		createFile(t, filepath.Join(hooksDir, "pre-push"), gitLFSContent)

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		// Verify Git LFS content is preserved
		content := readFileContent(t, filepath.Join(hooksDir, "pre-push"))
		assertTrue(t, strings.Contains(content, "git lfs pre-push"), "Git LFS content should be preserved")
		assertTrue(t, hasKdoSection(content), "kdo section should be added")
	})

	t.Run("preserves existing custom pre-commit hook", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create existing custom hook
		customContent := `#!/bin/sh
# Custom pre-commit checks
echo "Running custom checks..."
./scripts/custom-check.sh
`
		createFile(t, filepath.Join(hooksDir, "pre-commit"), customContent)

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		// Verify custom content is preserved
		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		assertTrue(t, strings.Contains(content, "Custom pre-commit checks"), "custom content should be preserved")
		assertTrue(t, strings.Contains(content, "./scripts/custom-check.sh"), "custom script call should be preserved")
		assertTrue(t, hasKdoSection(content), "kdo section should be added")
	})

	t.Run("skips installation when kdo section already exists", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with existing kdo section
		existingContent := generatePreCommitScript()
		createFile(t, filepath.Join(hooksDir, "pre-commit"), existingContent)

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		// Verify content is unchanged (no duplicate kdo sections)
		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		startCount := strings.Count(content, kdoHooksStartMarker)
		endCount := strings.Count(content, kdoHooksEndMarker)

		if startCount != 1 || endCount != 1 {
			t.Errorf("expected exactly one kdo section, got %d start markers and %d end markers", startCount, endCount)
		}
	})
}

// TestHooksInstall_HookContent tests that the installed hooks contain
// the correct content and structure.
func TestHooksInstall_HookContent(t *testing.T) {
	t.Run("pre-commit hook contains correct mage target", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		assertTrue(t, strings.Contains(content, "mage hooks:preCommit"), "pre-commit should invoke hooks:preCommit")
	})

	t.Run("pre-push hook contains correct mage target", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		content := readFileContent(t, filepath.Join(hooksDir, "pre-push"))
		assertTrue(t, strings.Contains(content, "mage hooks:prePush"), "pre-push should invoke hooks:prePush")
	})

	t.Run("hooks start with shebang when no existing content", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		preCommitContent := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		prePushContent := readFileContent(t, filepath.Join(hooksDir, "pre-push"))

		assertTrue(t, strings.HasPrefix(preCommitContent, "#!/bin/sh"), "pre-commit should start with shebang")
		assertTrue(t, strings.HasPrefix(prePushContent, "#!/bin/sh"), "pre-push should start with shebang")
	})

	t.Run("hooks preserve existing shebang when appending", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create existing hook with shebang
		existingContent := "#!/bin/bash\necho 'existing'\n"
		createFile(t, filepath.Join(hooksDir, "pre-commit"), existingContent)

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		// Should start with original shebang, not have duplicate
		assertTrue(t, strings.HasPrefix(content, "#!/bin/bash"), "should preserve original shebang")
		// Should not have duplicate shebang
		shebangCount := strings.Count(content, "#!/bin/")
		if shebangCount != 1 {
			t.Errorf("expected exactly one shebang, got %d", shebangCount)
		}
	})
}

// ============================================================================
// Helper Functions for Hooks.Install() Tests
// ============================================================================

// installHooksInDir is a test helper that installs hooks in a specific directory.
// This allows testing without relying on findGitHooksDir().
func installHooksInDir(hooksDir string) error {
	// Define the hooks to install with their generators
	hooks := []struct {
		name     hookType
		generate func() string
	}{
		{hookPreCommit, generatePreCommitScript},
		{hookPrePush, generatePrePushScript},
	}

	for _, hook := range hooks {
		hookName := string(hook.name)

		// Read existing hook content
		existingContent, err := readHookFile(hooksDir, hookName)
		if err != nil {
			return fmt.Errorf("reading existing %s hook: %w", hookName, err)
		}

		// Check if kdo section already exists
		if hasKdoSection(existingContent) {
			continue
		}

		// Generate the new hook script
		newScript := hook.generate()

		// Combine existing content with new script
		var finalContent string
		if existingContent == "" {
			// No existing hook, use the generated script as-is
			finalContent = newScript
		} else {
			// Append kdo section to existing content
			// Ensure there's a newline between existing content and new section
			if !strings.HasSuffix(existingContent, "\n") {
				existingContent += "\n"
			}
			// Extract just the kdo section from the generated script
			kdoSection := extractKdoSection(newScript)
			finalContent = existingContent + "\n" + kdoSection + "\n"
		}

		// Write the hook file with executable permissions
		if err := writeHookFile(hooksDir, hookName, finalContent); err != nil {
			return fmt.Errorf("writing %s hook: %w", hookName, err)
		}
	}

	return nil
}

// assertFileExists fails the test if the file doesn't exist.
func assertFileExists(t *testing.T, path string) {
	t.Helper()
	_, err := os.Stat(path)
	if err != nil {
		t.Errorf("file %s does not exist: %v", path, err)
	}
}

// readFileContent reads and returns the content of a file.
func readFileContent(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file %s: %v", path, err)
	}
	return string(content)
}

// ============================================================================
// Unit Tests for Hooks.Uninstall()
// ============================================================================
//
// These tests verify the hook uninstallation functionality.
// Tests use temp directories for isolation.
//
// **Validates: Requirements 2.1, 2.2, 2.3, 2.4**

// TestHooksUninstall_WithKdoHooks tests that Hooks.Uninstall() correctly
// removes kdo-managed sections from hook files.
func TestHooksUninstall_WithKdoHooks(t *testing.T) {
	t.Run("removes kdo section from pre-commit hook", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with kdo section
		hookContent := generatePreCommitScript()
		createFile(t, filepath.Join(hooksDir, "pre-commit"), hookContent)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// File should be deleted since it only contained kdo section
		assertFileNotExists(t, filepath.Join(hooksDir, "pre-commit"))
	})

	t.Run("removes kdo section from pre-push hook", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with kdo section
		hookContent := generatePrePushScript()
		createFile(t, filepath.Join(hooksDir, "pre-push"), hookContent)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// File should be deleted since it only contained kdo section
		assertFileNotExists(t, filepath.Join(hooksDir, "pre-push"))
	})

	t.Run("removes both hooks when both have kdo sections", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create both hooks with kdo sections
		createFile(t, filepath.Join(hooksDir, "pre-commit"), generatePreCommitScript())
		createFile(t, filepath.Join(hooksDir, "pre-push"), generatePrePushScript())

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// Both files should be deleted
		assertFileNotExists(t, filepath.Join(hooksDir, "pre-commit"))
		assertFileNotExists(t, filepath.Join(hooksDir, "pre-push"))
	})
}

// TestHooksUninstall_PreservesNonKdoContent tests that Hooks.Uninstall()
// preserves non-kdo content when removing kdo sections.
func TestHooksUninstall_PreservesNonKdoContent(t *testing.T) {
	t.Run("preserves Git LFS content in pre-push hook", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with Git LFS content and kdo section
		gitLFSContent := `#!/bin/sh
command -v git-lfs >/dev/null 2>&1 || { echo >&2 "Git LFS not installed."; exit 1; }
git lfs pre-push "$@"
`
		kdoSection := extractKdoSection(generatePrePushScript())
		combinedContent := gitLFSContent + "\n" + kdoSection + "\n"
		createFile(t, filepath.Join(hooksDir, "pre-push"), combinedContent)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// File should still exist with Git LFS content
		assertFileExists(t, filepath.Join(hooksDir, "pre-push"))
		content := readFileContent(t, filepath.Join(hooksDir, "pre-push"))
		assertTrue(t, strings.Contains(content, "git lfs pre-push"), "Git LFS content should be preserved")
		assertFalse(t, hasKdoSection(content), "kdo section should be removed")
	})

	t.Run("preserves custom content in pre-commit hook", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with custom content and kdo section
		customContent := `#!/bin/sh
# Custom pre-commit checks
echo "Running custom checks..."
./scripts/custom-check.sh
`
		kdoSection := extractKdoSection(generatePreCommitScript())
		combinedContent := customContent + "\n" + kdoSection + "\n"
		createFile(t, filepath.Join(hooksDir, "pre-commit"), combinedContent)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// File should still exist with custom content
		assertFileExists(t, filepath.Join(hooksDir, "pre-commit"))
		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		assertTrue(t, strings.Contains(content, "Custom pre-commit checks"), "custom content should be preserved")
		assertTrue(t, strings.Contains(content, "./scripts/custom-check.sh"), "custom script call should be preserved")
		assertFalse(t, hasKdoSection(content), "kdo section should be removed")
	})

	t.Run("preserves content before and after kdo section", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with content before and after kdo section
		beforeContent := "#!/bin/sh\n# Before content\necho 'before'\n"
		afterContent := "# After content\necho 'after'\n"
		kdoSection := extractKdoSection(generatePreCommitScript())
		combinedContent := beforeContent + "\n" + kdoSection + "\n" + afterContent
		createFile(t, filepath.Join(hooksDir, "pre-commit"), combinedContent)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// File should still exist with before and after content
		assertFileExists(t, filepath.Join(hooksDir, "pre-commit"))
		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		assertTrue(t, strings.Contains(content, "Before content"), "before content should be preserved")
		assertTrue(t, strings.Contains(content, "After content"), "after content should be preserved")
		assertFalse(t, hasKdoSection(content), "kdo section should be removed")
	})
}

// TestHooksUninstall_NoKdoHooks tests that Hooks.Uninstall() handles
// the case when no kdo-managed hooks exist.
func TestHooksUninstall_NoKdoHooks(t *testing.T) {
	t.Run("handles empty hooks directory", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)
	})

	t.Run("handles hooks without kdo sections", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hooks without kdo sections
		customContent := "#!/bin/sh\necho 'custom hook'\n"
		createFile(t, filepath.Join(hooksDir, "pre-commit"), customContent)
		createFile(t, filepath.Join(hooksDir, "pre-push"), customContent)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// Files should be unchanged
		preCommitContent := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		prePushContent := readFileContent(t, filepath.Join(hooksDir, "pre-push"))
		assertEqual(t, preCommitContent, customContent)
		assertEqual(t, prePushContent, customContent)
	})

	t.Run("handles non-existent hooks directory", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		// Don't create the hooks directory

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)
	})
}

// TestHooksUninstall_MixedHooks tests that Hooks.Uninstall() correctly
// handles a mix of hooks with and without kdo sections.
func TestHooksUninstall_MixedHooks(t *testing.T) {
	t.Run("removes kdo from one hook, leaves other unchanged", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create pre-commit with kdo section
		createFile(t, filepath.Join(hooksDir, "pre-commit"), generatePreCommitScript())

		// Create pre-push without kdo section
		customContent := "#!/bin/sh\necho 'custom pre-push'\n"
		createFile(t, filepath.Join(hooksDir, "pre-push"), customContent)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// pre-commit should be deleted
		assertFileNotExists(t, filepath.Join(hooksDir, "pre-commit"))

		// pre-push should be unchanged
		prePushContent := readFileContent(t, filepath.Join(hooksDir, "pre-push"))
		assertEqual(t, prePushContent, customContent)
	})
}

// TestHooksUninstall_FilePermissions tests that Hooks.Uninstall() maintains
// proper file permissions after updating hook files.
func TestHooksUninstall_FilePermissions(t *testing.T) {
	t.Run("maintains executable permissions after update", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with custom content and kdo section
		customContent := "#!/bin/sh\necho 'custom'\n"
		kdoSection := extractKdoSection(generatePreCommitScript())
		combinedContent := customContent + "\n" + kdoSection + "\n"
		createFile(t, filepath.Join(hooksDir, "pre-commit"), combinedContent)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// File should have executable permissions
		assertFilePermissions(t, filepath.Join(hooksDir, "pre-commit"), 0o755)
	})
}

// ============================================================================
// Unit Tests for isEmptyOrWhitespace()
// ============================================================================

// TestIsEmptyOrWhitespace tests the isEmptyOrWhitespace helper function.
func TestIsEmptyOrWhitespace(t *testing.T) {
	t.Run("returns true for empty string", func(t *testing.T) {
		assertTrue(t, isEmptyOrWhitespace(""), "empty string should be considered empty")
	})

	t.Run("returns true for whitespace only", func(t *testing.T) {
		assertTrue(t, isEmptyOrWhitespace("   "), "spaces should be considered empty")
		assertTrue(t, isEmptyOrWhitespace("\t\t"), "tabs should be considered empty")
		assertTrue(t, isEmptyOrWhitespace("\n\n"), "newlines should be considered empty")
		assertTrue(t, isEmptyOrWhitespace("  \t\n  "), "mixed whitespace should be considered empty")
	})

	t.Run("returns true for shebang only", func(t *testing.T) {
		assertTrue(t, isEmptyOrWhitespace("#!/bin/sh"), "shebang only should be considered empty")
		assertTrue(t, isEmptyOrWhitespace("#!/bin/sh\n"), "shebang with newline should be considered empty")
		assertTrue(t, isEmptyOrWhitespace("#!/bin/bash\n"), "bash shebang should be considered empty")
		assertTrue(t, isEmptyOrWhitespace("#!/usr/bin/env bash\n"), "env bash shebang should be considered empty")
		assertTrue(t, isEmptyOrWhitespace("#!/bin/sh\n\n"), "shebang with trailing newlines should be considered empty")
		assertTrue(t, isEmptyOrWhitespace("#!/bin/sh\n  \n\t\n"), "shebang with whitespace lines should be considered empty")
	})

	t.Run("returns false for non-whitespace content", func(t *testing.T) {
		assertFalse(t, isEmptyOrWhitespace("hello"), "text should not be considered empty")
		assertFalse(t, isEmptyOrWhitespace("  hello  "), "text with whitespace should not be considered empty")
	})

	t.Run("returns false for shebang with content", func(t *testing.T) {
		assertFalse(t, isEmptyOrWhitespace("#!/bin/sh\necho 'hello'"), "shebang with content should not be considered empty")
		assertFalse(t, isEmptyOrWhitespace("#!/bin/sh\n# comment"), "shebang with comment should not be considered empty")
		assertFalse(t, isEmptyOrWhitespace("#!/bin/sh\ngit lfs pre-push"), "shebang with command should not be considered empty")
	})
}

// ============================================================================
// Unit Tests for deleteHookFile()
// ============================================================================

// TestDeleteHookFile tests the deleteHookFile helper function.
func TestDeleteHookFile(t *testing.T) {
	t.Run("deletes existing file", func(t *testing.T) {
		baseDir := t.TempDir()
		hookPath := filepath.Join(baseDir, "pre-commit")
		createFile(t, hookPath, "#!/bin/sh\necho 'test'\n")

		err := deleteHookFile(hookPath)

		assertNoError(t, err)
		assertFileNotExists(t, hookPath)
	})

	t.Run("succeeds for non-existent file", func(t *testing.T) {
		baseDir := t.TempDir()
		hookPath := filepath.Join(baseDir, "non-existent")

		err := deleteHookFile(hookPath)

		assertNoError(t, err)
	})
}

// ============================================================================
// Helper Functions for Hooks.Uninstall() Tests
// ============================================================================

// uninstallHooksInDir is a test helper that uninstalls hooks from a specific directory.
// This allows testing without relying on findGitHooksDir().
func uninstallHooksInDir(hooksDir string) error {
	// Define the hooks to uninstall
	hookTypes := []hookType{hookPreCommit, hookPrePush}

	for _, hook := range hookTypes {
		hookName := string(hook)
		hookPath := filepath.Join(hooksDir, hookName)

		// Read existing hook content
		existingContent, err := readHookFile(hooksDir, hookName)
		if err != nil {
			return fmt.Errorf("reading existing %s hook: %w", hookName, err)
		}

		// Check if kdo section exists
		if !hasKdoSection(existingContent) {
			// No kdo section in this hook, skip
			continue
		}

		// Remove the kdo section
		updatedContent := removeKdoSection(existingContent)

		// Check if remaining content is empty or whitespace only
		if isEmptyOrWhitespace(updatedContent) {
			// Delete the hook file entirely
			if err := deleteHookFile(hookPath); err != nil {
				return fmt.Errorf("deleting %s hook: %w", hookName, err)
			}
		} else {
			// Write the updated content back
			if err := writeHookFile(hooksDir, hookName, updatedContent); err != nil {
				return fmt.Errorf("writing updated %s hook: %w", hookName, err)
			}
		}
	}

	return nil
}

// assertFileNotExists fails the test if the file exists.
func assertFileNotExists(t *testing.T, path string) {
	t.Helper()
	_, err := os.Stat(path)
	if err == nil {
		t.Errorf("file %s should not exist but it does", path)
	} else if !os.IsNotExist(err) {
		t.Errorf("unexpected error checking file %s: %v", path, err)
	}
}

// ============================================================================
// Unit Tests for Hooks.Status()
// ============================================================================
//
// These tests verify the hook status checking functionality.
// Tests use temp directories for isolation.
//
// **Validates: Requirements 5.1, 5.2, 5.3, 5.4**

// TestGetHookStatus tests the getHookStatus helper function.
func TestGetHookStatus(t *testing.T) {
	t.Run("returns installed=true when kdo section exists", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookContent := generatePreCommitScript()
		createFile(t, filepath.Join(hooksDir, "pre-commit"), hookContent)

		status := getHookStatus(hooksDir, hookPreCommit, []string{"lint:fmt", "lint:check"})

		assertTrue(t, status.Installed, "expected Installed to be true")
		assertEqual(t, string(status.Name), "pre-commit")
		if len(status.Targets) != 2 {
			t.Errorf("expected 2 targets, got %d", len(status.Targets))
		}
	})

	t.Run("returns installed=false when kdo section does not exist", func(t *testing.T) {
		hooksDir := t.TempDir()
		customContent := "#!/bin/sh\necho 'custom hook'\n"
		createFile(t, filepath.Join(hooksDir, "pre-commit"), customContent)

		status := getHookStatus(hooksDir, hookPreCommit, []string{"lint:fmt", "lint:check"})

		assertFalse(t, status.Installed, "expected Installed to be false")
		assertEqual(t, string(status.Name), "pre-commit")
	})

	t.Run("returns installed=false when hook file does not exist", func(t *testing.T) {
		hooksDir := t.TempDir()

		status := getHookStatus(hooksDir, hookPreCommit, []string{"lint:fmt", "lint:check"})

		assertFalse(t, status.Installed, "expected Installed to be false")
		assertEqual(t, string(status.Name), "pre-commit")
	})

	t.Run("returns installed=true for pre-push hook with kdo section", func(t *testing.T) {
		hooksDir := t.TempDir()
		hookContent := generatePrePushScript()
		createFile(t, filepath.Join(hooksDir, "pre-push"), hookContent)

		status := getHookStatus(hooksDir, hookPrePush, []string{"build:binary", "test:unit"})

		assertTrue(t, status.Installed, "expected Installed to be true")
		assertEqual(t, string(status.Name), "pre-push")
		if len(status.Targets) != 2 {
			t.Errorf("expected 2 targets, got %d", len(status.Targets))
		}
	})

	t.Run("returns installed=true when kdo section exists with other content", func(t *testing.T) {
		hooksDir := t.TempDir()
		gitLFSContent := "#!/bin/sh\ngit lfs pre-push \"$@\"\n"
		kdoSection := extractKdoSection(generatePrePushScript())
		combinedContent := gitLFSContent + "\n" + kdoSection + "\n"
		createFile(t, filepath.Join(hooksDir, "pre-push"), combinedContent)

		status := getHookStatus(hooksDir, hookPrePush, []string{"build:binary", "test:unit"})

		assertTrue(t, status.Installed, "expected Installed to be true")
	})

	t.Run("preserves targets in status regardless of installation state", func(t *testing.T) {
		hooksDir := t.TempDir()
		expectedTargets := []string{"lint:fmt", "lint:check"}

		// Test with installed hook
		createFile(t, filepath.Join(hooksDir, "pre-commit"), generatePreCommitScript())
		installedStatus := getHookStatus(hooksDir, hookPreCommit, expectedTargets)

		// Test with non-installed hook
		hooksDir2 := t.TempDir()
		notInstalledStatus := getHookStatus(hooksDir2, hookPreCommit, expectedTargets)

		// Both should have the same targets
		if len(installedStatus.Targets) != len(expectedTargets) {
			t.Errorf("installed status has wrong number of targets: got %d, want %d", len(installedStatus.Targets), len(expectedTargets))
		}
		if len(notInstalledStatus.Targets) != len(expectedTargets) {
			t.Errorf("not installed status has wrong number of targets: got %d, want %d", len(notInstalledStatus.Targets), len(expectedTargets))
		}
	})
}

// TestFormatTargets tests the formatTargets helper function.
func TestFormatTargets(t *testing.T) {
	t.Run("formats single target", func(t *testing.T) {
		targets := []string{"lint:check"}
		formatted := formatTargets(targets)

		if len(formatted) != 1 {
			t.Fatalf("expected 1 formatted target, got %d", len(formatted))
		}
		assertEqual(t, formatted[0], "mage lint:check")
	})

	t.Run("formats multiple targets", func(t *testing.T) {
		targets := []string{"lint:fmt", "lint:check"}
		formatted := formatTargets(targets)

		if len(formatted) != 2 {
			t.Fatalf("expected 2 formatted targets, got %d", len(formatted))
		}
		assertEqual(t, formatted[0], "mage lint:fmt")
		assertEqual(t, formatted[1], "mage lint:check")
	})

	t.Run("formats empty targets list", func(t *testing.T) {
		targets := []string{}
		formatted := formatTargets(targets)

		if len(formatted) != 0 {
			t.Errorf("expected 0 formatted targets, got %d", len(formatted))
		}
	})

	t.Run("formats pre-push targets", func(t *testing.T) {
		targets := []string{"build:binary", "test:unit"}
		formatted := formatTargets(targets)

		if len(formatted) != 2 {
			t.Fatalf("expected 2 formatted targets, got %d", len(formatted))
		}
		assertEqual(t, formatted[0], "mage build:binary")
		assertEqual(t, formatted[1], "mage test:unit")
	})
}

// TestHooksStatus_Integration tests the full status checking flow.
func TestHooksStatus_Integration(t *testing.T) {
	t.Run("reports both hooks installed when both have kdo sections", func(t *testing.T) {
		hooksDir := t.TempDir()
		createFile(t, filepath.Join(hooksDir, "pre-commit"), generatePreCommitScript())
		createFile(t, filepath.Join(hooksDir, "pre-push"), generatePrePushScript())

		statuses := getHookStatuses(hooksDir)

		if len(statuses) != 2 {
			t.Fatalf("expected 2 statuses, got %d", len(statuses))
		}

		for _, status := range statuses {
			assertTrue(t, status.Installed, fmt.Sprintf("expected %s to be installed", status.Name))
		}
	})

	t.Run("reports both hooks not installed when neither has kdo sections", func(t *testing.T) {
		hooksDir := t.TempDir()

		statuses := getHookStatuses(hooksDir)

		if len(statuses) != 2 {
			t.Fatalf("expected 2 statuses, got %d", len(statuses))
		}

		for _, status := range statuses {
			assertFalse(t, status.Installed, fmt.Sprintf("expected %s to not be installed", status.Name))
		}
	})

	t.Run("reports mixed installation status correctly", func(t *testing.T) {
		hooksDir := t.TempDir()
		createFile(t, filepath.Join(hooksDir, "pre-commit"), generatePreCommitScript())
		// Don't create pre-push hook

		statuses := getHookStatuses(hooksDir)

		if len(statuses) != 2 {
			t.Fatalf("expected 2 statuses, got %d", len(statuses))
		}

		var preCommitStatus, prePushStatus hookStatus
		for _, status := range statuses {
			if status.Name == hookPreCommit {
				preCommitStatus = status
			} else if status.Name == hookPrePush {
				prePushStatus = status
			}
		}

		assertTrue(t, preCommitStatus.Installed, "expected pre-commit to be installed")
		assertFalse(t, prePushStatus.Installed, "expected pre-push to not be installed")
	})

	t.Run("reports correct targets for each hook", func(t *testing.T) {
		hooksDir := t.TempDir()
		createFile(t, filepath.Join(hooksDir, "pre-commit"), generatePreCommitScript())
		createFile(t, filepath.Join(hooksDir, "pre-push"), generatePrePushScript())

		statuses := getHookStatuses(hooksDir)

		for _, status := range statuses {
			if status.Name == hookPreCommit {
				if len(status.Targets) != 2 {
					t.Errorf("expected 2 targets for pre-commit, got %d", len(status.Targets))
				}
				if status.Targets[0] != "lint:fmt" || status.Targets[1] != "lint:check" {
					t.Errorf("unexpected targets for pre-commit: %v", status.Targets)
				}
			} else if status.Name == hookPrePush {
				if len(status.Targets) != 2 {
					t.Errorf("expected 2 targets for pre-push, got %d", len(status.Targets))
				}
				if status.Targets[0] != "build:binary" || status.Targets[1] != "test:unit" {
					t.Errorf("unexpected targets for pre-push: %v", status.Targets)
				}
			}
		}
	})
}

// getHookStatuses is a test helper that gets the status of all hooks in a directory.
// This mirrors the logic in Hooks.Status() for testing purposes.
func getHookStatuses(hooksDir string) []hookStatus {
	hookConfigs := []struct {
		hookType hookType
		targets  []string
	}{
		{hookPreCommit, []string{"lint:fmt", "lint:check"}},
		{hookPrePush, []string{"build:binary", "test:unit"}},
	}

	var statuses []hookStatus
	for _, config := range hookConfigs {
		status := getHookStatus(hooksDir, config.hookType, config.targets)
		statuses = append(statuses, status)
	}

	return statuses
}

// ============================================================================
// Additional Unit Tests for Hooks Namespace Targets (Task 7.4)
// ============================================================================
//
// These tests provide additional coverage for the Hooks namespace targets
// to ensure comprehensive validation of install, uninstall, and status
// functionality.
//
// **Validates: Requirements 1.1, 1.3, 2.1, 2.2, 5.1, 5.2**

// ============================================================================
// Additional Install Tests
// ============================================================================

// TestHooksInstall_MultipleExistingHookTypes tests installation when different
// types of existing hooks are present (Git LFS, Husky, custom scripts).
func TestHooksInstall_MultipleExistingHookTypes(t *testing.T) {
	t.Run("preserves Git LFS pre-commit hook", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create existing Git LFS pre-commit hook
		gitLFSContent := `#!/bin/sh
command -v git-lfs >/dev/null 2>&1 || { echo >&2 "Git LFS not installed."; exit 1; }
git lfs pre-commit "$@"
`
		createFile(t, filepath.Join(hooksDir, "pre-commit"), gitLFSContent)

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		// Verify Git LFS content is preserved
		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		assertTrue(t, strings.Contains(content, "git lfs pre-commit"), "Git LFS content should be preserved")
		assertTrue(t, strings.Contains(content, "command -v git-lfs"), "Git LFS check should be preserved")
		assertTrue(t, hasKdoSection(content), "kdo section should be added")
	})

	t.Run("preserves Husky-style hook", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create existing Husky-style hook
		huskyContent := `#!/bin/sh
. "$(dirname "$0")/_/husky.sh"

npm test
`
		createFile(t, filepath.Join(hooksDir, "pre-commit"), huskyContent)

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		// Verify Husky content is preserved
		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		assertTrue(t, strings.Contains(content, "husky.sh"), "Husky content should be preserved")
		assertTrue(t, strings.Contains(content, "npm test"), "npm test command should be preserved")
		assertTrue(t, hasKdoSection(content), "kdo section should be added")
	})

	t.Run("preserves multiple existing commands in hook", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with multiple commands
		multiCommandContent := `#!/bin/sh
# Run multiple checks
echo "Running pre-commit checks..."
./scripts/lint.sh
./scripts/format.sh
./scripts/security-scan.sh
echo "All checks passed!"
`
		createFile(t, filepath.Join(hooksDir, "pre-commit"), multiCommandContent)

		err := installHooksInDir(hooksDir)

		assertNoError(t, err)

		// Verify all commands are preserved
		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		assertTrue(t, strings.Contains(content, "./scripts/lint.sh"), "lint script should be preserved")
		assertTrue(t, strings.Contains(content, "./scripts/format.sh"), "format script should be preserved")
		assertTrue(t, strings.Contains(content, "./scripts/security-scan.sh"), "security scan should be preserved")
		assertTrue(t, hasKdoSection(content), "kdo section should be added")
	})
}

// TestHooksInstall_IdempotentBehavior tests that running install multiple times
// produces consistent results.
func TestHooksInstall_IdempotentBehavior(t *testing.T) {
	t.Run("multiple installs produce same result", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// First install
		err := installHooksInDir(hooksDir)
		assertNoError(t, err)
		firstContent := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))

		// Second install
		err = installHooksInDir(hooksDir)
		assertNoError(t, err)
		secondContent := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))

		// Third install
		err = installHooksInDir(hooksDir)
		assertNoError(t, err)
		thirdContent := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))

		// All should be identical
		assertEqual(t, firstContent, secondContent)
		assertEqual(t, secondContent, thirdContent)

		// Should have exactly one kdo section
		startCount := strings.Count(thirdContent, kdoHooksStartMarker)
		endCount := strings.Count(thirdContent, kdoHooksEndMarker)
		if startCount != 1 || endCount != 1 {
			t.Errorf("expected exactly one kdo section after multiple installs, got %d start and %d end markers", startCount, endCount)
		}
	})

	t.Run("install after uninstall works correctly", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Install
		err := installHooksInDir(hooksDir)
		assertNoError(t, err)
		assertTrue(t, hasKdoSection(readFileContent(t, filepath.Join(hooksDir, "pre-commit"))), "should have kdo section after install")

		// Uninstall
		err = uninstallHooksInDir(hooksDir)
		assertNoError(t, err)
		assertFileNotExists(t, filepath.Join(hooksDir, "pre-commit"))

		// Reinstall
		err = installHooksInDir(hooksDir)
		assertNoError(t, err)
		assertTrue(t, hasKdoSection(readFileContent(t, filepath.Join(hooksDir, "pre-commit"))), "should have kdo section after reinstall")
	})
}

// ============================================================================
// Additional Uninstall Tests
// ============================================================================

// TestHooksUninstall_ComplexMixedContent tests uninstallation with complex
// mixed content scenarios.
func TestHooksUninstall_ComplexMixedContent(t *testing.T) {
	t.Run("preserves content with multiple sections before and after kdo", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with content before and after kdo section
		beforeContent := `#!/bin/sh
# Section 1: Git LFS
command -v git-lfs >/dev/null 2>&1 || exit 1
git lfs pre-push "$@"

# Section 2: Custom checks
./scripts/check-branch.sh
`
		afterContent := `
# Section 3: Notifications
echo "Push completed, sending notification..."
./scripts/notify.sh
`
		kdoSection := extractKdoSection(generatePrePushScript())
		combinedContent := beforeContent + "\n" + kdoSection + "\n" + afterContent
		createFile(t, filepath.Join(hooksDir, "pre-push"), combinedContent)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// Verify all non-kdo content is preserved
		content := readFileContent(t, filepath.Join(hooksDir, "pre-push"))
		assertTrue(t, strings.Contains(content, "git lfs pre-push"), "Git LFS should be preserved")
		assertTrue(t, strings.Contains(content, "./scripts/check-branch.sh"), "custom check should be preserved")
		assertTrue(t, strings.Contains(content, "./scripts/notify.sh"), "notification script should be preserved")
		assertFalse(t, hasKdoSection(content), "kdo section should be removed")
	})

	t.Run("handles hook with only shebang and kdo section", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with shebang and kdo section only
		content := "#!/bin/sh\n" + extractKdoSection(generatePreCommitScript()) + "\n"
		createFile(t, filepath.Join(hooksDir, "pre-commit"), content)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// File should be deleted since only shebang remains
		assertFileNotExists(t, filepath.Join(hooksDir, "pre-commit"))
	})

	t.Run("preserves hook with comments but no executable content", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with comments and kdo section
		commentContent := `#!/bin/sh
# This is a placeholder hook
# TODO: Add custom checks here
# Author: Developer
`
		kdoSection := extractKdoSection(generatePreCommitScript())
		combinedContent := commentContent + "\n" + kdoSection + "\n"
		createFile(t, filepath.Join(hooksDir, "pre-commit"), combinedContent)

		err := uninstallHooksInDir(hooksDir)

		assertNoError(t, err)

		// File should still exist with comments
		assertFileExists(t, filepath.Join(hooksDir, "pre-commit"))
		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		assertTrue(t, strings.Contains(content, "placeholder hook"), "comments should be preserved")
		assertFalse(t, hasKdoSection(content), "kdo section should be removed")
	})
}

// TestHooksUninstall_IdempotentBehavior tests that running uninstall multiple
// times produces consistent results.
func TestHooksUninstall_IdempotentBehavior(t *testing.T) {
	t.Run("multiple uninstalls are safe", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Install hooks
		err := installHooksInDir(hooksDir)
		assertNoError(t, err)

		// First uninstall
		err = uninstallHooksInDir(hooksDir)
		assertNoError(t, err)

		// Second uninstall (should be no-op)
		err = uninstallHooksInDir(hooksDir)
		assertNoError(t, err)

		// Third uninstall (should be no-op)
		err = uninstallHooksInDir(hooksDir)
		assertNoError(t, err)

		// Files should not exist
		assertFileNotExists(t, filepath.Join(hooksDir, "pre-commit"))
		assertFileNotExists(t, filepath.Join(hooksDir, "pre-push"))
	})

	t.Run("uninstall preserves non-kdo content after multiple calls", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create hook with custom content
		customContent := "#!/bin/sh\necho 'custom hook'\n./scripts/custom.sh\n"
		kdoSection := extractKdoSection(generatePreCommitScript())
		combinedContent := customContent + "\n" + kdoSection + "\n"
		createFile(t, filepath.Join(hooksDir, "pre-commit"), combinedContent)

		// Multiple uninstalls
		for i := 0; i < 3; i++ {
			err := uninstallHooksInDir(hooksDir)
			assertNoError(t, err)
		}

		// Custom content should still be preserved
		content := readFileContent(t, filepath.Join(hooksDir, "pre-commit"))
		assertTrue(t, strings.Contains(content, "./scripts/custom.sh"), "custom content should be preserved")
		assertFalse(t, hasKdoSection(content), "kdo section should be removed")
	})
}

// ============================================================================
// Additional Status Tests
// ============================================================================

// TestHooksStatus_EdgeCases tests edge cases for status reporting.
func TestHooksStatus_EdgeCases(t *testing.T) {
	t.Run("status with empty hooks directory", func(t *testing.T) {
		hooksDir := t.TempDir()

		statuses := getHookStatuses(hooksDir)

		if len(statuses) != 2 {
			t.Fatalf("expected 2 statuses, got %d", len(statuses))
		}

		for _, status := range statuses {
			assertFalse(t, status.Installed, fmt.Sprintf("expected %s to not be installed in empty dir", status.Name))
		}
	})

	t.Run("status with partial installation (only pre-commit)", func(t *testing.T) {
		hooksDir := t.TempDir()
		createFile(t, filepath.Join(hooksDir, "pre-commit"), generatePreCommitScript())

		statuses := getHookStatuses(hooksDir)

		var preCommitInstalled, prePushInstalled bool
		for _, status := range statuses {
			if status.Name == hookPreCommit {
				preCommitInstalled = status.Installed
			} else if status.Name == hookPrePush {
				prePushInstalled = status.Installed
			}
		}

		assertTrue(t, preCommitInstalled, "pre-commit should be installed")
		assertFalse(t, prePushInstalled, "pre-push should not be installed")
	})

	t.Run("status with partial installation (only pre-push)", func(t *testing.T) {
		hooksDir := t.TempDir()
		createFile(t, filepath.Join(hooksDir, "pre-push"), generatePrePushScript())

		statuses := getHookStatuses(hooksDir)

		var preCommitInstalled, prePushInstalled bool
		for _, status := range statuses {
			if status.Name == hookPreCommit {
				preCommitInstalled = status.Installed
			} else if status.Name == hookPrePush {
				prePushInstalled = status.Installed
			}
		}

		assertFalse(t, preCommitInstalled, "pre-commit should not be installed")
		assertTrue(t, prePushInstalled, "pre-push should be installed")
	})

	t.Run("status with hooks containing only non-kdo content", func(t *testing.T) {
		hooksDir := t.TempDir()
		customContent := "#!/bin/sh\necho 'custom hook'\n"
		createFile(t, filepath.Join(hooksDir, "pre-commit"), customContent)
		createFile(t, filepath.Join(hooksDir, "pre-push"), customContent)

		statuses := getHookStatuses(hooksDir)

		for _, status := range statuses {
			assertFalse(t, status.Installed, fmt.Sprintf("expected %s to not be installed (no kdo section)", status.Name))
		}
	})

	t.Run("status with mixed kdo and non-kdo content", func(t *testing.T) {
		hooksDir := t.TempDir()

		// pre-commit with kdo section embedded in other content
		preCommitContent := "#!/bin/sh\necho 'before'\n" + extractKdoSection(generatePreCommitScript()) + "\necho 'after'\n"
		createFile(t, filepath.Join(hooksDir, "pre-commit"), preCommitContent)

		// pre-push without kdo section
		prePushContent := "#!/bin/sh\ngit lfs pre-push \"$@\"\n"
		createFile(t, filepath.Join(hooksDir, "pre-push"), prePushContent)

		statuses := getHookStatuses(hooksDir)

		var preCommitInstalled, prePushInstalled bool
		for _, status := range statuses {
			if status.Name == hookPreCommit {
				preCommitInstalled = status.Installed
			} else if status.Name == hookPrePush {
				prePushInstalled = status.Installed
			}
		}

		assertTrue(t, preCommitInstalled, "pre-commit should be installed (has kdo section)")
		assertFalse(t, prePushInstalled, "pre-push should not be installed (no kdo section)")
	})
}

// TestHooksStatus_TargetReporting tests that status correctly reports
// the targets each hook executes.
func TestHooksStatus_TargetReporting(t *testing.T) {
	t.Run("pre-commit reports correct targets", func(t *testing.T) {
		hooksDir := t.TempDir()
		createFile(t, filepath.Join(hooksDir, "pre-commit"), generatePreCommitScript())

		statuses := getHookStatuses(hooksDir)

		for _, status := range statuses {
			if status.Name == hookPreCommit {
				if len(status.Targets) != 2 {
					t.Errorf("expected 2 targets for pre-commit, got %d", len(status.Targets))
				}
				if status.Targets[0] != "lint:fmt" {
					t.Errorf("expected first target to be lint:fmt, got %s", status.Targets[0])
				}
				if status.Targets[1] != "lint:check" {
					t.Errorf("expected second target to be lint:check, got %s", status.Targets[1])
				}
			}
		}
	})

	t.Run("pre-push reports correct targets", func(t *testing.T) {
		hooksDir := t.TempDir()
		createFile(t, filepath.Join(hooksDir, "pre-push"), generatePrePushScript())

		statuses := getHookStatuses(hooksDir)

		for _, status := range statuses {
			if status.Name == hookPrePush {
				if len(status.Targets) != 2 {
					t.Errorf("expected 2 targets for pre-push, got %d", len(status.Targets))
				}
				if status.Targets[0] != "build:binary" {
					t.Errorf("expected first target to be build:binary, got %s", status.Targets[0])
				}
				if status.Targets[1] != "test:unit" {
					t.Errorf("expected second target to be test:unit, got %s", status.Targets[1])
				}
			}
		}
	})
}

// ============================================================================
// Integration Tests for Full Install/Uninstall/Status Cycle
// ============================================================================

// TestHooksFullCycle tests the complete lifecycle of hook management.
func TestHooksFullCycle(t *testing.T) {
	t.Run("full cycle: install -> status -> uninstall -> status", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Step 1: Initial status (nothing installed)
		statuses := getHookStatuses(hooksDir)
		for _, status := range statuses {
			assertFalse(t, status.Installed, fmt.Sprintf("expected %s to not be installed initially", status.Name))
		}

		// Step 2: Install hooks
		err := installHooksInDir(hooksDir)
		assertNoError(t, err)

		// Step 3: Status after install (both installed)
		statuses = getHookStatuses(hooksDir)
		for _, status := range statuses {
			assertTrue(t, status.Installed, fmt.Sprintf("expected %s to be installed after install", status.Name))
		}

		// Step 4: Uninstall hooks
		err = uninstallHooksInDir(hooksDir)
		assertNoError(t, err)

		// Step 5: Status after uninstall (nothing installed)
		statuses = getHookStatuses(hooksDir)
		for _, status := range statuses {
			assertFalse(t, status.Installed, fmt.Sprintf("expected %s to not be installed after uninstall", status.Name))
		}
	})

	t.Run("full cycle with existing content preservation", func(t *testing.T) {
		baseDir := t.TempDir()
		hooksDir := filepath.Join(baseDir, ".git", "hooks")
		createDir(t, hooksDir)

		// Create existing Git LFS hooks
		gitLFSPrePush := `#!/bin/sh
command -v git-lfs >/dev/null 2>&1 || exit 1
git lfs pre-push "$@"
`
		createFile(t, filepath.Join(hooksDir, "pre-push"), gitLFSPrePush)

		// Step 1: Install hooks
		err := installHooksInDir(hooksDir)
		assertNoError(t, err)

		// Verify Git LFS content preserved and kdo section added
		content := readFileContent(t, filepath.Join(hooksDir, "pre-push"))
		assertTrue(t, strings.Contains(content, "git lfs pre-push"), "Git LFS should be preserved after install")
		assertTrue(t, hasKdoSection(content), "kdo section should be present after install")

		// Step 2: Uninstall hooks
		err = uninstallHooksInDir(hooksDir)
		assertNoError(t, err)

		// Verify Git LFS content still preserved and kdo section removed
		content = readFileContent(t, filepath.Join(hooksDir, "pre-push"))
		assertTrue(t, strings.Contains(content, "git lfs pre-push"), "Git LFS should be preserved after uninstall")
		assertFalse(t, hasKdoSection(content), "kdo section should be removed after uninstall")
	})
}
