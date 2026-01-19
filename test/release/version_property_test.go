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

// ReleaseMetadata represents metadata about a release
type ReleaseMetadata struct {
	Version   string
	Tag       string
	Commit    string
	BuildDate string
}

// TestProperty_VersionInformationEmbedded tests Property 1 from the design document:
// For any built binary (regardless of platform or architecture), running `kdo version`
// should display the version, commit hash, and build date, and all three values should
// be non-empty and match the release metadata.
//
// Feature: automated-release-pipeline, Property 1: Version information embedded in binaries
// Validates: Requirements 2.2, 6.2, 6.5, 8.3
func TestProperty_VersionInformationEmbedded(t *testing.T) {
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

	// Extract expected metadata from release tag
	expectedVersion := strings.TrimPrefix(releaseTag, "v")
	expectedCommit := os.Getenv("RELEASE_TEST_COMMIT")
	if expectedCommit == "" {
		t.Skip("RELEASE_TEST_COMMIT not set - skipping release validation test")
	}

	metadata := ReleaseMetadata{
		Version:   expectedVersion,
		Tag:       releaseTag,
		Commit:    expectedCommit[:7], // Use short commit hash (7 chars)
		BuildDate: os.Getenv("RELEASE_TEST_BUILD_DATE"),
	}

	// Define all platforms that should be built
	platforms := []Platform{
		{OS: "linux", Arch: "amd64"},
		{OS: "linux", Arch: "arm64"},
		{OS: "darwin", Arch: "amd64"},
		{OS: "darwin", Arch: "arm64"},
		{OS: "windows", Arch: "amd64"},
	}

	properties := gopter.NewProperties(nil)

	// Property: For all platforms, the binary contains version information
	properties.Property("all platform binaries contain version, commit, and build date", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(platforms) {
				return true // Skip invalid indices
			}

			platform := platforms[platformIdx]

			// Construct expected archive name
			archiveName := fmt.Sprintf("kdo_%s_%s_%s", metadata.Version, platform.OS, platform.Arch)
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

			// Find the binary in the extracted directory
			binaryName := "kdo"
			if platform.OS == "windows" {
				binaryName = "kdo.exe"
			}

			// Binary might be in a subdirectory
			var binaryPath string
			err := filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if !info.IsDir() && info.Name() == binaryName {
					binaryPath = path
					return filepath.SkipAll
				}
				return nil
			})

			if err != nil {
				t.Logf("Error walking directory: %v", err)
				return false
			}

			if binaryPath == "" {
				t.Logf("Binary %s not found in archive %s", binaryName, archivePath)
				return false
			}

			// Run the binary with version command
			output, err := RunBinary(t, binaryPath, "version", "--short")
			if err != nil {
				t.Logf("Failed to run binary %s: %v, output: %s", binaryPath, err, output)
				return false
			}

			// Verify version is present and non-empty
			versionOutput := strings.TrimSpace(output)
			if versionOutput == "" {
				t.Logf("Version output is empty for %s/%s", platform.OS, platform.Arch)
				return false
			}

			// Verify version matches expected version
			if !strings.Contains(versionOutput, metadata.Version) {
				t.Logf("Version mismatch for %s/%s: expected %s in output, got: %s",
					platform.OS, platform.Arch, metadata.Version, versionOutput)
				return false
			}

			// Run with full version output to check commit and build date
			fullOutput, err := RunBinary(t, binaryPath, "version")
			if err != nil {
				t.Logf("Failed to run binary %s with version: %v", binaryPath, err)
				return false
			}

			// Verify commit is present
			if !strings.Contains(fullOutput, "Commit:") {
				t.Logf("Commit information missing for %s/%s", platform.OS, platform.Arch)
				return false
			}

			// Verify commit matches expected commit (if provided)
			if metadata.Commit != "" && metadata.Commit != "unknown" {
				if !strings.Contains(fullOutput, metadata.Commit) {
					t.Logf("Commit mismatch for %s/%s: expected %s in output, got: %s",
						platform.OS, platform.Arch, metadata.Commit, fullOutput)
					return false
				}
			}

			// Verify build date is present
			if !strings.Contains(fullOutput, "Built:") {
				t.Logf("Build date information missing for %s/%s", platform.OS, platform.Arch)
				return false
			}

			// Verify build date is not "unknown" (should be a real date)
			if metadata.BuildDate != "" && strings.Contains(fullOutput, "Built:      unknown") {
				t.Logf("Build date is 'unknown' for %s/%s", platform.OS, platform.Arch)
				return false
			}

			t.Logf("✓ Version information validated for %s/%s", platform.OS, platform.Arch)
			return true
		},
		gen.IntRange(0, len(platforms)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_VersionInformationNonEmpty tests that version information is never empty
// This is a simpler property that doesn't require actual release artifacts
//
// Feature: automated-release-pipeline, Property 1: Version information embedded in binaries
// Validates: Requirements 2.2, 6.2, 6.5, 8.3
func TestProperty_VersionInformationNonEmpty(t *testing.T) {
	properties := gopter.NewProperties(nil)

	// Property: Version command output is never empty
	properties.Property("version command always returns non-empty output", prop.ForAll(
		func(shortFlag bool) bool {
			// Build the binary for current platform
			tempDir := CreateTempDir(t)
			binaryPath := filepath.Join(tempDir, "kdo")

			// This test assumes the binary is already built
			// In a real scenario, we would build it here or use a pre-built binary
			// For now, we'll skip if the binary doesn't exist
			if _, err := os.Stat("../../bin/kdo"); os.IsNotExist(err) {
				t.Skip("Binary not found at ../../bin/kdo - run 'mage build' first")
				return true
			}

			// Copy the binary to temp dir
			input, err := os.ReadFile("../../bin/kdo")
			if err != nil {
				t.Logf("Failed to read binary: %v", err)
				return false
			}

			if err := os.WriteFile(binaryPath, input, 0755); err != nil {
				t.Logf("Failed to write binary: %v", err)
				return false
			}

			// Run version command
			var output string
			if shortFlag {
				output, err = RunBinary(t, binaryPath, "version", "--short")
			} else {
				output, err = RunBinary(t, binaryPath, "version")
			}

			if err != nil {
				t.Logf("Failed to run version command: %v", err)
				return false
			}

			// Verify output is non-empty
			if strings.TrimSpace(output) == "" {
				t.Logf("Version output is empty")
				return false
			}

			// Verify output contains expected fields
			if !shortFlag {
				if !strings.Contains(output, "version") {
					t.Logf("Version output missing 'version' field")
					return false
				}
				if !strings.Contains(output, "Commit:") {
					t.Logf("Version output missing 'Commit:' field")
					return false
				}
				if !strings.Contains(output, "Built:") {
					t.Logf("Version output missing 'Built:' field")
					return false
				}
			}

			return true
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_VersionFormatConsistency tests that version output format is consistent
//
// Feature: automated-release-pipeline, Property 1: Version information embedded in binaries
// Validates: Requirements 6.5
func TestProperty_VersionFormatConsistency(t *testing.T) {
	// Skip if binary doesn't exist
	if _, err := os.Stat("../../bin/kdo"); os.IsNotExist(err) {
		t.Skip("Binary not found at ../../bin/kdo - run 'mage build' first")
	}

	properties := gopter.NewProperties(nil)

	// Property: Running version command multiple times produces consistent output
	properties.Property("version command output is deterministic", prop.ForAll(
		func(iterations int) bool {
			if iterations < 2 || iterations > 10 {
				return true // Skip invalid iteration counts
			}

			tempDir := CreateTempDir(t)
			binaryPath := filepath.Join(tempDir, "kdo")

			// Copy binary
			input, err := os.ReadFile("../../bin/kdo")
			if err != nil {
				return false
			}
			if err := os.WriteFile(binaryPath, input, 0755); err != nil {
				return false
			}

			// Run version command multiple times
			var outputs []string
			for i := 0; i < iterations; i++ {
				output, err := RunBinary(t, binaryPath, "version", "--short")
				if err != nil {
					t.Logf("Failed to run version command: %v", err)
					return false
				}
				outputs = append(outputs, strings.TrimSpace(output))
			}

			// Verify all outputs are identical
			firstOutput := outputs[0]
			for i, output := range outputs {
				if output != firstOutput {
					t.Logf("Output mismatch at iteration %d: expected %q, got %q",
						i, firstOutput, output)
					return false
				}
			}

			return true
		},
		gen.IntRange(2, 10),
	))

	properties.TestingRun(t)
}
