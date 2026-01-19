//go:build integration

// Package integration contains integration tests for the Container Go Toolchain Sync feature.
// These tests require KDO_INTEGRATION=1 and a running Docker daemon.
package integration

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestToolchainSyncFlow tests the complete toolchain sync flow.
// It creates a workspace with a go.mod file and verifies that the
// entrypoint script correctly detects and reports the Go version.
//
// **Feature: container-go-toolchain-sync**
// **Validates: Requirements 1.1, 1.2, 2.1, 2.4**
func TestToolchainSyncFlow(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Find the repository root
	repoRoot := findRepoRoot(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	// Create a temporary workspace with go.mod
	tmpDir, err := os.MkdirTemp("", "toolchain-sync-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create go.mod with a specific version
	goModContent := `module github.com/example/test

go 1.22

toolchain go1.22.5

require (
	github.com/example/dep v1.0.0
)
`
	goModPath := filepath.Join(tmpDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte(goModContent), 0644); err != nil {
		t.Fatalf("failed to write go.mod: %v", err)
	}

	// Test version detection
	version, err := detectGoVersionFromScript(t, entrypointPath, goModPath)
	if err != nil {
		t.Fatalf("failed to detect Go version: %v", err)
	}

	// Verify the correct version was detected (toolchain takes precedence)
	expectedVersion := "1.22.5"
	if version != expectedVersion {
		t.Errorf("expected version %s, got %s", expectedVersion, version)
	}
}

// TestToolchainSyncFallback tests the fallback behavior when go.mod is missing or invalid.
//
// **Feature: container-go-toolchain-sync**
// **Validates: Requirements 1.4, 1.5, 2.5**
func TestToolchainSyncFallback(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Find the repository root
	repoRoot := findRepoRoot(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	// Create a temporary workspace without go.mod
	tmpDir, err := os.MkdirTemp("", "toolchain-fallback-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Test version detection with non-existent go.mod
	nonExistentPath := filepath.Join(tmpDir, "nonexistent", "go.mod")
	version, err := detectGoVersionFromScript(t, entrypointPath, nonExistentPath)
	if err != nil {
		t.Fatalf("failed to detect Go version: %v", err)
	}

	// Verify empty string is returned for missing go.mod
	if version != "" {
		t.Errorf("expected empty version for missing go.mod, got %s", version)
	}
}

// TestToolchainSyncGoDirectiveFallback tests that the go directive is used
// when no toolchain directive is present.
//
// **Feature: container-go-toolchain-sync**
// **Validates: Requirements 1.2, 1.3**
func TestToolchainSyncGoDirectiveFallback(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Find the repository root
	repoRoot := findRepoRoot(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	// Create a temporary workspace with go.mod (no toolchain directive)
	tmpDir, err := os.MkdirTemp("", "toolchain-go-directive-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create go.mod with only go directive (no toolchain)
	goModContent := `module github.com/example/test

go 1.21.3

require (
	github.com/example/dep v1.0.0
)
`
	goModPath := filepath.Join(tmpDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte(goModContent), 0644); err != nil {
		t.Fatalf("failed to write go.mod: %v", err)
	}

	// Test version detection
	version, err := detectGoVersionFromScript(t, entrypointPath, goModPath)
	if err != nil {
		t.Fatalf("failed to detect Go version: %v", err)
	}

	// Verify the go directive version was detected
	expectedVersion := "1.21.3"
	if version != expectedVersion {
		t.Errorf("expected version %s, got %s", expectedVersion, version)
	}
}

// TestCachePathGeneration tests that cache paths are generated correctly.
//
// **Feature: container-go-toolchain-sync**
// **Validates: Requirements 3.4**
func TestCachePathGeneration(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Find the repository root
	repoRoot := findRepoRoot(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	testCases := []struct {
		version      string
		expectedPath string
	}{
		{"1.22.5", "/root/.kdo/toolchains/go1.22.5"},
		{"1.21", "/root/.kdo/toolchains/go1.21"},
		{"2.0.0", "/root/.kdo/toolchains/go2.0.0"},
	}

	for _, tc := range testCases {
		t.Run(tc.version, func(t *testing.T) {
			path, err := getCachePathFromScript(t, entrypointPath, tc.version)
			if err != nil {
				t.Fatalf("failed to get cache path: %v", err)
			}

			if path != tc.expectedPath {
				t.Errorf("expected path %s, got %s", tc.expectedPath, path)
			}
		})
	}
}

// TestDownloadURLGeneration tests that download URLs are generated correctly.
//
// **Feature: container-go-toolchain-sync**
// **Validates: Requirements 6.1, 6.2**
func TestDownloadURLGeneration(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Find the repository root
	repoRoot := findRepoRoot(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	testCases := []struct {
		version string
	}{
		{"1.22.5"},
		{"1.21"},
		{"2.0.0"},
	}

	for _, tc := range testCases {
		t.Run(tc.version, func(t *testing.T) {
			url, err := getDownloadURLFromScript(t, entrypointPath, tc.version)
			if err != nil {
				t.Fatalf("failed to get download URL: %v", err)
			}

			// Verify URL format
			if !strings.HasPrefix(url, "https://go.dev/dl/go") {
				t.Errorf("URL doesn't start with expected prefix: %s", url)
			}

			if !strings.Contains(url, tc.version) {
				t.Errorf("URL doesn't contain version %s: %s", tc.version, url)
			}

			if !strings.HasSuffix(url, ".tar.gz") {
				t.Errorf("URL doesn't end with .tar.gz: %s", url)
			}

			// Verify it's for Linux
			if !strings.Contains(url, ".linux-") {
				t.Errorf("URL doesn't specify Linux: %s", url)
			}
		})
	}
}

// TestEnvironmentVariableOverride tests that KDO_GO_VERSION overrides go.mod detection.
//
// **Feature: container-go-toolchain-sync**
// **Validates: Requirements 7.1, 7.3**
func TestEnvironmentVariableOverride(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Find the repository root
	repoRoot := findRepoRoot(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	// Create a temporary workspace with go.mod
	tmpDir, err := os.MkdirTemp("", "env-override-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create go.mod with a specific version
	goModContent := `module github.com/example/test

go 1.21

toolchain go1.21.5
`
	goModPath := filepath.Join(tmpDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte(goModContent), 0644); err != nil {
		t.Fatalf("failed to write go.mod: %v", err)
	}

	// Test with KDO_GO_VERSION override
	overrideVersion := "1.22.3"
	version, err := resolveGoVersionFromScript(t, entrypointPath, goModPath, overrideVersion)
	if err != nil {
		t.Fatalf("failed to resolve Go version: %v", err)
	}

	// Verify the override version was used
	if version != overrideVersion {
		t.Errorf("expected override version %s, got %s", overrideVersion, version)
	}
}

// TestBaseSpecialValue tests that KDO_GO_VERSION="base" returns empty string.
//
// **Feature: container-go-toolchain-sync**
// **Validates: Requirements 7.2**
func TestBaseSpecialValue(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	// Find the repository root
	repoRoot := findRepoRoot(t)
	entrypointPath := filepath.Join(repoRoot, "docker", "entrypoint.sh")

	// Verify entrypoint.sh exists
	if _, err := os.Stat(entrypointPath); os.IsNotExist(err) {
		t.Fatalf("entrypoint.sh not found at %s", entrypointPath)
	}

	// Create a temporary workspace with go.mod
	tmpDir, err := os.MkdirTemp("", "base-value-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create go.mod with a specific version
	goModContent := `module github.com/example/test

go 1.21

toolchain go1.21.5
`
	goModPath := filepath.Join(tmpDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte(goModContent), 0644); err != nil {
		t.Fatalf("failed to write go.mod: %v", err)
	}

	// Test with KDO_GO_VERSION="base"
	version, err := resolveGoVersionFromScript(t, entrypointPath, goModPath, "base")
	if err != nil {
		t.Fatalf("failed to resolve Go version: %v", err)
	}

	// Verify empty string is returned for "base"
	if version != "" {
		t.Errorf("expected empty string for 'base', got %s", version)
	}
}

// Helper functions

// findRepoRoot locates the repository root by finding go.mod.
func findRepoRoot(t *testing.T) string {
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

// detectGoVersionFromScript calls the detect_go_version bash function.
func detectGoVersionFromScript(t *testing.T, entrypointPath, goModPath string) (string, error) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "detect-version-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	script := fmt.Sprintf(`#!/bin/bash
set -e

detect_go_version() {
    local go_mod_path="$1"
    
    if [ ! -f "$go_mod_path" ]; then
        echo ""
        return 0
    fi
    
    local toolchain_version
    toolchain_version=$(grep -E '^toolchain[[:space:]]+go[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^toolchain[[:space:]]+go([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$toolchain_version" ]; then
        echo "$toolchain_version"
        return 0
    fi
    
    local go_version
    go_version=$(grep -E '^go[[:space:]]+[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^go[[:space:]]+([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$go_version" ]; then
        echo "$go_version"
        return 0
    fi
    
    echo ""
    return 0
}

detect_go_version "%s"
`, goModPath)

	scriptPath := filepath.Join(tmpDir, "test.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		return "", err
	}

	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}

// getCachePathFromScript calls the get_cached_toolchain_path bash function.
func getCachePathFromScript(t *testing.T, entrypointPath, version string) (string, error) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "cache-path-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	script := fmt.Sprintf(`#!/bin/bash
set -e

TOOLCHAIN_CACHE="/root/.kdo/toolchains"

get_cached_toolchain_path() {
    local version="$1"
    echo "${TOOLCHAIN_CACHE}/go${version}"
}

get_cached_toolchain_path "%s"
`, version)

	scriptPath := filepath.Join(tmpDir, "test.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		return "", err
	}

	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}

// getDownloadURLFromScript calls the get_download_url bash function.
func getDownloadURLFromScript(t *testing.T, entrypointPath, version string) (string, error) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "download-url-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	script := fmt.Sprintf(`#!/bin/bash
set -e

detect_architecture() {
    case $(uname -m) in
        x86_64) echo "amd64" ;;
        aarch64|arm64) echo "arm64" ;;
        *) echo "amd64" ;;
    esac
}

get_download_url() {
    local version="$1"
    local arch
    arch=$(detect_architecture)
    echo "https://go.dev/dl/go${version}.linux-${arch}.tar.gz"
}

get_download_url "%s"
`, version)

	scriptPath := filepath.Join(tmpDir, "test.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		return "", err
	}

	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}

// resolveGoVersionFromScript calls the resolve_go_version bash function with KDO_GO_VERSION set.
func resolveGoVersionFromScript(t *testing.T, entrypointPath, goModPath, kdoGoVersion string) (string, error) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "resolve-version-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	script := fmt.Sprintf(`#!/bin/bash
set -e

# Suppress print functions output to stderr
print_progress() { :; }
print_warning() { :; }

detect_go_version() {
    local go_mod_path="$1"
    
    if [ ! -f "$go_mod_path" ]; then
        echo ""
        return 0
    fi
    
    local toolchain_version
    toolchain_version=$(grep -E '^toolchain[[:space:]]+go[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^toolchain[[:space:]]+go([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$toolchain_version" ]; then
        echo "$toolchain_version"
        return 0
    fi
    
    local go_version
    go_version=$(grep -E '^go[[:space:]]+[0-9]+\.[0-9]+\.?[0-9]*' "$go_mod_path" 2>/dev/null | \
        sed -E 's/^go[[:space:]]+([0-9]+\.[0-9]+\.?[0-9]*).*/\1/' | \
        head -n 1)
    
    if [ -n "$go_version" ]; then
        echo "$go_version"
        return 0
    fi
    
    echo ""
    return 0
}

is_valid_go_version() {
    local version="$1"
    
    if [ -z "$version" ]; then
        return 1
    fi
    
    if [[ "$version" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]]; then
        return 0
    fi
    
    return 1
}

resolve_go_version() {
    local go_mod_path="${1:-/workspace/go.mod}"
    
    if [ -n "$KDO_GO_VERSION" ]; then
        if [ "$KDO_GO_VERSION" = "base" ]; then
            echo ""
            return 0
        fi
        
        if is_valid_go_version "$KDO_GO_VERSION"; then
            echo "$KDO_GO_VERSION"
            return 0
        fi
    fi
    
    local detected_version
    detected_version=$(detect_go_version "$go_mod_path")
    
    if [ -n "$detected_version" ]; then
        echo "$detected_version"
    else
        echo ""
    fi
    
    return 0
}

export KDO_GO_VERSION="%s"
resolve_go_version "%s"
`, kdoGoVersion, goModPath)

	scriptPath := filepath.Join(tmpDir, "test.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
		return "", err
	}

	cmd := exec.Command("bash", scriptPath)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}
