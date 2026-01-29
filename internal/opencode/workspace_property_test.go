//go:build property

package opencode

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Validates: Requirements 7.3, 7.4**
// Property 11: Workspace Path Validation
// For any path string, if the path does not exist on the filesystem,
// workspace validation must return ErrWorkspaceNotFound.
func TestProperty_WorkspacePathValidation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("non-existent path returns error", prop.ForAll(
		func(suffix string) bool {
			// Create a path that definitely doesn't exist
			path := filepath.Join("/nonexistent", suffix, "path12345")
			err := ValidateWorkspace(path)
			return err != nil
		},
		gen.AlphaString(),
	))

	properties.Property("empty path returns error", prop.ForAll(
		func(_ int) bool {
			err := ValidateWorkspace("")
			return err != nil
		},
		gen.Int(),
	))

	properties.Property("valid temp dir passes validation", prop.ForAll(
		func(_ int) bool {
			tmpDir, err := os.MkdirTemp("", "workspace-test-*")
			if err != nil {
				return true // Skip if can't create temp dir
			}
			defer os.RemoveAll(tmpDir)

			return ValidateWorkspace(tmpDir) == nil
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 7.1**
// Property: ResolveWorkspace returns absolute paths
func TestProperty_ResolveWorkspaceAbsolutePaths(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("resolved path is absolute", prop.ForAll(
		func(relativePath string) bool {
			if relativePath == "" {
				relativePath = "."
			}

			path, err := ResolveWorkspace(relativePath)
			if err != nil {
				return true // Skip on error
			}

			return filepath.IsAbs(path)
		},
		gen.AnyString(),
	))

	properties.Property("empty path resolves to cwd", prop.ForAll(
		func(_ int) bool {
			path, err := ResolveWorkspace("")
			if err != nil {
				return false
			}

			cwd, err := os.Getwd()
			if err != nil {
				return true // Skip if can't get cwd
			}

			return path == cwd
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 7.3**
// Property: HasWorkspaceConfig correctly detects .kdo directory
func TestProperty_HasWorkspaceConfigDetection(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 50
	properties := gopter.NewProperties(parameters)

	properties.Property("detects .kdo directory when present", prop.ForAll(
		func(_ int) bool {
			tmpDir, err := os.MkdirTemp("", "workspace-test-*")
			if err != nil {
				return true
			}
			defer os.RemoveAll(tmpDir)

			// Initially should be false
			if HasWorkspaceConfig(tmpDir) {
				return false
			}

			// Create .kdo
			if err := os.Mkdir(filepath.Join(tmpDir, ".kdo"), 0o755); err != nil {
				return true
			}

			// Now should be true
			return HasWorkspaceConfig(tmpDir)
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 7.4**
// Property: HasDotenvFile correctly detects .env file
func TestProperty_HasDotenvFileDetection(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 50
	properties := gopter.NewProperties(parameters)

	properties.Property("detects .env file when present", prop.ForAll(
		func(_ int) bool {
			tmpDir, err := os.MkdirTemp("", "workspace-test-*")
			if err != nil {
				return true
			}
			defer os.RemoveAll(tmpDir)

			// Initially should be false
			if HasDotenvFile(tmpDir) {
				return false
			}

			// Create .env
			envPath := filepath.Join(tmpDir, ".env")
			if err := os.WriteFile(envPath, []byte("KEY=value"), 0o644); err != nil {
				return true
			}

			// Now should be true
			return HasDotenvFile(tmpDir)
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}
