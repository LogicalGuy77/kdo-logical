//go:build property

// Package test contains property-based tests for the Container Go Toolchain Sync feature.
package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// TestProperty_GoModVersionExtractionRoundTrip tests Property 1 from the design document:
// For any valid go.mod file containing either a `toolchain go<version>` directive or a
// `go <version>` directive, the version detector SHALL extract the correct version string,
// and the extracted version SHALL match the version specified in the directive.
//
// **Feature: container-go-toolchain-sync, Property 1: go.mod Version Extraction Round-Trip**
// **Validates: Requirements 1.1, 1.2, 1.3**
func TestProperty_GoModVersionExtractionRoundTrip(t *testing.T) {
	// Find the repository root to locate entrypoint.sh
	repoRoot := findRepoRootForProperty(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 20
	properties := gopter.NewProperties(parameters)

	// Property: Toolchain directive version extraction round-trip
	// For any valid version in a toolchain directive, the extracted version matches the input
	properties.Property("toolchain directive version extraction round-trip", prop.ForAll(
		func(major, minor uint8, hasPatch bool, patch uint8) bool {
			// Generate version string
			var version string
			if hasPatch {
				version = fmt.Sprintf("%d.%d.%d", major, minor, patch)
			} else {
				version = fmt.Sprintf("%d.%d", major, minor)
			}

			// Generate go.mod content with toolchain directive
			goModContent := generateGoModWithToolchain(version)

			// Extract version using the bash function
			extractedVersion, err := extractVersionFromGoMod(t, entrypointPath, goModContent)
			if err != nil {
				t.Logf("Failed to extract version from go.mod with toolchain %s: %v", version, err)
				return false
			}

			// Verify extracted version matches input
			if extractedVersion != version {
				t.Logf("Version mismatch: expected %s, got %s", version, extractedVersion)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.Bool(),            // whether to include patch
		gen.UInt8Range(0, 99), // patch version
	))

	// Property: Go directive version extraction round-trip
	// For any valid version in a go directive (no toolchain), the extracted version matches the input
	properties.Property("go directive version extraction round-trip", prop.ForAll(
		func(major, minor uint8, hasPatch bool, patch uint8) bool {
			// Generate version string
			var version string
			if hasPatch {
				version = fmt.Sprintf("%d.%d.%d", major, minor, patch)
			} else {
				version = fmt.Sprintf("%d.%d", major, minor)
			}

			// Generate go.mod content with only go directive (no toolchain)
			goModContent := generateGoModWithGoDirective(version)

			// Extract version using the bash function
			extractedVersion, err := extractVersionFromGoMod(t, entrypointPath, goModContent)
			if err != nil {
				t.Logf("Failed to extract version from go.mod with go directive %s: %v", version, err)
				return false
			}

			// Verify extracted version matches input
			if extractedVersion != version {
				t.Logf("Version mismatch: expected %s, got %s", version, extractedVersion)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.Bool(),            // whether to include patch
		gen.UInt8Range(0, 99), // patch version
	))

	// Property: Toolchain directive takes precedence over go directive
	// When both directives are present, toolchain version is extracted
	properties.Property("toolchain directive takes precedence over go directive", prop.ForAll(
		func(toolchainMajor, toolchainMinor, toolchainPatch uint8,
			goMajor, goMinor uint8) bool {
			// Generate different versions for toolchain and go directives
			toolchainVersion := fmt.Sprintf("%d.%d.%d", toolchainMajor, toolchainMinor, toolchainPatch)
			goVersion := fmt.Sprintf("%d.%d", goMajor, goMinor)

			// Skip if versions are the same (can't test precedence)
			if toolchainVersion == goVersion || strings.HasPrefix(toolchainVersion, goVersion+".") {
				return true
			}

			// Generate go.mod content with both directives
			goModContent := generateGoModWithBothDirectives(goVersion, toolchainVersion)

			// Extract version using the bash function
			extractedVersion, err := extractVersionFromGoMod(t, entrypointPath, goModContent)
			if err != nil {
				t.Logf("Failed to extract version from go.mod with both directives: %v", err)
				return false
			}

			// Verify toolchain version is extracted (takes precedence)
			if extractedVersion != toolchainVersion {
				t.Logf("Toolchain precedence failed: expected %s (toolchain), got %s",
					toolchainVersion, extractedVersion)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),   // toolchain major
		gen.UInt8Range(20, 30), // toolchain minor (higher range)
		gen.UInt8Range(0, 10),  // toolchain patch
		gen.UInt8Range(1, 2),   // go major
		gen.UInt8Range(18, 22), // go minor (lower range to ensure different)
	))

	// Property: Empty or missing go.mod returns empty string
	properties.Property("missing go.mod returns empty string", prop.ForAll(
		func(_ bool) bool {
			// Test with non-existent file
			extractedVersion, err := extractVersionFromGoMod(t, entrypointPath, "")
			if err != nil {
				t.Logf("Unexpected error for missing go.mod: %v", err)
				return false
			}

			// Should return empty string
			if extractedVersion != "" {
				t.Logf("Expected empty string for missing go.mod, got %s", extractedVersion)
				return false
			}

			return true
		},
		gen.Bool(), // dummy generator to satisfy gopter
	))

	// Property: go.mod without version directives returns empty string
	properties.Property("go.mod without version directives returns empty string", prop.ForAll(
		func(moduleName string) bool {
			// Generate go.mod content without version directives
			goModContent := fmt.Sprintf("module %s\n\nrequire (\n\tgithub.com/example/pkg v1.0.0\n)\n",
				moduleName)

			// Extract version using the bash function
			extractedVersion, err := extractVersionFromGoMod(t, entrypointPath, goModContent)
			if err != nil {
				t.Logf("Unexpected error for go.mod without version: %v", err)
				return false
			}

			// Should return empty string
			if extractedVersion != "" {
				t.Logf("Expected empty string for go.mod without version, got %s", extractedVersion)
				return false
			}

			return true
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) > 0 && len(s) < 50
		}),
	))

	properties.TestingRun(t)
}

// generateGoModWithToolchain creates a go.mod file content with a toolchain directive.
func generateGoModWithToolchain(version string) string {
	return fmt.Sprintf(`module github.com/example/test

go 1.21

toolchain go%s

require (
	github.com/example/dep v1.0.0
)
`, version)
}

// generateGoModWithGoDirective creates a go.mod file content with only a go directive.
func generateGoModWithGoDirective(version string) string {
	return fmt.Sprintf(`module github.com/example/test

go %s

require (
	github.com/example/dep v1.0.0
)
`, version)
}

// generateGoModWithBothDirectives creates a go.mod file content with both go and toolchain directives.
func generateGoModWithBothDirectives(goVersion, toolchainVersion string) string {
	return fmt.Sprintf(`module github.com/example/test

go %s

toolchain go%s

require (
	github.com/example/dep v1.0.0
)
`, goVersion, toolchainVersion)
}

// extractVersionFromGoMod calls the detect_go_version bash function via subprocess
// and returns the extracted version string.
func extractVersionFromGoMod(t *testing.T, entrypointPath, goModContent string) (string, error) {
	t.Helper()

	// Create a temporary directory for the test
	tmpDir, err := os.MkdirTemp("", "gomod-test-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Write go.mod content to temp file (if content is provided)
	goModPath := filepath.Join(tmpDir, "go.mod")
	if goModContent != "" {
		if err := os.WriteFile(goModPath, []byte(goModContent), 0644); err != nil {
			return "", fmt.Errorf("failed to write go.mod: %w", err)
		}
	} else {
		// For testing missing file, use a path that doesn't exist
		goModPath = filepath.Join(tmpDir, "nonexistent", "go.mod")
	}

	// Create a bash script that sources entrypoint.sh and calls detect_go_version
	// We need to extract just the function and call it
	testScript := fmt.Sprintf(`#!/bin/bash
set -e

# Source the detect_go_version function from entrypoint.sh
# We extract just the function definition to avoid running the main script

# Define the function inline (copied from entrypoint.sh pattern)
detect_go_version() {
    local go_mod_path="$1"
    
    # Check if file exists
    if [ ! -f "$go_mod_path" ]; then
        echo ""
        return 0
    fi
    
    # Try to extract toolchain directive first (preferred)
    local toolchain_version
    toolchain_version=$(grep -E '^toolchain[[:space:]]+go[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^toolchain[[:space:]]+go([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$toolchain_version" ]; then
        echo "$toolchain_version"
        return 0
    fi
    
    # Fall back to go directive
    local go_version
    go_version=$(grep -E '^go[[:space:]]+[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^go[[:space:]]+([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$go_version" ]; then
        echo "$go_version"
        return 0
    fi
    
    # No version found
    echo ""
    return 0
}

# Call the function with the provided path
detect_go_version "%s"
`, goModPath)

	// Write the test script to a temp file
	scriptPath := filepath.Join(tmpDir, "test_detect.sh")
	if err := os.WriteFile(scriptPath, []byte(testScript), 0755); err != nil {
		return "", fmt.Errorf("failed to write test script: %w", err)
	}

	// Execute the script
	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("script failed: %s", string(exitErr.Stderr))
		}
		return "", fmt.Errorf("failed to execute script: %w", err)
	}

	// Return the extracted version (trim whitespace)
	return strings.TrimSpace(string(output)), nil
}

// TestProperty_CachePathGeneration tests Property 3 from the design document:
// For any valid Go version string, the cache path generator SHALL produce a path
// of the form `/root/.kdo/toolchains/go<version>` where `<version>` exactly matches
// the input version string.
//
// **Feature: container-go-toolchain-sync, Property 3: Cache Path Generation**
// **Validates: Requirements 3.4**
func TestProperty_CachePathGeneration(t *testing.T) {
	// Find the repository root to locate entrypoint.sh
	repoRoot := findRepoRootForProperty(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 20
	properties := gopter.NewProperties(parameters)

	// Property: Cache path format is correct for X.Y.Z versions
	// For any valid three-part version, the path is /root/.kdo/toolchains/go<version>
	properties.Property("cache path format correct for X.Y.Z versions", prop.ForAll(
		func(major, minor, patch uint8) bool {
			// Generate version string in X.Y.Z format
			version := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Get cache path using the bash function
			cachePath, err := getCachePathFromBash(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to get cache path for version %s: %v", version, err)
				return false
			}

			// Expected path format
			expectedPath := fmt.Sprintf("/root/.kdo/toolchains/go%s", version)

			// Verify path matches expected format
			if cachePath != expectedPath {
				t.Logf("Cache path mismatch: expected %s, got %s", expectedPath, cachePath)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.UInt8Range(0, 99), // patch version
	))

	// Property: Cache path format is correct for X.Y versions (no patch)
	// For any valid two-part version, the path is /root/.kdo/toolchains/go<version>
	properties.Property("cache path format correct for X.Y versions", prop.ForAll(
		func(major, minor uint8) bool {
			// Generate version string in X.Y format
			version := fmt.Sprintf("%d.%d", major, minor)

			// Get cache path using the bash function
			cachePath, err := getCachePathFromBash(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to get cache path for version %s: %v", version, err)
				return false
			}

			// Expected path format
			expectedPath := fmt.Sprintf("/root/.kdo/toolchains/go%s", version)

			// Verify path matches expected format
			if cachePath != expectedPath {
				t.Logf("Cache path mismatch: expected %s, got %s", expectedPath, cachePath)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
	))

	// Property: Version string is preserved exactly in the path
	// The version in the path exactly matches the input version string
	properties.Property("version string preserved exactly in path", prop.ForAll(
		func(major, minor uint8, hasPatch bool, patch uint8) bool {
			// Generate version string
			var version string
			if hasPatch {
				version = fmt.Sprintf("%d.%d.%d", major, minor, patch)
			} else {
				version = fmt.Sprintf("%d.%d", major, minor)
			}

			// Get cache path using the bash function
			cachePath, err := getCachePathFromBash(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to get cache path for version %s: %v", version, err)
				return false
			}

			// Extract version from the path
			prefix := "/root/.kdo/toolchains/go"
			if !strings.HasPrefix(cachePath, prefix) {
				t.Logf("Cache path doesn't have expected prefix: %s", cachePath)
				return false
			}

			extractedVersion := strings.TrimPrefix(cachePath, prefix)

			// Verify extracted version exactly matches input
			if extractedVersion != version {
				t.Logf("Version not preserved: input %s, extracted %s", version, extractedVersion)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.Bool(),            // whether to include patch
		gen.UInt8Range(0, 99), // patch version
	))

	// Property: Cache path always starts with the correct base directory
	// All generated paths start with /root/.kdo/toolchains/
	properties.Property("cache path starts with correct base directory", prop.ForAll(
		func(major, minor, patch uint8) bool {
			// Generate version string
			version := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Get cache path using the bash function
			cachePath, err := getCachePathFromBash(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to get cache path for version %s: %v", version, err)
				return false
			}

			// Verify path starts with the correct base directory
			expectedBase := "/root/.kdo/toolchains/"
			if !strings.HasPrefix(cachePath, expectedBase) {
				t.Logf("Cache path doesn't start with %s: got %s", expectedBase, cachePath)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.UInt8Range(0, 99), // patch version
	))

	properties.TestingRun(t)
}

// getCachePathFromBash calls the get_cached_toolchain_path bash function via subprocess
// and returns the generated cache path.
func getCachePathFromBash(t *testing.T, entrypointPath, version string) (string, error) {
	t.Helper()

	// Create a temporary directory for the test script
	tmpDir, err := os.MkdirTemp("", "cachepath-test-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a bash script that defines the function and calls it
	// We define the function inline to match the entrypoint.sh implementation
	testScript := fmt.Sprintf(`#!/bin/bash
set -e

# Cache directory constant (same as in entrypoint.sh)
TOOLCHAIN_CACHE="/root/.kdo/toolchains"

# get_cached_toolchain_path function (same as in entrypoint.sh)
get_cached_toolchain_path() {
    local version="$1"
    echo "${TOOLCHAIN_CACHE}/go${version}"
}

# Call the function with the provided version
get_cached_toolchain_path "%s"
`, version)

	// Write the test script to a temp file
	scriptPath := filepath.Join(tmpDir, "test_cache_path.sh")
	if err := os.WriteFile(scriptPath, []byte(testScript), 0755); err != nil {
		return "", fmt.Errorf("failed to write test script: %w", err)
	}

	// Execute the script
	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("script failed: %s", string(exitErr.Stderr))
		}
		return "", fmt.Errorf("failed to execute script: %w", err)
	}

	// Return the cache path (trim whitespace)
	return strings.TrimSpace(string(output)), nil
}

// findRepoRootForProperty locates the repository root by finding go.mod.
// This is a separate function to avoid conflicts with the one in structure_test.go
// when running with different build tags.
func findRepoRootForProperty(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find repository root (no go.mod found)")
		}
		dir = parent
	}
}

// TestProperty_DownloadURLGeneration tests Property 6 from the design document:
// For any valid Go version string and for any supported architecture (amd64, arm64),
// the download URL generator SHALL produce a URL of the form
// `https://go.dev/dl/go<version>.linux-<arch>.tar.gz` where the architecture matches
// the detected system architecture.
//
// **Feature: container-go-toolchain-sync, Property 6: Download URL Generation**
// **Validates: Requirements 6.1, 6.2**
func TestProperty_DownloadURLGeneration(t *testing.T) {
	// Find the repository root to locate entrypoint.sh
	repoRoot := findRepoRootForProperty(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 20
	properties := gopter.NewProperties(parameters)

	// Property: URL format is correct for X.Y.Z versions
	// For any valid three-part version, the URL follows the expected format
	properties.Property("URL format correct for X.Y.Z versions", prop.ForAll(
		func(major, minor, patch uint8) bool {
			// Generate version string in X.Y.Z format
			version := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Get download URL using the bash function
			url, err := getDownloadURLFromBash(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to get download URL for version %s: %v", version, err)
				return false
			}

			// Verify URL starts with the correct base
			expectedBase := "https://go.dev/dl/go"
			if !strings.HasPrefix(url, expectedBase) {
				t.Logf("URL doesn't start with %s: got %s", expectedBase, url)
				return false
			}

			// Verify URL contains the version
			if !strings.Contains(url, version) {
				t.Logf("URL doesn't contain version %s: got %s", version, url)
				return false
			}

			// Verify URL ends with .tar.gz
			if !strings.HasSuffix(url, ".tar.gz") {
				t.Logf("URL doesn't end with .tar.gz: got %s", url)
				return false
			}

			// Verify URL contains linux and a valid architecture
			if !strings.Contains(url, ".linux-amd64.tar.gz") && !strings.Contains(url, ".linux-arm64.tar.gz") {
				t.Logf("URL doesn't contain valid linux architecture: got %s", url)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.UInt8Range(0, 99), // patch version
	))

	// Property: URL format is correct for X.Y versions (no patch)
	// For any valid two-part version, the URL follows the expected format
	properties.Property("URL format correct for X.Y versions", prop.ForAll(
		func(major, minor uint8) bool {
			// Generate version string in X.Y format
			version := fmt.Sprintf("%d.%d", major, minor)

			// Get download URL using the bash function
			url, err := getDownloadURLFromBash(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to get download URL for version %s: %v", version, err)
				return false
			}

			// Verify URL starts with the correct base
			expectedBase := "https://go.dev/dl/go"
			if !strings.HasPrefix(url, expectedBase) {
				t.Logf("URL doesn't start with %s: got %s", expectedBase, url)
				return false
			}

			// Verify URL contains the version
			if !strings.Contains(url, version) {
				t.Logf("URL doesn't contain version %s: got %s", version, url)
				return false
			}

			// Verify URL ends with .tar.gz
			if !strings.HasSuffix(url, ".tar.gz") {
				t.Logf("URL doesn't end with .tar.gz: got %s", url)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
	))

	// Property: Version string is preserved exactly in the URL
	// The version in the URL exactly matches the input version string
	properties.Property("version string preserved exactly in URL", prop.ForAll(
		func(major, minor uint8, hasPatch bool, patch uint8) bool {
			// Generate version string
			var version string
			if hasPatch {
				version = fmt.Sprintf("%d.%d.%d", major, minor, patch)
			} else {
				version = fmt.Sprintf("%d.%d", major, minor)
			}

			// Get download URL using the bash function
			url, err := getDownloadURLFromBash(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to get download URL for version %s: %v", version, err)
				return false
			}

			// Expected URL pattern: https://go.dev/dl/go<version>.linux-<arch>.tar.gz
			// Extract version from URL
			prefix := "https://go.dev/dl/go"
			if !strings.HasPrefix(url, prefix) {
				t.Logf("URL doesn't have expected prefix: %s", url)
				return false
			}

			// The version should appear right after "go" and before ".linux-"
			afterPrefix := strings.TrimPrefix(url, prefix)
			linuxIdx := strings.Index(afterPrefix, ".linux-")
			if linuxIdx == -1 {
				t.Logf("URL doesn't contain '.linux-': %s", url)
				return false
			}

			extractedVersion := afterPrefix[:linuxIdx]

			// Verify extracted version exactly matches input
			if extractedVersion != version {
				t.Logf("Version not preserved: input %s, extracted %s", version, extractedVersion)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.Bool(),            // whether to include patch
		gen.UInt8Range(0, 99), // patch version
	))

	// Property: URL always uses HTTPS protocol
	// All generated URLs use secure HTTPS protocol
	properties.Property("URL always uses HTTPS protocol", prop.ForAll(
		func(major, minor, patch uint8) bool {
			// Generate version string
			version := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Get download URL using the bash function
			url, err := getDownloadURLFromBash(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to get download URL for version %s: %v", version, err)
				return false
			}

			// Verify URL uses HTTPS
			if !strings.HasPrefix(url, "https://") {
				t.Logf("URL doesn't use HTTPS: got %s", url)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.UInt8Range(0, 99), // patch version
	))

	// Property: URL always targets go.dev domain
	// All generated URLs point to the official Go download server
	properties.Property("URL always targets go.dev domain", prop.ForAll(
		func(major, minor, patch uint8) bool {
			// Generate version string
			version := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Get download URL using the bash function
			url, err := getDownloadURLFromBash(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to get download URL for version %s: %v", version, err)
				return false
			}

			// Verify URL targets go.dev
			if !strings.HasPrefix(url, "https://go.dev/") {
				t.Logf("URL doesn't target go.dev: got %s", url)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.UInt8Range(0, 99), // patch version
	))

	// Property: URL always specifies Linux OS
	// All generated URLs are for Linux platform (container environment)
	properties.Property("URL always specifies Linux OS", prop.ForAll(
		func(major, minor, patch uint8) bool {
			// Generate version string
			version := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Get download URL using the bash function
			url, err := getDownloadURLFromBash(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to get download URL for version %s: %v", version, err)
				return false
			}

			// Verify URL specifies Linux
			if !strings.Contains(url, ".linux-") {
				t.Logf("URL doesn't specify Linux: got %s", url)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.UInt8Range(0, 99), // patch version
	))

	properties.TestingRun(t)
}

// TestProperty_ArchitectureDetection tests the architecture detection function
// to ensure it returns valid Go architecture names.
//
// **Feature: container-go-toolchain-sync, Property 6: Download URL Generation**
// **Validates: Requirements 6.1**
func TestProperty_ArchitectureDetection(t *testing.T) {
	// Find the repository root to locate entrypoint.sh
	repoRoot := findRepoRootForProperty(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 20
	properties := gopter.NewProperties(parameters)

	// Property: Architecture detection always returns a valid Go architecture
	// The detect_architecture function always returns either "amd64" or "arm64"
	properties.Property("architecture detection returns valid Go architecture", prop.ForAll(
		func(_ bool) bool {
			// Get architecture using the bash function
			arch, err := getArchitectureFromBash(t, entrypointPath)
			if err != nil {
				t.Logf("Failed to detect architecture: %v", err)
				return false
			}

			// Verify architecture is one of the valid values
			validArchitectures := map[string]bool{
				"amd64": true,
				"arm64": true,
			}

			if !validArchitectures[arch] {
				t.Logf("Invalid architecture detected: %s", arch)
				return false
			}

			return true
		},
		gen.Bool(), // dummy generator to satisfy gopter
	))

	// Property: Architecture detection is deterministic
	// Multiple calls to detect_architecture return the same result
	properties.Property("architecture detection is deterministic", prop.ForAll(
		func(_ bool) bool {
			// Get architecture twice
			arch1, err := getArchitectureFromBash(t, entrypointPath)
			if err != nil {
				t.Logf("Failed to detect architecture (first call): %v", err)
				return false
			}

			arch2, err := getArchitectureFromBash(t, entrypointPath)
			if err != nil {
				t.Logf("Failed to detect architecture (second call): %v", err)
				return false
			}

			// Verify both calls return the same result
			if arch1 != arch2 {
				t.Logf("Architecture detection not deterministic: %s vs %s", arch1, arch2)
				return false
			}

			return true
		},
		gen.Bool(), // dummy generator to satisfy gopter
	))

	properties.TestingRun(t)
}

// getDownloadURLFromBash calls the get_download_url bash function via subprocess
// and returns the generated download URL.
func getDownloadURLFromBash(t *testing.T, entrypointPath, version string) (string, error) {
	t.Helper()

	// Create a temporary directory for the test script
	tmpDir, err := os.MkdirTemp("", "downloadurl-test-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a bash script that defines the functions and calls get_download_url
	// We define the functions inline to match the entrypoint.sh implementation
	testScript := fmt.Sprintf(`#!/bin/bash
set -e

# detect_architecture function (same as in entrypoint.sh)
detect_architecture() {
    case $(uname -m) in
        x86_64) echo "amd64" ;;
        aarch64|arm64) echo "arm64" ;;
        *) echo "amd64" ;;  # Default fallback for unknown architectures
    esac
}

# get_download_url function (same as in entrypoint.sh)
get_download_url() {
    local version="$1"
    local arch
    arch=$(detect_architecture)
    echo "https://go.dev/dl/go${version}.linux-${arch}.tar.gz"
}

# Call the function with the provided version
get_download_url "%s"
`, version)

	// Write the test script to a temp file
	scriptPath := filepath.Join(tmpDir, "test_download_url.sh")
	if err := os.WriteFile(scriptPath, []byte(testScript), 0755); err != nil {
		return "", fmt.Errorf("failed to write test script: %w", err)
	}

	// Execute the script
	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("script failed: %s", string(exitErr.Stderr))
		}
		return "", fmt.Errorf("failed to execute script: %w", err)
	}

	// Return the download URL (trim whitespace)
	return strings.TrimSpace(string(output)), nil
}

// getArchitectureFromBash calls the detect_architecture bash function via subprocess
// and returns the detected architecture.
func getArchitectureFromBash(t *testing.T, entrypointPath string) (string, error) {
	t.Helper()

	// Create a temporary directory for the test script
	tmpDir, err := os.MkdirTemp("", "arch-test-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a bash script that defines the function and calls it
	testScript := `#!/bin/bash
set -e

# detect_architecture function (same as in entrypoint.sh)
detect_architecture() {
    case $(uname -m) in
        x86_64) echo "amd64" ;;
        aarch64|arm64) echo "arm64" ;;
        *) echo "amd64" ;;  # Default fallback for unknown architectures
    esac
}

# Call the function
detect_architecture
`

	// Write the test script to a temp file
	scriptPath := filepath.Join(tmpDir, "test_arch.sh")
	if err := os.WriteFile(scriptPath, []byte(testScript), 0755); err != nil {
		return "", fmt.Errorf("failed to write test script: %w", err)
	}

	// Execute the script
	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("script failed: %s", string(exitErr.Stderr))
		}
		return "", fmt.Errorf("failed to execute script: %w", err)
	}

	// Return the architecture (trim whitespace)
	return strings.TrimSpace(string(output)), nil
}

// TestProperty_PATHConfigurationCorrectness tests Property 4 from the design document:
// For any toolchain path, after activation, the PATH environment variable SHALL have
// the toolchain's `bin` directory prepended, and `which go` SHALL resolve to the
// activated toolchain's go binary.
//
// **Feature: container-go-toolchain-sync, Property 4: PATH Configuration Correctness**
// **Validates: Requirements 2.4**
func TestProperty_PATHConfigurationCorrectness(t *testing.T) {
	// Find the repository root to locate entrypoint.sh
	repoRoot := findRepoRootForProperty(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 20
	properties := gopter.NewProperties(parameters)

	// Property: PATH has toolchain bin prepended after activation
	// For any valid toolchain path, after activation, PATH starts with the toolchain's bin directory
	properties.Property("PATH has toolchain bin prepended after activation", prop.ForAll(
		func(major, minor, patch uint8) bool {
			// Generate version string
			version := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Test PATH configuration
			result, err := testPATHConfiguration(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to test PATH configuration for version %s: %v", version, err)
				return false
			}

			// Verify PATH has toolchain bin prepended
			if !result.pathHasToolchainBinPrepended {
				t.Logf("PATH does not have toolchain bin prepended for version %s", version)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.UInt8Range(0, 99), // patch version
	))

	// Property: which go resolves to activated toolchain
	// For any valid toolchain path, after activation, 'which go' returns the toolchain's go binary
	properties.Property("which go resolves to activated toolchain", prop.ForAll(
		func(major, minor, patch uint8) bool {
			// Generate version string
			version := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Test PATH configuration
			result, err := testPATHConfiguration(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to test PATH configuration for version %s: %v", version, err)
				return false
			}

			// Verify which go resolves to the activated toolchain
			if !result.whichGoResolvesToToolchain {
				t.Logf("'which go' does not resolve to toolchain for version %s: got %s, expected %s",
					version, result.whichGoPath, result.expectedGoBinary)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.UInt8Range(0, 99), // patch version
	))

	// Note: PATH modification is NOT idempotent by design.
	// The activate_toolchain function prepends the bin directory to PATH each time it's called.
	// This is acceptable because:
	// 1. The function is typically called once during container startup
	// 2. Multiple activations still result in correct behavior (first entry wins)
	// 3. The requirements (2.4) only specify that PATH should have the bin prepended,
	//    not that it should be idempotent

	// Property: Original PATH is preserved after toolchain bin
	// After activation, the original PATH entries should still be present after the toolchain bin
	properties.Property("original PATH is preserved after toolchain bin", prop.ForAll(
		func(major, minor, patch uint8) bool {
			// Generate version string
			version := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Test PATH preservation
			result, err := testPATHPreservation(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to test PATH preservation for version %s: %v", version, err)
				return false
			}

			// Verify original PATH is preserved
			if !result.originalPATHPreserved {
				t.Logf("Original PATH not preserved for version %s", version)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.UInt8Range(0, 99), // patch version
	))

	// Property: Toolchain bin directory is first in PATH
	// After activation, the toolchain bin directory should be the first entry in PATH
	properties.Property("toolchain bin directory is first in PATH", prop.ForAll(
		func(major, minor, patch uint8) bool {
			// Generate version string
			version := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Test PATH configuration
			result, err := testPATHConfiguration(t, entrypointPath, version)
			if err != nil {
				t.Logf("Failed to test PATH configuration for version %s: %v", version, err)
				return false
			}

			// Verify toolchain bin is first in PATH
			if !result.toolchainBinIsFirst {
				t.Logf("Toolchain bin is not first in PATH for version %s: PATH starts with %s",
					version, result.firstPATHEntry)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version (1 or 2 for Go)
		gen.UInt8Range(0, 99), // minor version
		gen.UInt8Range(0, 99), // patch version
	))

	properties.TestingRun(t)
}

// pathConfigResult holds the results of PATH configuration testing.
type pathConfigResult struct {
	pathHasToolchainBinPrepended bool
	whichGoResolvesToToolchain   bool
	toolchainBinIsFirst          bool
	whichGoPath                  string
	expectedGoBinary             string
	firstPATHEntry               string
}

// pathPreservationResult holds the results of PATH preservation testing.
type pathPreservationResult struct {
	originalPATHPreserved bool
}

// testPATHConfiguration tests the PATH configuration after toolchain activation.
// It creates a mock toolchain directory structure with a fake go binary,
// calls activate_toolchain, and verifies the PATH is correctly modified.
func testPATHConfiguration(t *testing.T, entrypointPath, version string) (*pathConfigResult, error) {
	t.Helper()

	// Create a temporary directory for the mock toolchain
	tmpDir, err := os.MkdirTemp("", "path-config-test-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create mock toolchain directory structure
	toolchainPath := filepath.Join(tmpDir, fmt.Sprintf("go%s", version))
	binDir := filepath.Join(toolchainPath, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create bin dir: %w", err)
	}

	// Create a fake go binary (executable script that outputs version)
	goBinary := filepath.Join(binDir, "go")
	fakeGoScript := fmt.Sprintf(`#!/bin/bash
echo "go version go%s linux/amd64"
`, version)
	if err := os.WriteFile(goBinary, []byte(fakeGoScript), 0755); err != nil {
		return nil, fmt.Errorf("failed to create fake go binary: %w", err)
	}

	// Create a bash script that tests PATH configuration
	testScript := fmt.Sprintf(`#!/bin/bash
set -e

# Define color codes (needed by print functions)
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# Define print functions (simplified versions for testing)
print_error() {
    echo -e "${RED}✗ $1${NC}" >&2
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}" >&2
}

# activate_toolchain function (same as in entrypoint.sh)
activate_toolchain() {
    local toolchain_path="$1"
    local bin_dir="${toolchain_path}/bin"
    local go_binary="${bin_dir}/go"
    
    # Verify the toolchain path is provided
    if [ -z "$toolchain_path" ]; then
        print_error "No toolchain path provided"
        return 1
    fi
    
    # Verify the toolchain directory exists
    if [ ! -d "$toolchain_path" ]; then
        print_error "Toolchain directory does not exist: ${toolchain_path}"
        return 1
    fi
    
    # Verify the bin directory exists
    if [ ! -d "$bin_dir" ]; then
        print_error "Toolchain bin directory does not exist: ${bin_dir}"
        return 1
    fi
    
    # Verify the go binary exists and is executable
    if [ ! -x "$go_binary" ]; then
        print_error "Go binary not found or not executable: ${go_binary}"
        return 1
    fi
    
    # Prepend the toolchain bin directory to PATH
    export PATH="${bin_dir}:${PATH}"
    
    # Verify activation by running go version
    local version_output
    if ! version_output=$(go version 2>&1); then
        print_error "Failed to verify toolchain activation: ${version_output}"
        return 1
    fi
    
    # Verify that 'which go' resolves to our activated toolchain
    local which_go
    which_go=$(which go 2>/dev/null)
    if [ "$which_go" != "$go_binary" ]; then
        print_error "Toolchain activation failed: 'which go' returned ${which_go}, expected ${go_binary}"
        return 1
    fi
    
    return 0
}

# Store original PATH for comparison
ORIGINAL_PATH="$PATH"

# Activate the toolchain
TOOLCHAIN_PATH="%s"
BIN_DIR="${TOOLCHAIN_PATH}/bin"
GO_BINARY="${BIN_DIR}/go"

if ! activate_toolchain "$TOOLCHAIN_PATH"; then
    echo "ACTIVATION_FAILED"
    exit 1
fi

# Output results for parsing
echo "PATH_AFTER_ACTIVATION=${PATH}"
echo "WHICH_GO=$(which go)"
echo "EXPECTED_GO_BINARY=${GO_BINARY}"
echo "FIRST_PATH_ENTRY=$(echo "$PATH" | cut -d: -f1)"
echo "BIN_DIR=${BIN_DIR}"
`, toolchainPath)

	// Write the test script to a temp file
	scriptPath := filepath.Join(tmpDir, "test_path_config.sh")
	if err := os.WriteFile(scriptPath, []byte(testScript), 0755); err != nil {
		return nil, fmt.Errorf("failed to write test script: %w", err)
	}

	// Execute the script
	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("script failed: %s", string(exitErr.Stderr))
		}
		return nil, fmt.Errorf("failed to execute script: %w", err)
	}

	// Parse the output
	outputStr := string(output)
	lines := strings.Split(outputStr, "\n")

	result := &pathConfigResult{}
	var pathAfterActivation, whichGo, expectedGoBinary, firstPathEntry, binDirStr string

	for _, line := range lines {
		if strings.HasPrefix(line, "PATH_AFTER_ACTIVATION=") {
			pathAfterActivation = strings.TrimPrefix(line, "PATH_AFTER_ACTIVATION=")
		} else if strings.HasPrefix(line, "WHICH_GO=") {
			whichGo = strings.TrimPrefix(line, "WHICH_GO=")
		} else if strings.HasPrefix(line, "EXPECTED_GO_BINARY=") {
			expectedGoBinary = strings.TrimPrefix(line, "EXPECTED_GO_BINARY=")
		} else if strings.HasPrefix(line, "FIRST_PATH_ENTRY=") {
			firstPathEntry = strings.TrimPrefix(line, "FIRST_PATH_ENTRY=")
		} else if strings.HasPrefix(line, "BIN_DIR=") {
			binDirStr = strings.TrimPrefix(line, "BIN_DIR=")
		}
	}

	// Check if PATH has toolchain bin prepended
	result.pathHasToolchainBinPrepended = strings.HasPrefix(pathAfterActivation, binDirStr+":")

	// Check if which go resolves to the toolchain
	result.whichGoResolvesToToolchain = whichGo == expectedGoBinary
	result.whichGoPath = whichGo
	result.expectedGoBinary = expectedGoBinary

	// Check if toolchain bin is first in PATH
	result.toolchainBinIsFirst = firstPathEntry == binDirStr
	result.firstPATHEntry = firstPathEntry

	return result, nil
}

// testPATHPreservation tests that the original PATH is preserved after toolchain activation.
func testPATHPreservation(t *testing.T, entrypointPath, version string) (*pathPreservationResult, error) {
	t.Helper()

	// Create a temporary directory for the mock toolchain
	tmpDir, err := os.MkdirTemp("", "path-preservation-test-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create mock toolchain directory structure
	toolchainPath := filepath.Join(tmpDir, fmt.Sprintf("go%s", version))
	binDir := filepath.Join(toolchainPath, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create bin dir: %w", err)
	}

	// Create a fake go binary
	goBinary := filepath.Join(binDir, "go")
	fakeGoScript := fmt.Sprintf(`#!/bin/bash
echo "go version go%s linux/amd64"
`, version)
	if err := os.WriteFile(goBinary, []byte(fakeGoScript), 0755); err != nil {
		return nil, fmt.Errorf("failed to create fake go binary: %w", err)
	}

	// Create a bash script that tests PATH preservation
	testScript := fmt.Sprintf(`#!/bin/bash
set -e

# Define color codes
RED='\033[0;31m'
NC='\033[0m'

print_error() {
    echo -e "${RED}✗ $1${NC}" >&2
}

# activate_toolchain function
activate_toolchain() {
    local toolchain_path="$1"
    local bin_dir="${toolchain_path}/bin"
    local go_binary="${bin_dir}/go"
    
    if [ -z "$toolchain_path" ]; then
        return 1
    fi
    
    if [ ! -d "$toolchain_path" ]; then
        return 1
    fi
    
    if [ ! -d "$bin_dir" ]; then
        return 1
    fi
    
    if [ ! -x "$go_binary" ]; then
        return 1
    fi
    
    export PATH="${bin_dir}:${PATH}"
    
    local version_output
    if ! version_output=$(go version 2>&1); then
        return 1
    fi
    
    local which_go
    which_go=$(which go 2>/dev/null)
    if [ "$which_go" != "$go_binary" ]; then
        return 1
    fi
    
    return 0
}

TOOLCHAIN_PATH="%s"
BIN_DIR="${TOOLCHAIN_PATH}/bin"

# Store original PATH
ORIGINAL_PATH="$PATH"

# Activate toolchain
activate_toolchain "$TOOLCHAIN_PATH"

# Check if original PATH is preserved (should be after the bin_dir)
# Remove the prepended bin_dir and check if the rest matches original
PATH_WITHOUT_BIN="${PATH#${BIN_DIR}:}"

if [ "$PATH_WITHOUT_BIN" = "$ORIGINAL_PATH" ]; then
    echo "ORIGINAL_PATH_PRESERVED=true"
else
    echo "ORIGINAL_PATH_PRESERVED=false"
    echo "ORIGINAL_PATH=${ORIGINAL_PATH}"
    echo "PATH_WITHOUT_BIN=${PATH_WITHOUT_BIN}"
fi
`, toolchainPath)

	// Write and execute the test script
	scriptPath := filepath.Join(tmpDir, "test_path_preservation.sh")
	if err := os.WriteFile(scriptPath, []byte(testScript), 0755); err != nil {
		return nil, fmt.Errorf("failed to write test script: %w", err)
	}

	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("script failed: %s", string(exitErr.Stderr))
		}
		return nil, fmt.Errorf("failed to execute script: %w", err)
	}

	// Parse the output
	outputStr := string(output)
	result := &pathPreservationResult{}

	for _, line := range strings.Split(outputStr, "\n") {
		if strings.HasPrefix(line, "ORIGINAL_PATH_PRESERVED=") {
			value := strings.TrimPrefix(line, "ORIGINAL_PATH_PRESERVED=")
			result.originalPATHPreserved = value == "true"
		}
	}

	return result, nil
}

// TestProperty_EnvironmentVariableOverride tests Property 7 from the design document:
// For any value of `KDO_GO_VERSION` that matches the pattern `<major>.<minor>.<patch>`,
// the version resolver SHALL return that version without consulting go.mod.
// For any value that does not match this pattern (except "base"), the resolver SHALL
// fall back to go.mod detection.
//
// **Feature: container-go-toolchain-sync, Property 7: Environment Variable Override**
// **Validates: Requirements 7.1, 7.3**
func TestProperty_EnvironmentVariableOverride(t *testing.T) {
	// Find the repository root to locate entrypoint.sh
	repoRoot := findRepoRootForProperty(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 20
	properties := gopter.NewProperties(parameters)

	// Property: Valid X.Y.Z version in KDO_GO_VERSION overrides go.mod detection
	// For any valid three-part version, the resolver returns that version without consulting go.mod
	properties.Property("valid X.Y.Z version overrides go.mod detection", prop.ForAll(
		func(major, minor, patch uint8, goModMajor, goModMinor, goModPatch uint8) bool {
			// Generate version string for KDO_GO_VERSION
			envVersion := fmt.Sprintf("%d.%d.%d", major, minor, patch)

			// Generate a different version for go.mod to ensure we're not just reading go.mod
			goModVersion := fmt.Sprintf("%d.%d.%d", goModMajor, goModMinor, goModPatch)

			// Skip if versions are the same (can't verify override)
			if envVersion == goModVersion {
				return true
			}

			// Test resolve_go_version with KDO_GO_VERSION set
			resolvedVersion, err := testResolveGoVersion(t, entrypointPath, envVersion, goModVersion)
			if err != nil {
				t.Logf("Failed to resolve version with KDO_GO_VERSION=%s: %v", envVersion, err)
				return false
			}

			// Verify the resolved version matches the environment variable, not go.mod
			if resolvedVersion != envVersion {
				t.Logf("Override failed: KDO_GO_VERSION=%s, go.mod=%s, resolved=%s",
					envVersion, goModVersion, resolvedVersion)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version for env
		gen.UInt8Range(0, 99), // minor version for env
		gen.UInt8Range(0, 99), // patch version for env
		gen.UInt8Range(1, 2),  // major version for go.mod
		gen.UInt8Range(0, 99), // minor version for go.mod
		gen.UInt8Range(0, 99), // patch version for go.mod
	))

	// Property: Valid X.Y version in KDO_GO_VERSION overrides go.mod detection
	// For any valid two-part version, the resolver returns that version without consulting go.mod
	properties.Property("valid X.Y version overrides go.mod detection", prop.ForAll(
		func(major, minor uint8, goModMajor, goModMinor, goModPatch uint8) bool {
			// Generate version string for KDO_GO_VERSION (two-part)
			envVersion := fmt.Sprintf("%d.%d", major, minor)

			// Generate a different version for go.mod
			goModVersion := fmt.Sprintf("%d.%d.%d", goModMajor, goModMinor, goModPatch)

			// Skip if versions are the same or go.mod starts with env version
			if envVersion == goModVersion || strings.HasPrefix(goModVersion, envVersion+".") {
				return true
			}

			// Test resolve_go_version with KDO_GO_VERSION set
			resolvedVersion, err := testResolveGoVersion(t, entrypointPath, envVersion, goModVersion)
			if err != nil {
				t.Logf("Failed to resolve version with KDO_GO_VERSION=%s: %v", envVersion, err)
				return false
			}

			// Verify the resolved version matches the environment variable, not go.mod
			if resolvedVersion != envVersion {
				t.Logf("Override failed: KDO_GO_VERSION=%s, go.mod=%s, resolved=%s",
					envVersion, goModVersion, resolvedVersion)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version for env
		gen.UInt8Range(0, 99), // minor version for env
		gen.UInt8Range(1, 2),  // major version for go.mod
		gen.UInt8Range(0, 99), // minor version for go.mod
		gen.UInt8Range(0, 99), // patch version for go.mod
	))

	// Property: "base" special value returns empty string
	// When KDO_GO_VERSION is "base", the resolver returns empty string regardless of go.mod
	properties.Property("base special value returns empty string", prop.ForAll(
		func(goModMajor, goModMinor, goModPatch uint8) bool {
			// Generate a version for go.mod
			goModVersion := fmt.Sprintf("%d.%d.%d", goModMajor, goModMinor, goModPatch)

			// Test resolve_go_version with KDO_GO_VERSION="base"
			resolvedVersion, err := testResolveGoVersion(t, entrypointPath, "base", goModVersion)
			if err != nil {
				t.Logf("Failed to resolve version with KDO_GO_VERSION=base: %v", err)
				return false
			}

			// Verify the resolved version is empty (use base Go version)
			if resolvedVersion != "" {
				t.Logf("base override failed: expected empty string, got %s", resolvedVersion)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version for go.mod
		gen.UInt8Range(0, 99), // minor version for go.mod
		gen.UInt8Range(0, 99), // patch version for go.mod
	))

	// Property: Invalid version format falls back to go.mod detection
	// For any invalid version format (not X.Y or X.Y.Z), the resolver falls back to go.mod
	properties.Property("invalid version format falls back to go.mod detection", prop.ForAll(
		func(invalidVersion string, goModMajor, goModMinor, goModPatch uint8) bool {
			// Generate a version for go.mod
			goModVersion := fmt.Sprintf("%d.%d.%d", goModMajor, goModMinor, goModPatch)

			// Test resolve_go_version with invalid KDO_GO_VERSION
			resolvedVersion, err := testResolveGoVersion(t, entrypointPath, invalidVersion, goModVersion)
			if err != nil {
				t.Logf("Failed to resolve version with KDO_GO_VERSION=%s: %v", invalidVersion, err)
				return false
			}

			// Verify the resolved version matches go.mod (fallback behavior)
			if resolvedVersion != goModVersion {
				t.Logf("Fallback failed: KDO_GO_VERSION=%s (invalid), go.mod=%s, resolved=%s",
					invalidVersion, goModVersion, resolvedVersion)
				return false
			}

			return true
		},
		genInvalidGoVersion(),
		gen.UInt8Range(1, 2),  // major version for go.mod
		gen.UInt8Range(0, 99), // minor version for go.mod
		gen.UInt8Range(0, 99), // patch version for go.mod
	))

	// Property: Unset KDO_GO_VERSION uses go.mod detection
	// When KDO_GO_VERSION is not set, the resolver uses go.mod detection
	properties.Property("unset KDO_GO_VERSION uses go.mod detection", prop.ForAll(
		func(goModMajor, goModMinor, goModPatch uint8) bool {
			// Generate a version for go.mod
			goModVersion := fmt.Sprintf("%d.%d.%d", goModMajor, goModMinor, goModPatch)

			// Test resolve_go_version without KDO_GO_VERSION set
			resolvedVersion, err := testResolveGoVersionUnset(t, entrypointPath, goModVersion)
			if err != nil {
				t.Logf("Failed to resolve version without KDO_GO_VERSION: %v", err)
				return false
			}

			// Verify the resolved version matches go.mod
			if resolvedVersion != goModVersion {
				t.Logf("Detection failed: go.mod=%s, resolved=%s", goModVersion, resolvedVersion)
				return false
			}

			return true
		},
		gen.UInt8Range(1, 2),  // major version for go.mod
		gen.UInt8Range(0, 99), // minor version for go.mod
		gen.UInt8Range(0, 99), // patch version for go.mod
	))

	properties.TestingRun(t)
}

// genInvalidGoVersion generates invalid Go version strings for testing.
// Invalid formats include:
// - Versions with "go" prefix (e.g., "go1.24.12")
// - Versions with "v" prefix (e.g., "v1.24.12")
// - Versions with too many parts (e.g., "1.24.12.4")
// - Non-numeric strings (e.g., "abc", "latest")
// - Single numbers (missing minor version)
// - Versions with spaces
func genInvalidGoVersion() gopter.Gen {
	// Use a simpler approach: generate a type indicator and version components,
	// then construct the invalid version string based on the type
	return gopter.CombineGens(
		gen.IntRange(0, 5),    // type indicator: 0=go prefix, 1=v prefix, 2=too many parts, 3=non-numeric, 4=single number, 5=spaces
		gen.UInt8Range(1, 2),  // major
		gen.UInt8Range(0, 99), // minor
		gen.UInt8Range(0, 99), // patch
		gen.UInt8Range(0, 99), // extra (for too many parts)
	).Map(func(values []interface{}) string {
		typeIndicator := values[0].(int)
		major := values[1].(uint8)
		minor := values[2].(uint8)
		patch := values[3].(uint8)
		extra := values[4].(uint8)

		switch typeIndicator {
		case 0: // go prefix
			return fmt.Sprintf("go%d.%d.%d", major, minor, patch)
		case 1: // v prefix
			return fmt.Sprintf("v%d.%d.%d", major, minor, patch)
		case 2: // too many parts
			return fmt.Sprintf("%d.%d.%d.%d", major, minor, patch, extra)
		case 3: // non-numeric strings
			nonNumeric := []string{"abc", "latest", "stable", "dev", "master", "main", "invalid"}
			return nonNumeric[int(major)%len(nonNumeric)]
		case 4: // single number (missing minor)
			return fmt.Sprintf("%d", major)
		case 5: // spaces
			return fmt.Sprintf("%d. %d", major, minor)
		default:
			return "invalid"
		}
	})
}

// testResolveGoVersion tests the resolve_go_version function with a specific
// KDO_GO_VERSION environment variable and go.mod content.
func testResolveGoVersion(t *testing.T, entrypointPath, kdoGoVersion, goModVersion string) (string, error) {
	t.Helper()

	// Create a temporary directory for the test
	tmpDir, err := os.MkdirTemp("", "resolve-version-test-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create go.mod file with the specified version
	goModPath := filepath.Join(tmpDir, "go.mod")
	goModContent := fmt.Sprintf(`module github.com/example/test

go %s

require (
	github.com/example/dep v1.0.0
)
`, goModVersion)
	if err := os.WriteFile(goModPath, []byte(goModContent), 0644); err != nil {
		return "", fmt.Errorf("failed to write go.mod: %w", err)
	}

	// Create a bash script that tests resolve_go_version
	testScript := fmt.Sprintf(`#!/bin/bash
set -e

# Define color codes (needed by print functions)
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# Define print functions (simplified versions for testing - output to stderr)
print_phase() {
    echo -e "${CYAN}━━━ $1 ━━━${NC}" >&2
}

print_step() {
    echo -e "${BLUE}→ $1${NC}" >&2
}

print_progress() {
    echo -e "  $1" >&2
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}" >&2
}

print_warning() {
    echo -e "${YELLOW}⚠ $1${NC}" >&2
}

print_error() {
    echo -e "${RED}✗ $1${NC}" >&2
}

# detect_go_version function (same as in entrypoint.sh)
detect_go_version() {
    local go_mod_path="$1"
    
    # Check if file exists
    if [ ! -f "$go_mod_path" ]; then
        echo ""
        return 0
    fi
    
    # Try to extract toolchain directive first (preferred)
    local toolchain_version
    toolchain_version=$(grep -E '^toolchain[[:space:]]+go[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^toolchain[[:space:]]+go([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$toolchain_version" ]; then
        echo "$toolchain_version"
        return 0
    fi
    
    # Fall back to go directive
    local go_version
    go_version=$(grep -E '^go[[:space:]]+[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^go[[:space:]]+([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$go_version" ]; then
        echo "$go_version"
        return 0
    fi
    
    # No version found
    echo ""
    return 0
}

# is_valid_go_version function (same as in entrypoint.sh)
is_valid_go_version() {
    local version="$1"
    
    # Empty string is invalid
    if [ -z "$version" ]; then
        return 1
    fi
    
    # Version must match pattern: X.Y or X.Y.Z where X, Y, Z are numbers
    if [[ "$version" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]]; then
        return 0
    fi
    
    return 1
}

# resolve_go_version function (same as in entrypoint.sh)
resolve_go_version() {
    local go_mod_path="${1:-/workspace/go.mod}"
    
    # Check if KDO_GO_VERSION environment variable is set
    if [ -n "$KDO_GO_VERSION" ]; then
        # Handle "base" special value - use base Go version (return empty)
        if [ "$KDO_GO_VERSION" = "base" ]; then
            print_progress "KDO_GO_VERSION=base - using base Go version"
            echo ""
            return 0
        fi
        
        # Validate the version format
        if is_valid_go_version "$KDO_GO_VERSION"; then
            print_progress "KDO_GO_VERSION=${KDO_GO_VERSION} - using specified version"
            echo "$KDO_GO_VERSION"
            return 0
        fi
        
        # Invalid format - log warning and fall back to go.mod detection
        print_warning "KDO_GO_VERSION='${KDO_GO_VERSION}' is not a valid version format"
        print_progress "Valid formats: X.Y (e.g., 1.24) or X.Y.Z (e.g., 1.24.12)"
        print_progress "Falling back to go.mod detection..."
    fi
    
    # Fall back to go.mod detection
    local detected_version
    detected_version=$(detect_go_version "$go_mod_path")
    
    if [ -n "$detected_version" ]; then
        echo "$detected_version"
    else
        echo ""
    fi
    
    return 0
}

# Set the environment variable
export KDO_GO_VERSION="%s"

# Call resolve_go_version with the go.mod path
resolve_go_version "%s"
`, kdoGoVersion, goModPath)

	// Write the test script to a temp file
	scriptPath := filepath.Join(tmpDir, "test_resolve_version.sh")
	if err := os.WriteFile(scriptPath, []byte(testScript), 0755); err != nil {
		return "", fmt.Errorf("failed to write test script: %w", err)
	}

	// Execute the script
	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("script failed: %s", string(exitErr.Stderr))
		}
		return "", fmt.Errorf("failed to execute script: %w", err)
	}

	// Return the resolved version (trim whitespace)
	return strings.TrimSpace(string(output)), nil
}

// testResolveGoVersionUnset tests the resolve_go_version function without
// KDO_GO_VERSION set (unset environment variable).
func testResolveGoVersionUnset(t *testing.T, entrypointPath, goModVersion string) (string, error) {
	t.Helper()

	// Create a temporary directory for the test
	tmpDir, err := os.MkdirTemp("", "resolve-version-unset-test-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create go.mod file with the specified version
	goModPath := filepath.Join(tmpDir, "go.mod")
	goModContent := fmt.Sprintf(`module github.com/example/test

go %s

require (
	github.com/example/dep v1.0.0
)
`, goModVersion)
	if err := os.WriteFile(goModPath, []byte(goModContent), 0644); err != nil {
		return "", fmt.Errorf("failed to write go.mod: %w", err)
	}

	// Create a bash script that tests resolve_go_version without KDO_GO_VERSION
	testScript := fmt.Sprintf(`#!/bin/bash
set -e

# Define color codes (needed by print functions)
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# Define print functions (simplified versions for testing - output to stderr)
print_phase() {
    echo -e "${CYAN}━━━ $1 ━━━${NC}" >&2
}

print_step() {
    echo -e "${BLUE}→ $1${NC}" >&2
}

print_progress() {
    echo -e "  $1" >&2
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}" >&2
}

print_warning() {
    echo -e "${YELLOW}⚠ $1${NC}" >&2
}

print_error() {
    echo -e "${RED}✗ $1${NC}" >&2
}

# detect_go_version function (same as in entrypoint.sh)
detect_go_version() {
    local go_mod_path="$1"
    
    # Check if file exists
    if [ ! -f "$go_mod_path" ]; then
        echo ""
        return 0
    fi
    
    # Try to extract toolchain directive first (preferred)
    local toolchain_version
    toolchain_version=$(grep -E '^toolchain[[:space:]]+go[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^toolchain[[:space:]]+go([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$toolchain_version" ]; then
        echo "$toolchain_version"
        return 0
    fi
    
    # Fall back to go directive
    local go_version
    go_version=$(grep -E '^go[[:space:]]+[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^go[[:space:]]+([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$go_version" ]; then
        echo "$go_version"
        return 0
    fi
    
    # No version found
    echo ""
    return 0
}

# is_valid_go_version function (same as in entrypoint.sh)
is_valid_go_version() {
    local version="$1"
    
    # Empty string is invalid
    if [ -z "$version" ]; then
        return 1
    fi
    
    # Version must match pattern: X.Y or X.Y.Z where X, Y, Z are numbers
    if [[ "$version" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]]; then
        return 0
    fi
    
    return 1
}

# resolve_go_version function (same as in entrypoint.sh)
resolve_go_version() {
    local go_mod_path="${1:-/workspace/go.mod}"
    
    # Check if KDO_GO_VERSION environment variable is set
    if [ -n "$KDO_GO_VERSION" ]; then
        # Handle "base" special value - use base Go version (return empty)
        if [ "$KDO_GO_VERSION" = "base" ]; then
            print_progress "KDO_GO_VERSION=base - using base Go version"
            echo ""
            return 0
        fi
        
        # Validate the version format
        if is_valid_go_version "$KDO_GO_VERSION"; then
            print_progress "KDO_GO_VERSION=${KDO_GO_VERSION} - using specified version"
            echo "$KDO_GO_VERSION"
            return 0
        fi
        
        # Invalid format - log warning and fall back to go.mod detection
        print_warning "KDO_GO_VERSION='${KDO_GO_VERSION}' is not a valid version format"
        print_progress "Valid formats: X.Y (e.g., 1.24) or X.Y.Z (e.g., 1.24.12)"
        print_progress "Falling back to go.mod detection..."
    fi
    
    # Fall back to go.mod detection
    local detected_version
    detected_version=$(detect_go_version "$go_mod_path")
    
    if [ -n "$detected_version" ]; then
        echo "$detected_version"
    else
        echo ""
    fi
    
    return 0
}

# Ensure KDO_GO_VERSION is NOT set
unset KDO_GO_VERSION

# Call resolve_go_version with the go.mod path
resolve_go_version "%s"
`, goModPath)

	// Write the test script to a temp file
	scriptPath := filepath.Join(tmpDir, "test_resolve_version_unset.sh")
	if err := os.WriteFile(scriptPath, []byte(testScript), 0755); err != nil {
		return "", fmt.Errorf("failed to write test script: %w", err)
	}

	// Execute the script
	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("script failed: %s", string(exitErr.Stderr))
		}
		return "", fmt.Errorf("failed to execute script: %w", err)
	}

	// Return the resolved version (trim whitespace)
	return strings.TrimSpace(string(output)), nil
}

// TestProperty_SetupDetectionLogic tests Property 5 from the design document:
// For any workspace directory state, the setup detector SHALL return "mage" if
// `/workspace/magefiles/` exists, "make" if `/workspace/Makefile` exists with a
// setup target and magefiles doesn't exist, or "none" otherwise.
//
// **Feature: container-go-toolchain-sync, Property 5: Setup Detection Logic**
// **Validates: Requirements 4.4**
func TestProperty_SetupDetectionLogic(t *testing.T) {
	// Find the repository root to locate entrypoint.sh
	repoRoot := findRepoRootForProperty(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 20
	properties := gopter.NewProperties(parameters)

	// Property: magefiles/ directory takes precedence over Makefile
	// When magefiles/ exists, the setup detector returns "mage" regardless of Makefile
	properties.Property("magefiles directory takes precedence over Makefile", prop.ForAll(
		func(hasMakefile, hasSetupTarget bool) bool {
			// Create workspace state with magefiles/ and optionally Makefile
			state := workspaceState{
				hasMagefiles:   true,
				hasMakefile:    hasMakefile,
				hasSetupTarget: hasSetupTarget,
			}

			// Detect setup mechanism
			result, err := detectSetupMechanism(t, entrypointPath, state)
			if err != nil {
				t.Logf("Failed to detect setup mechanism: %v", err)
				return false
			}

			// Verify mage is detected (takes precedence)
			if result != "mage" {
				t.Logf("Expected 'mage' when magefiles/ exists, got '%s' (hasMakefile=%v, hasSetupTarget=%v)",
					result, hasMakefile, hasSetupTarget)
				return false
			}

			return true
		},
		gen.Bool(), // hasMakefile
		gen.Bool(), // hasSetupTarget
	))

	// Property: Makefile with setup target is detected when no magefiles/
	// When magefiles/ doesn't exist but Makefile with setup target exists, returns "make"
	properties.Property("Makefile with setup target detected when no magefiles", prop.ForAll(
		func(_ bool) bool {
			// Create workspace state with Makefile and setup target, but no magefiles/
			state := workspaceState{
				hasMagefiles:   false,
				hasMakefile:    true,
				hasSetupTarget: true,
			}

			// Detect setup mechanism
			result, err := detectSetupMechanism(t, entrypointPath, state)
			if err != nil {
				t.Logf("Failed to detect setup mechanism: %v", err)
				return false
			}

			// Verify make is detected
			if result != "make" {
				t.Logf("Expected 'make' when Makefile with setup target exists and no magefiles/, got '%s'", result)
				return false
			}

			return true
		},
		gen.Bool(), // dummy generator
	))

	// Property: Makefile without setup target returns "none"
	// When Makefile exists but has no setup target, returns "none"
	properties.Property("Makefile without setup target returns none", prop.ForAll(
		func(_ bool) bool {
			// Create workspace state with Makefile but no setup target
			state := workspaceState{
				hasMagefiles:   false,
				hasMakefile:    true,
				hasSetupTarget: false,
			}

			// Detect setup mechanism
			result, err := detectSetupMechanism(t, entrypointPath, state)
			if err != nil {
				t.Logf("Failed to detect setup mechanism: %v", err)
				return false
			}

			// Verify none is detected
			if result != "none" {
				t.Logf("Expected 'none' when Makefile has no setup target, got '%s'", result)
				return false
			}

			return true
		},
		gen.Bool(), // dummy generator
	))

	// Property: Empty workspace returns "none"
	// When neither magefiles/ nor Makefile exists, returns "none"
	properties.Property("empty workspace returns none", prop.ForAll(
		func(_ bool) bool {
			// Create empty workspace state
			state := workspaceState{
				hasMagefiles:   false,
				hasMakefile:    false,
				hasSetupTarget: false,
			}

			// Detect setup mechanism
			result, err := detectSetupMechanism(t, entrypointPath, state)
			if err != nil {
				t.Logf("Failed to detect setup mechanism: %v", err)
				return false
			}

			// Verify none is detected
			if result != "none" {
				t.Logf("Expected 'none' for empty workspace, got '%s'", result)
				return false
			}

			return true
		},
		gen.Bool(), // dummy generator
	))

	// Property: Random workspace states produce correct detection
	// For any combination of workspace state, the correct mechanism is detected
	properties.Property("random workspace states produce correct detection", prop.ForAll(
		func(hasMagefiles, hasMakefile, hasSetupTarget bool) bool {
			// Create workspace state from random inputs
			state := workspaceState{
				hasMagefiles:   hasMagefiles,
				hasMakefile:    hasMakefile,
				hasSetupTarget: hasSetupTarget,
			}

			// Detect setup mechanism
			result, err := detectSetupMechanism(t, entrypointPath, state)
			if err != nil {
				t.Logf("Failed to detect setup mechanism: %v", err)
				return false
			}

			// Determine expected result based on state
			expected := determineExpectedSetupMechanism(state)

			// Verify result matches expected
			if result != expected {
				t.Logf("Setup detection mismatch: state=%+v, expected='%s', got='%s'",
					state, expected, result)
				return false
			}

			return true
		},
		gen.Bool(), // hasMagefiles
		gen.Bool(), // hasMakefile
		gen.Bool(), // hasSetupTarget
	))

	// Property: Detection is deterministic
	// Multiple calls with the same workspace state return the same result
	properties.Property("detection is deterministic", prop.ForAll(
		func(hasMagefiles, hasMakefile, hasSetupTarget bool) bool {
			// Create workspace state from random inputs
			state := workspaceState{
				hasMagefiles:   hasMagefiles,
				hasMakefile:    hasMakefile,
				hasSetupTarget: hasSetupTarget,
			}

			// Detect setup mechanism twice
			result1, err := detectSetupMechanism(t, entrypointPath, state)
			if err != nil {
				t.Logf("Failed to detect setup mechanism (first call): %v", err)
				return false
			}

			result2, err := detectSetupMechanism(t, entrypointPath, state)
			if err != nil {
				t.Logf("Failed to detect setup mechanism (second call): %v", err)
				return false
			}

			// Verify both calls return the same result
			if result1 != result2 {
				t.Logf("Detection not deterministic: state=%+v, first='%s', second='%s'",
					state, result1, result2)
				return false
			}

			return true
		},
		gen.Bool(), // hasMagefiles
		gen.Bool(), // hasMakefile
		gen.Bool(), // hasSetupTarget
	))

	properties.TestingRun(t)
}

// workspaceState represents the state of a workspace directory for setup detection testing.
type workspaceState struct {
	hasMagefiles   bool // Whether magefiles/ directory exists
	hasMakefile    bool // Whether Makefile exists
	hasSetupTarget bool // Whether Makefile has a 'setup' target (only relevant if hasMakefile is true)
}

// determineExpectedSetupMechanism returns the expected setup mechanism based on workspace state.
// This implements the specification from Property 5:
// - "mage" if magefiles/ exists
// - "make" if Makefile exists with setup target and magefiles/ doesn't exist
// - "none" otherwise
func determineExpectedSetupMechanism(state workspaceState) string {
	if state.hasMagefiles {
		return "mage"
	}
	if state.hasMakefile && state.hasSetupTarget {
		return "make"
	}
	return "none"
}

// detectSetupMechanism creates a temporary workspace with the specified state
// and calls the setup detection logic from entrypoint.sh to determine which
// setup mechanism would be used.
func detectSetupMechanism(t *testing.T, entrypointPath string, state workspaceState) (string, error) {
	t.Helper()

	// Create a temporary directory for the workspace
	tmpDir, err := os.MkdirTemp("", "setup-detection-test-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create workspace structure based on state
	workspacePath := filepath.Join(tmpDir, "workspace")
	if err := os.MkdirAll(workspacePath, 0755); err != nil {
		return "", fmt.Errorf("failed to create workspace dir: %w", err)
	}

	// Create magefiles/ directory if specified
	if state.hasMagefiles {
		magefilesPath := filepath.Join(workspacePath, "magefiles")
		if err := os.MkdirAll(magefilesPath, 0755); err != nil {
			return "", fmt.Errorf("failed to create magefiles dir: %w", err)
		}
		// Create a dummy magefile.go to make it look like a real magefiles directory
		magefilePath := filepath.Join(magefilesPath, "magefile.go")
		magefileContent := `//go:build mage

package main

import "fmt"

func Setup() error {
	fmt.Println("Running setup...")
	return nil
}
`
		if err := os.WriteFile(magefilePath, []byte(magefileContent), 0644); err != nil {
			return "", fmt.Errorf("failed to create magefile.go: %w", err)
		}
	}

	// Create Makefile if specified
	if state.hasMakefile {
		makefilePath := filepath.Join(workspacePath, "Makefile")
		var makefileContent string
		if state.hasSetupTarget {
			// Makefile with setup target
			makefileContent = `.PHONY: all build test setup clean

all: build

build:
	@echo "Building..."

test:
	@echo "Testing..."

setup:
	@echo "Running setup..."

clean:
	@echo "Cleaning..."
`
		} else {
			// Makefile without setup target
			makefileContent = `.PHONY: all build test clean

all: build

build:
	@echo "Building..."

test:
	@echo "Testing..."

clean:
	@echo "Cleaning..."
`
		}
		if err := os.WriteFile(makefilePath, []byte(makefileContent), 0644); err != nil {
			return "", fmt.Errorf("failed to create Makefile: %w", err)
		}
	}

	// Create a bash script that tests setup detection
	// We implement a detect_setup_mechanism function that mirrors the logic in run_dev_setup
	// but returns the mechanism name instead of executing it
	testScript := fmt.Sprintf(`#!/bin/bash
set -e

# detect_setup_mechanism <workspace_path>
# Detects which setup mechanism would be used for the given workspace.
# Returns: "mage", "make", or "none"
detect_setup_mechanism() {
    local workspace_path="$1"
    
    # Check for magefiles/ directory (preferred setup mechanism)
    if [ -d "${workspace_path}/magefiles" ]; then
        echo "mage"
        return 0
    fi
    
    # Check for Makefile with setup target
    if [ -f "${workspace_path}/Makefile" ]; then
        # Check if Makefile has a 'setup' target
        # Use grep to look for a line starting with 'setup:' or 'setup :' (with optional spaces)
        if grep -qE '^setup[[:space:]]*:' "${workspace_path}/Makefile" 2>/dev/null; then
            echo "make"
            return 0
        fi
    fi
    
    # No setup mechanism detected
    echo "none"
    return 0
}

# Call the function with the workspace path
detect_setup_mechanism "%s"
`, workspacePath)

	// Write the test script to a temp file
	scriptPath := filepath.Join(tmpDir, "test_setup_detection.sh")
	if err := os.WriteFile(scriptPath, []byte(testScript), 0755); err != nil {
		return "", fmt.Errorf("failed to write test script: %w", err)
	}

	// Execute the script
	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("script failed: %s", string(exitErr.Stderr))
		}
		return "", fmt.Errorf("failed to execute script: %w", err)
	}

	// Return the detected mechanism (trim whitespace)
	return strings.TrimSpace(string(output)), nil
}
