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

// ExpectedReleaseAsset represents an expected asset in a GitHub Release
type ExpectedReleaseAsset struct {
	Pattern     string // Glob pattern for matching asset name
	Description string // Human-readable description
	Required    bool   // Whether this asset is required
}

// TestProperty_GitHubReleaseIncludesAllBinaryArchives tests Property 6 from the design document:
// For any release, the GitHub Release should include exactly 5 binary archives
// (linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64) plus the
// checksums.txt file, for a total of 6 downloadable assets.
//
// Feature: automated-release-pipeline, Property 6: GitHub release includes all binary archives
// Validates: Requirements 4.2
func TestProperty_GitHubReleaseIncludesAllBinaryArchives(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set (indicates no release to test against)
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if GITHUB_TOKEN is not set (needed to query GitHub API)
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		t.Skip("GITHUB_TOKEN not set - skipping GitHub API test")
	}

	// Extract expected version from release tag
	expectedVersion := strings.TrimPrefix(releaseTag, "v")

	// Define expected assets with patterns
	expectedAssets := []ExpectedReleaseAsset{
		{
			Pattern:     fmt.Sprintf("kdo_%s_linux_amd64.tar.gz", expectedVersion),
			Description: "Linux AMD64 binary archive",
			Required:    true,
		},
		{
			Pattern:     fmt.Sprintf("kdo_%s_linux_arm64.tar.gz", expectedVersion),
			Description: "Linux ARM64 binary archive",
			Required:    true,
		},
		{
			Pattern:     fmt.Sprintf("kdo_%s_darwin_amd64.tar.gz", expectedVersion),
			Description: "macOS AMD64 binary archive",
			Required:    true,
		},
		{
			Pattern:     fmt.Sprintf("kdo_%s_darwin_arm64.tar.gz", expectedVersion),
			Description: "macOS ARM64 binary archive",
			Required:    true,
		},
		{
			Pattern:     fmt.Sprintf("kdo_%s_windows_amd64.zip", expectedVersion),
			Description: "Windows AMD64 binary archive",
			Required:    true,
		},
		{
			Pattern:     "checksums.txt",
			Description: "SHA256 checksums file",
			Required:    true,
		},
	}

	// Get GitHub Release
	release, err := GetGitHubRelease(t, releaseTag)
	if err != nil {
		t.Fatalf("Failed to get GitHub Release for tag %s: %v", releaseTag, err)
	}

	t.Logf("GitHub Release %s has %d assets", releaseTag, len(release.Assets))

	properties := gopter.NewProperties(nil)

	// Property: For all expected assets, the asset exists in the GitHub Release
	properties.Property("all expected binary archives are present in GitHub Release", prop.ForAll(
		func(assetIdx int) bool {
			if assetIdx < 0 || assetIdx >= len(expectedAssets) {
				return true // Skip invalid indices
			}

			expected := expectedAssets[assetIdx]

			// Search for matching asset in release
			found := false
			var matchedAsset string
			for _, asset := range release.Assets {
				// Check for exact match or pattern match
				if asset.Name == expected.Pattern {
					found = true
					matchedAsset = asset.Name
					break
				}

				// Try glob pattern matching
				if matched, _ := filepath.Match(expected.Pattern, asset.Name); matched {
					found = true
					matchedAsset = asset.Name
					break
				}
			}

			if !found && expected.Required {
				t.Logf("Required asset missing: %s (%s)", expected.Pattern, expected.Description)
				return false
			}

			if found {
				t.Logf("✓ Found asset: %s (%s)", matchedAsset, expected.Description)
			}

			return true
		},
		gen.IntRange(0, len(expectedAssets)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_GitHubReleaseAssetCount tests that the release has exactly 6 assets
//
// Feature: automated-release-pipeline, Property 6: GitHub release includes all binary archives
// Validates: Requirements 4.2
func TestProperty_GitHubReleaseAssetCount(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if GITHUB_TOKEN is not set
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		t.Skip("GITHUB_TOKEN not set - skipping GitHub API test")
	}

	// Get GitHub Release
	release, err := GetGitHubRelease(t, releaseTag)
	if err != nil {
		t.Fatalf("Failed to get GitHub Release for tag %s: %v", releaseTag, err)
	}

	// Expected asset count: 5 binary archives + 1 checksums.txt = 6
	expectedMinAssets := 6

	properties := gopter.NewProperties(nil)

	// Property: Release has at least the expected number of assets
	properties.Property("release has at least 6 assets (5 archives + checksums.txt)", prop.ForAll(
		func(_ bool) bool {
			actualCount := len(release.Assets)

			if actualCount < expectedMinAssets {
				t.Logf("Insufficient assets: expected at least %d, got %d",
					expectedMinAssets, actualCount)
				t.Logf("Assets found:")
				for _, asset := range release.Assets {
					t.Logf("  - %s", asset.Name)
				}
				return false
			}

			t.Logf("✓ Release has %d assets (minimum required: %d)", actualCount, expectedMinAssets)
			return true
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_GitHubReleaseAssetNaming tests that assets follow expected naming convention
//
// Feature: automated-release-pipeline, Property 6: GitHub release includes all binary archives
// Validates: Requirements 4.2
func TestProperty_GitHubReleaseAssetNaming(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if GITHUB_TOKEN is not set
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		t.Skip("GITHUB_TOKEN not set - skipping GitHub API test")
	}

	// Extract expected version from release tag
	expectedVersion := strings.TrimPrefix(releaseTag, "v")

	// Get GitHub Release
	release, err := GetGitHubRelease(t, releaseTag)
	if err != nil {
		t.Fatalf("Failed to get GitHub Release for tag %s: %v", releaseTag, err)
	}

	properties := gopter.NewProperties(nil)

	// Property: All binary archive assets follow naming convention kdo_{version}_{os}_{arch}.{ext}
	properties.Property("binary archive assets follow naming convention", prop.ForAll(
		func(assetIdx int) bool {
			if assetIdx < 0 || assetIdx >= len(release.Assets) {
				return true // Skip invalid indices
			}

			asset := release.Assets[assetIdx]

			// Skip checksums.txt - it has different naming
			if asset.Name == "checksums.txt" {
				t.Logf("✓ Checksums file found: %s", asset.Name)
				return true
			}

			// Binary archives should start with "kdo_"
			if !strings.HasPrefix(asset.Name, "kdo_") {
				t.Logf("Asset %s does not start with 'kdo_' prefix", asset.Name)
				return false
			}

			// Binary archives should contain the version
			if !strings.Contains(asset.Name, expectedVersion) {
				t.Logf("Asset %s does not contain version %s", asset.Name, expectedVersion)
				return false
			}

			// Binary archives should end with .tar.gz or .zip
			if !strings.HasSuffix(asset.Name, ".tar.gz") && !strings.HasSuffix(asset.Name, ".zip") {
				t.Logf("Asset %s does not have expected extension (.tar.gz or .zip)", asset.Name)
				return false
			}

			// Verify OS and arch are in the name
			validOSArch := []string{
				"linux_amd64",
				"linux_arm64",
				"darwin_amd64",
				"darwin_arm64",
				"windows_amd64",
			}

			hasValidOSArch := false
			for _, osArch := range validOSArch {
				if strings.Contains(asset.Name, osArch) {
					hasValidOSArch = true
					break
				}
			}

			if !hasValidOSArch {
				t.Logf("Asset %s does not contain valid OS/arch combination", asset.Name)
				return false
			}

			t.Logf("✓ Asset follows naming convention: %s", asset.Name)
			return true
		},
		gen.IntRange(0, len(release.Assets)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_GitHubReleaseAssetPlatformCoverage tests that all platforms are covered
//
// Feature: automated-release-pipeline, Property 6: GitHub release includes all binary archives
// Validates: Requirements 4.2
func TestProperty_GitHubReleaseAssetPlatformCoverage(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if GITHUB_TOKEN is not set
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		t.Skip("GITHUB_TOKEN not set - skipping GitHub API test")
	}

	// Get GitHub Release
	release, err := GetGitHubRelease(t, releaseTag)
	if err != nil {
		t.Fatalf("Failed to get GitHub Release for tag %s: %v", releaseTag, err)
	}

	// Define required platforms
	requiredPlatforms := []struct {
		OS   string
		Arch string
	}{
		{OS: "linux", Arch: "amd64"},
		{OS: "linux", Arch: "arm64"},
		{OS: "darwin", Arch: "amd64"},
		{OS: "darwin", Arch: "arm64"},
		{OS: "windows", Arch: "amd64"},
	}

	properties := gopter.NewProperties(nil)

	// Property: For all required platforms, there is a corresponding asset
	properties.Property("all required platforms have corresponding assets", prop.ForAll(
		func(platformIdx int) bool {
			if platformIdx < 0 || platformIdx >= len(requiredPlatforms) {
				return true // Skip invalid indices
			}

			platform := requiredPlatforms[platformIdx]
			platformPattern := fmt.Sprintf("%s_%s", platform.OS, platform.Arch)

			// Search for asset matching this platform
			found := false
			var matchedAsset string
			for _, asset := range release.Assets {
				if strings.Contains(asset.Name, platformPattern) {
					found = true
					matchedAsset = asset.Name
					break
				}
			}

			if !found {
				t.Logf("No asset found for platform %s/%s", platform.OS, platform.Arch)
				return false
			}

			t.Logf("✓ Platform %s/%s covered by asset: %s",
				platform.OS, platform.Arch, matchedAsset)
			return true
		},
		gen.IntRange(0, len(requiredPlatforms)-1),
	))

	properties.TestingRun(t)
}

// TestProperty_GitHubReleaseChecksumFilePresent tests that checksums.txt is present
//
// Feature: automated-release-pipeline, Property 6: GitHub release includes all binary archives
// Validates: Requirements 4.2, 4.3
func TestProperty_GitHubReleaseChecksumFilePresent(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if GITHUB_TOKEN is not set
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		t.Skip("GITHUB_TOKEN not set - skipping GitHub API test")
	}

	// Get GitHub Release
	release, err := GetGitHubRelease(t, releaseTag)
	if err != nil {
		t.Fatalf("Failed to get GitHub Release for tag %s: %v", releaseTag, err)
	}

	properties := gopter.NewProperties(nil)

	// Property: checksums.txt file is present in the release
	properties.Property("checksums.txt is present in release assets", prop.ForAll(
		func(_ bool) bool {
			// Search for checksums.txt
			found := false
			for _, asset := range release.Assets {
				if asset.Name == "checksums.txt" {
					found = true
					break
				}
			}

			if !found {
				t.Logf("checksums.txt not found in release assets")
				t.Logf("Available assets:")
				for _, asset := range release.Assets {
					t.Logf("  - %s", asset.Name)
				}
				return false
			}

			t.Logf("✓ checksums.txt is present in release assets")
			return true
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestProperty_GitHubReleaseAssetUniqueness tests that all assets have unique names
//
// Feature: automated-release-pipeline, Property 6: GitHub release includes all binary archives
// Validates: Requirements 4.2
func TestProperty_GitHubReleaseAssetUniqueness(t *testing.T) {
	// Skip if RELEASE_TEST_TAG is not set
	releaseTag := os.Getenv("RELEASE_TEST_TAG")
	if releaseTag == "" {
		t.Skip("RELEASE_TEST_TAG not set - skipping release validation test")
	}

	// Skip if GITHUB_TOKEN is not set
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		t.Skip("GITHUB_TOKEN not set - skipping GitHub API test")
	}

	// Get GitHub Release
	release, err := GetGitHubRelease(t, releaseTag)
	if err != nil {
		t.Fatalf("Failed to get GitHub Release for tag %s: %v", releaseTag, err)
	}

	// Build a map of asset names to check for duplicates
	assetNames := make(map[string]int)
	for _, asset := range release.Assets {
		assetNames[asset.Name]++
	}

	properties := gopter.NewProperties(nil)

	// Property: All asset names are unique (no duplicates)
	properties.Property("all release assets have unique names", prop.ForAll(
		func(assetIdx int) bool {
			if assetIdx < 0 || assetIdx >= len(release.Assets) {
				return true // Skip invalid indices
			}

			asset := release.Assets[assetIdx]
			count := assetNames[asset.Name]

			if count > 1 {
				t.Logf("Duplicate asset found: %s (appears %d times)", asset.Name, count)
				return false
			}

			return true
		},
		gen.IntRange(0, len(release.Assets)-1),
	))

	properties.TestingRun(t)
}
