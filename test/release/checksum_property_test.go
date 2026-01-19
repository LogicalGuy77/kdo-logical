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

// TestProperty_ChecksumVerificationRoundTrip tests Property 4 from the design document:
// For any binary archive in a release, downloading the archive, computing its SHA256
// checksum, and comparing it to the corresponding entry in checksums.txt should result
// in a match.
//
// Feature: automated-release-pipeline, Property 4: Checksum verification round-trip
// Validates: Requirements 8.5
func TestProperty_ChecksumVerificationRoundTrip(t *testing.T) {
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

	// Parse checksums.txt file
	checksumsPath := filepath.Join(artifactsDir, "checksums.txt")
	if _, err := os.Stat(checksumsPath); os.IsNotExist(err) {
		t.Fatalf("checksums.txt not found at %s", checksumsPath)
	}

	checksums, err := ParseChecksums(t, checksumsPath)
	if err != nil {
		t.Fatalf("Failed to parse checksums.txt: %v", err)
	}

	if len(checksums) == 0 {
		t.Fatalf("No checksums found in checksums.txt")
	}

	t.Logf("Loaded %d checksums from checksums.txt", len(checksums))

	// Define all platforms that should be built
	platforms := []Platform{
		{OS: "linux", Arch: "amd64"},
		{OS: "linux", Arch: "arm64"},
		{OS: "darwin", Arch: "amd64"},
		{OS: "darwin", Arch: "arm64"},
		{OS: "windows", Arch: "amd64"},
	}

	properties := gopter.NewProperties(nil)

	// Property: For all archives, computed checksum matches checksums.txt
	properties.Property("all archives match their checksums in checksums.txt", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(platforms) {
				return true // Skip invalid indices
			}

			platform := platforms[platformIdx]

			// Construct expected archive name
			archiveName := fmt.Sprintf("kdo_%s_%s_%s", expectedVersion, platform.OS, platform.Arch)
			var archiveFilename string
			if platform.OS == "windows" {
				archiveFilename = archiveName + ".zip"
			} else {
				archiveFilename = archiveName + ".tar.gz"
			}

			archivePath := filepath.Join(artifactsDir, archiveFilename)

			// Check if archive exists
			if _, err := os.Stat(archivePath); os.IsNotExist(err) {
				t.Logf("Archive not found: %s (skipping)", archivePath)
				return true // Skip if archive doesn't exist
			}

			// Get expected checksum from checksums.txt
			expectedChecksum, exists := checksums[archiveFilename]
			if !exists {
				t.Logf("Checksum not found in checksums.txt for: %s", archiveFilename)
				return false
			}

			// Compute actual checksum of the archive
			actualChecksum, err := ComputeSHA256(t, archivePath)
			if err != nil {
				t.Logf("Failed to compute checksum for %s: %v", archivePath, err)
				return false
			}

			// Compare checksums
			if actualChecksum != expectedChecksum {
				t.Logf("Checksum mismatch for %s/%s archive (%s):",
					platform.OS, platform.Arch, archiveFilename)
				t.Logf("  Expected: %s", expectedChecksum)
				t.Logf("  Actual:   %s", actualChecksum)
				return false
			}

			t.Logf("✓ Checksum verified for %s/%s: %s", platform.OS, platform.Arch, archiveFilename)
			return true
		},
		gen.IntRange(0, len(platforms)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_ChecksumFileCompleteness tests that checksums.txt contains entries for all archives
//
// Feature: automated-release-pipeline, Property 4: Checksum verification round-trip
// Validates: Requirements 8.5
func TestProperty_ChecksumFileCompleteness(t *testing.T) {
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

	// Parse checksums.txt
	checksumsPath := filepath.Join(artifactsDir, "checksums.txt")
	if _, err := os.Stat(checksumsPath); os.IsNotExist(err) {
		t.Fatalf("checksums.txt not found at %s", checksumsPath)
	}

	checksums, err := ParseChecksums(t, checksumsPath)
	if err != nil {
		t.Fatalf("Failed to parse checksums.txt: %v", err)
	}

	// Define expected archives
	expectedArchives := []string{
		fmt.Sprintf("kdo_%s_linux_amd64.tar.gz", expectedVersion),
		fmt.Sprintf("kdo_%s_linux_arm64.tar.gz", expectedVersion),
		fmt.Sprintf("kdo_%s_darwin_amd64.tar.gz", expectedVersion),
		fmt.Sprintf("kdo_%s_darwin_arm64.tar.gz", expectedVersion),
		fmt.Sprintf("kdo_%s_windows_amd64.zip", expectedVersion),
	}

	properties := gopter.NewProperties(nil)

	// Property: checksums.txt contains entries for all expected archives
	properties.Property("checksums.txt contains all expected archive entries", prop.ForAll(
		func(archiveIdx int) bool {
			if archiveIdx < 0 || archiveIdx >= len(expectedArchives) {
				return true
			}

			archiveName := expectedArchives[archiveIdx]

			// Check if archive exists in artifacts directory
			archivePath := filepath.Join(artifactsDir, archiveName)
			if _, err := os.Stat(archivePath); os.IsNotExist(err) {
				t.Logf("Archive not found: %s (skipping)", archivePath)
				return true // Skip if archive doesn't exist
			}

			// Check if checksum exists in checksums.txt
			if _, exists := checksums[archiveName]; !exists {
				t.Logf("Missing checksum entry for: %s", archiveName)
				return false
			}

			t.Logf("✓ Checksum entry found for: %s", archiveName)
			return true
		},
		gen.IntRange(0, len(expectedArchives)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_ChecksumFormatValidity tests that all checksums in checksums.txt are valid SHA256 hashes
//
// Feature: automated-release-pipeline, Property 4: Checksum verification round-trip
// Validates: Requirements 8.5
func TestProperty_ChecksumFormatValidity(t *testing.T) {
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

	// Parse checksums.txt
	checksumsPath := filepath.Join(artifactsDir, "checksums.txt")
	if _, err := os.Stat(checksumsPath); os.IsNotExist(err) {
		t.Fatalf("checksums.txt not found at %s", checksumsPath)
	}

	checksums, err := ParseChecksums(t, checksumsPath)
	if err != nil {
		t.Fatalf("Failed to parse checksums.txt: %v", err)
	}

	// Convert checksums map to slice for property testing
	var checksumEntries []struct {
		filename string
		checksum string
	}
	for filename, checksum := range checksums {
		checksumEntries = append(checksumEntries, struct {
			filename string
			checksum string
		}{filename, checksum})
	}

	if len(checksumEntries) == 0 {
		t.Fatalf("No checksums found in checksums.txt")
	}

	properties := gopter.NewProperties(nil)

	// Property: All checksums are valid SHA256 hashes (64 hex characters)
	properties.Property("all checksums are valid SHA256 hashes", prop.ForAll(
		func(entryIdx int) bool {
			if entryIdx < 0 || entryIdx >= len(checksumEntries) {
				return true
			}

			entry := checksumEntries[entryIdx]

			// SHA256 hash should be exactly 64 hexadecimal characters
			if len(entry.checksum) != 64 {
				t.Logf("Invalid checksum length for %s: expected 64, got %d",
					entry.filename, len(entry.checksum))
				return false
			}

			// Verify all characters are hexadecimal
			for _, c := range entry.checksum {
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
					t.Logf("Invalid character in checksum for %s: %c", entry.filename, c)
					return false
				}
			}

			t.Logf("✓ Valid SHA256 checksum for: %s", entry.filename)
			return true
		},
		gen.IntRange(0, len(checksumEntries)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_ChecksumStability tests that computing checksum multiple times produces same result
//
// Feature: automated-release-pipeline, Property 4: Checksum verification round-trip
// Validates: Requirements 8.5
func TestProperty_ChecksumStability(t *testing.T) {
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

	// Test with one archive (linux/amd64)
	archiveFilename := fmt.Sprintf("kdo_%s_linux_amd64.tar.gz", expectedVersion)
	archivePath := filepath.Join(artifactsDir, archiveFilename)

	// Check if archive exists
	if _, err := os.Stat(archivePath); os.IsNotExist(err) {
		t.Skipf("Archive not found: %s", archivePath)
	}

	properties := gopter.NewProperties(nil)

	// Property: Computing checksum multiple times produces identical results
	properties.Property("checksum computation is deterministic", prop.ForAll(
		func(iterations int) bool {
			if iterations < 2 || iterations > 10 {
				return true // Skip invalid iteration counts
			}

			var checksums []string
			for i := 0; i < iterations; i++ {
				checksum, err := ComputeSHA256(t, archivePath)
				if err != nil {
					t.Logf("Failed to compute checksum: %v", err)
					return false
				}
				checksums = append(checksums, checksum)
			}

			// Verify all checksums are identical
			firstChecksum := checksums[0]
			for i, checksum := range checksums {
				if checksum != firstChecksum {
					t.Logf("Checksum mismatch at iteration %d: expected %s, got %s",
						i, firstChecksum, checksum)
					return false
				}
			}

			t.Logf("✓ Checksum stable across %d iterations: %s", iterations, firstChecksum)
			return true
		},
		gen.IntRange(2, 10),
	))

	properties.TestingRun(t)
}

// TestProperty_ChecksumUniqueness tests that different archives have different checksums
//
// Feature: automated-release-pipeline, Property 4: Checksum verification round-trip
// Validates: Requirements 8.5
func TestProperty_ChecksumUniqueness(t *testing.T) {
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

	// Parse checksums.txt
	checksumsPath := filepath.Join(artifactsDir, "checksums.txt")
	if _, err := os.Stat(checksumsPath); os.IsNotExist(err) {
		t.Fatalf("checksums.txt not found at %s", checksumsPath)
	}

	checksums, err := ParseChecksums(t, checksumsPath)
	if err != nil {
		t.Fatalf("Failed to parse checksums.txt: %v", err)
	}

	// Collect all checksums
	var checksumValues []string
	for _, checksum := range checksums {
		checksumValues = append(checksumValues, checksum)
	}

	if len(checksumValues) < 2 {
		t.Skip("Need at least 2 archives to test uniqueness")
	}

	properties := gopter.NewProperties(nil)

	// Property: All checksums are unique (no two archives have the same checksum)
	properties.Property("all archive checksums are unique", prop.ForAll(
		func(idx1, idx2 int) bool {
			if idx1 < 0 || idx1 >= len(checksumValues) || idx2 < 0 || idx2 >= len(checksumValues) {
				return true
			}

			// Skip if comparing same index
			if idx1 == idx2 {
				return true
			}

			checksum1 := checksumValues[idx1]
			checksum2 := checksumValues[idx2]

			if checksum1 == checksum2 {
				t.Logf("Duplicate checksum found: %s", checksum1)
				return false
			}

			return true
		},
		gen.IntRange(0, len(checksumValues)-1),
		gen.IntRange(0, len(checksumValues)-1),
	))

	properties.TestingRun(t)
}
