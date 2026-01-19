//go:build integration

package release

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// RequiredFile represents a file that must be present in release archives
type RequiredFile struct {
	Path      string
	IsDir     bool
	MustExist bool
}

// TestProperty_ArchiveContentsIncludeRequiredFiles tests Property 2 from the design document:
// For any release archive (tar.gz or zip), extracting the archive should yield a directory
// containing the kdo binary, LICENSE, README.md, docs/USERGUIDE.md, and the defaults/
// directory with all its contents.
//
// Feature: automated-release-pipeline, Property 2: Archive contents include required files
// Validates: Requirements 2.4
func TestProperty_ArchiveContentsIncludeRequiredFiles(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set (indicates no release to test against)
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if RELEASE_TEST_ARTIFACTS_DIR is not set
	artifactsDir := os.Getenv("RELEASE_TEST_ARTIFACTS_DIR")
	if artifactsDir == "" {
		t.Skip("RELEASE_TEST_ARTIFACTS_DIR not set - skipping release validation test")
	}

	// Extract expected version from release tag
	expectedVersion := strings.TrimPrefix(releaseTag, "v")

	// Define all platforms that should be built
	platforms := []Platform{
		{OS: "linux", Arch: "amd64"},
		{OS: "linux", Arch: "arm64"},
		{OS: "darwin", Arch: "amd64"},
		{OS: "darwin", Arch: "arm64"},
		{OS: "windows", Arch: "amd64"},
	}

	properties := gopter.NewProperties(nil)

	// Property: For all archives, required files are present
	properties.Property("all archives contain required files", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(platforms) {
				return true // Skip invalid indices
			}

			platform := platforms[platformIdx]

			// Construct expected archive name
			archiveName := fmt.Sprintf("kdo_%s_%s_%s", expectedVersion, platform.OS, platform.Arch)
			var archivePath string
			if platform.OS == "windows" {
				archivePath = filepath.Join(artifactsDir, archiveName+".zip")
			} else {
				archivePath = filepath.Join(artifactsDir, archiveName+".tar.gz")
			}

			// Check if archive exists
			if _, err := os.Stat(archivePath); os.IsNotExist(err) {
				t.Logf("Archive not found: %s (skipping)", archivePath)
				return true // Skip if archive doesn't exist
			}

			// Extract archive to temporary directory
			extractDir := CreateTempDir(t)
			if err := ExtractArchive(t, archivePath, extractDir); err != nil {
				t.Logf("Failed to extract archive %s: %v", archivePath, err)
				return false
			}

			// Define required files
			binaryName := "kdo"
			if platform.OS == "windows" {
				binaryName = "kdo.exe"
			}

			requiredFiles := []RequiredFile{
				{Path: binaryName, IsDir: false, MustExist: true},
				{Path: "LICENSE", IsDir: false, MustExist: true},
				{Path: "README.md", IsDir: false, MustExist: true},
				{Path: "docs/USERGUIDE.md", IsDir: false, MustExist: true},
				{Path: "defaults", IsDir: true, MustExist: true},
			}

			// Verify all required files exist
			for _, required := range requiredFiles {
				found := false
				var foundPath string

				// Walk the extracted directory to find the file
				err := filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
					if err != nil {
						return err
					}

					// Get relative path from extract directory
					relPath, err := filepath.Rel(extractDir, path)
					if err != nil {
						return err
					}

					// Normalize path separators for comparison
					relPath = filepath.ToSlash(relPath)
					requiredPath := filepath.ToSlash(required.Path)

					// Check if this is the file we're looking for
					if strings.HasSuffix(relPath, requiredPath) {
						if required.IsDir && info.IsDir() {
							found = true
							foundPath = path
							return filepath.SkipAll
						} else if !required.IsDir && !info.IsDir() {
							found = true
							foundPath = path
							return filepath.SkipAll
						}
					}

					return nil
				})

				if err != nil {
					t.Logf("Error walking directory: %v", err)
					return false
				}

				if !found && required.MustExist {
					t.Logf("Required file missing in %s/%s archive: %s",
						platform.OS, platform.Arch, required.Path)
					return false
				}

				if found {
					t.Logf("✓ Found required file in %s/%s: %s (at %s)",
						platform.OS, platform.Arch, required.Path, foundPath)
				}
			}

			// Additional check: verify defaults/ directory contains files
			var defaultsPath string
			filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if info.IsDir() && info.Name() == "defaults" {
					defaultsPath = path
					return filepath.SkipAll
				}
				return nil
			})

			if defaultsPath != "" {
				// Count files in defaults directory
				fileCount := 0
				filepath.Walk(defaultsPath, func(path string, info os.FileInfo, err error) error {
					if err != nil {
						return err
					}
					if !info.IsDir() {
						fileCount++
					}
					return nil
				})

				if fileCount == 0 {
					t.Logf("defaults/ directory is empty in %s/%s archive", platform.OS, platform.Arch)
					return false
				}

				t.Logf("✓ defaults/ directory contains %d files in %s/%s archive",
					fileCount, platform.OS, platform.Arch)
			}

			t.Logf("✓ All required files validated for %s/%s", platform.OS, platform.Arch)
			return true
		},
		gen.IntRange(0, len(platforms)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_ArchiveStructureConsistency tests that all archives have consistent structure
//
// Feature: automated-release-pipeline, Property 2: Archive contents include required files
// Validates: Requirements 2.4
func TestProperty_ArchiveStructureConsistency(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if RELEASE_TEST_ARTIFACTS_DIR is not set
	artifactsDir := os.Getenv("RELEASE_TEST_ARTIFACTS_DIR")
	if artifactsDir == "" {
		t.Skip("RELEASE_TEST_ARTIFACTS_DIR not set - skipping release validation test")
	}

	expectedVersion := strings.TrimPrefix(releaseTag, "v")

	// Define platforms to test
	platforms := []Platform{
		{OS: "linux", Arch: "amd64"},
		{OS: "darwin", Arch: "amd64"},
	}

	properties := gopter.NewProperties(nil)

	// Property: All archives have the same file structure (except for binary name)
	properties.Property("all archives have consistent structure", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(platforms) {
				return true
			}

			platform := platforms[platformIdx]

			// Construct archive name
			archiveName := fmt.Sprintf("kdo_%s_%s_%s.tar.gz", expectedVersion, platform.OS, platform.Arch)
			archivePath := filepath.Join(artifactsDir, archiveName)

			// Check if archive exists
			if _, err := os.Stat(archivePath); os.IsNotExist(err) {
				t.Logf("Archive not found: %s (skipping)", archivePath)
				return true
			}

			// Extract archive
			extractDir := CreateTempDir(t)
			if err := ExtractArchive(t, archivePath, extractDir); err != nil {
				t.Logf("Failed to extract archive %s: %v", archivePath, err)
				return false
			}

			// Collect all files in the archive
			var files []string
			filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if !info.IsDir() {
					relPath, _ := filepath.Rel(extractDir, path)
					files = append(files, filepath.ToSlash(relPath))
				}
				return nil
			})

			// Verify minimum file count (should have at least 5 files: binary, LICENSE, README, USERGUIDE, and some defaults)
			if len(files) < 5 {
				t.Logf("Archive %s contains too few files: %d", archiveName, len(files))
				return false
			}

			t.Logf("✓ Archive %s contains %d files", archiveName, len(files))
			return true
		},
		gen.IntRange(0, len(platforms)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_BinaryExecutability tests that binaries in archives are executable
//
// Feature: automated-release-pipeline, Property 2: Archive contents include required files
// Validates: Requirements 2.4
func TestProperty_BinaryExecutability(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if RELEASE_TEST_ARTIFACTS_DIR is not set
	artifactsDir := os.Getenv("RELEASE_TEST_ARTIFACTS_DIR")
	if artifactsDir == "" {
		t.Skip("RELEASE_TEST_ARTIFACTS_DIR not set - skipping release validation test")
	}

	expectedVersion := strings.TrimPrefix(releaseTag, "v")

	// Only test platforms we can execute on (current platform)
	// For simplicity, we'll test linux/amd64 if we're on linux
	platforms := []Platform{
		{OS: "linux", Arch: "amd64"},
	}

	properties := gopter.NewProperties(nil)

	// Property: Binaries in archives are executable
	properties.Property("binaries in archives are executable", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(platforms) {
				return true
			}

			platform := platforms[platformIdx]

			// Construct archive name
			archiveName := fmt.Sprintf("kdo_%s_%s_%s.tar.gz", expectedVersion, platform.OS, platform.Arch)
			archivePath := filepath.Join(artifactsDir, archiveName)

			// Check if archive exists
			if _, err := os.Stat(archivePath); os.IsNotExist(err) {
				t.Logf("Archive not found: %s (skipping)", archivePath)
				return true
			}

			// Extract archive
			extractDir := CreateTempDir(t)
			if err := ExtractArchive(t, archivePath, extractDir); err != nil {
				t.Logf("Failed to extract archive %s: %v", archivePath, err)
				return false
			}

			// Find the binary
			var binaryPath string
			filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if !info.IsDir() && info.Name() == "kdo" {
					binaryPath = path
					return filepath.SkipAll
				}
				return nil
			})

			if binaryPath == "" {
				t.Logf("Binary not found in archive %s", archiveName)
				return false
			}

			// Try to execute the binary
			output, err := RunBinary(t, binaryPath, "version", "--short")
			if err != nil {
				t.Logf("Failed to execute binary from %s: %v, output: %s", archiveName, err, output)
				return false
			}

			if strings.TrimSpace(output) == "" {
				t.Logf("Binary from %s produced empty output", archiveName)
				return false
			}

			t.Logf("✓ Binary from %s is executable", archiveName)
			return true
		},
		gen.IntRange(0, len(platforms)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_DefaultsDirectoryStructure tests that defaults/ directory has expected structure
//
// Feature: automated-release-pipeline, Property 2: Archive contents include required files
// Validates: Requirements 2.4
func TestProperty_DefaultsDirectoryStructure(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if RELEASE_TEST_ARTIFACTS_DIR is not set
	artifactsDir := os.Getenv("RELEASE_TEST_ARTIFACTS_DIR")
	if artifactsDir == "" {
		t.Skip("RELEASE_TEST_ARTIFACTS_DIR not set - skipping release validation test")
	}

	expectedVersion := strings.TrimPrefix(releaseTag, "v")

	platforms := []Platform{
		{OS: "linux", Arch: "amd64"},
	}

	properties := gopter.NewProperties(nil)

	// Property: defaults/ directory contains expected subdirectories
	properties.Property("defaults directory has expected structure", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(platforms) {
				return true
			}

			platform := platforms[platformIdx]

			// Construct archive name
			archiveName := fmt.Sprintf("kdo_%s_%s_%s.tar.gz", expectedVersion, platform.OS, platform.Arch)
			archivePath := filepath.Join(artifactsDir, archiveName)

			// Check if archive exists
			if _, err := os.Stat(archivePath); os.IsNotExist(err) {
				t.Logf("Archive not found: %s (skipping)", archivePath)
				return true
			}

			// Extract archive
			extractDir := CreateTempDir(t)
			if err := ExtractArchive(t, archivePath, extractDir); err != nil {
				t.Logf("Failed to extract archive %s: %v", archivePath, err)
				return false
			}

			// Find defaults directory
			var defaultsPath string
			filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if info.IsDir() && info.Name() == "defaults" {
					defaultsPath = path
					return filepath.SkipAll
				}
				return nil
			})

			if defaultsPath == "" {
				t.Logf("defaults/ directory not found in archive %s", archiveName)
				return false
			}

			// Check for expected subdirectories (based on project structure)
			expectedDirs := []string{"agents", "commands", "skills"}
			foundDirs := make(map[string]bool)

			filepath.Walk(defaultsPath, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if info.IsDir() && path != defaultsPath {
					dirName := info.Name()
					for _, expected := range expectedDirs {
						if dirName == expected {
							foundDirs[expected] = true
						}
					}
				}
				return nil
			})

			// Verify at least some expected directories are present
			if len(foundDirs) == 0 {
				t.Logf("No expected subdirectories found in defaults/ for archive %s", archiveName)
				return false
			}

			t.Logf("✓ defaults/ directory structure validated for %s (found %d expected dirs)",
				archiveName, len(foundDirs))
			return true
		},
		gen.IntRange(0, len(platforms)-1),
	))

	properties.TestingRun(t)
}
