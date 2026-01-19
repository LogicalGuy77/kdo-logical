# Release Validation Test Infrastructure

This package provides helper functions for property-based testing of the automated release pipeline.

## Overview

The test infrastructure supports validation of:
- Binary artifacts across multiple platforms
- Archive contents and structure
- Container images and multi-arch support
- Checksum verification
- Version information embedding

## Helper Functions

### Artifact Download

```go
// Download a release artifact from a URL
err := DownloadArtifact(t, url, destPath)
```

### Archive Extraction

```go
// Extract tar.gz archive
err := ExtractTarGz(t, archivePath, destDir)

// Extract zip archive
err := ExtractZip(t, archivePath, destDir)

// Auto-detect format and extract
err := ExtractArchive(t, archivePath, destDir)
```

### Binary Execution

```go
// Run a binary and capture output
output, err := RunBinary(t, binaryPath, "version")
```

### Checksum Verification

```go
// Compute SHA256 checksum of a file
checksum, err := ComputeSHA256(t, filePath)

// Parse checksums.txt file
checksums, err := ParseChecksums(t, checksumsPath)
```

### Container Image Testing

```go
// Check if image exists
exists := ImageExists(t, "ghcr.io/actualyze-ai/kdo:v1.2.3")

// Pull an image
err := PullImage(t, imageName)

// Run a container
output, err := RunContainer(t, imageName, "version")

// Get supported platforms
platforms, err := GetImagePlatforms(t, imageName)
```

### Test Utilities

```go
// Create temporary directory (auto-cleaned up)
tempDir := CreateTempDir(t)
```

## Usage in Property Tests

These helpers are designed to be used in property-based tests that validate release artifacts:

```go
//go:build integration

package release

import (
    "testing"
    "github.com/leanovate/gopter"
    "github.com/leanovate/gopter/gen"
    "github.com/leanovate/gopter/prop"
)

func TestProperty_VersionInformationEmbedded(t *testing.T) {
    properties := gopter.NewProperties(nil)
    
    properties.Property("all binaries contain version info", prop.ForAll(
        func(platform string, arch string) bool {
            // Download binary
            artifact := downloadBinaryArtifact(t, platform, arch)
            
            // Extract archive
            tempDir := CreateTempDir(t)
            ExtractArchive(t, artifact, tempDir)
            
            // Run binary
            output, err := RunBinary(t, filepath.Join(tempDir, "kdo"), "version")
            if err != nil {
                return false
            }
            
            // Verify version info present
            return strings.Contains(output, "Version:") &&
                   strings.Contains(output, "Commit:") &&
                   strings.Contains(output, "Built:")
        },
        gen.OneConstOf("linux", "darwin", "windows"),
        gen.OneConstOf("amd64", "arm64"),
    ))
    
    properties.TestingRun(t)
}
```

## Build Tags

All tests in this package require the `integration` build tag:

```bash
# Run integration tests
go test -tags=integration ./test/release/...

# Or using Mage
mage test:integration
```

## Property-Based Tests

### TestProperty_VersionInformationEmbedded

**Feature**: automated-release-pipeline, Property 1  
**Validates**: Requirements 2.2, 6.2, 6.5, 8.3

Tests that all platform binaries contain version, commit, and build date information that matches release metadata.

**Environment Variables Required**:
- `RELEASE_TEST_TAG` - Release tag (e.g., "v1.0.0")
- `RELEASE_TEST_ARTIFACTS_DIR` - Directory containing release archives
- `RELEASE_TEST_COMMIT` - Commit hash for the release
- `RELEASE_TEST_BUILD_DATE` - Build date (optional)

**Usage**:
```bash
export RELEASE_TEST_TAG="v1.0.0"
export RELEASE_TEST_ARTIFACTS_DIR="/tmp/release-artifacts"
export RELEASE_TEST_COMMIT="abc123def456"
go test -v -tags=integration ./test/release/... -run TestProperty_VersionInformationEmbedded
```

### TestProperty_VersionInformationNonEmpty

**Feature**: automated-release-pipeline, Property 1  
**Validates**: Requirements 2.2, 6.2, 6.5, 8.3

Tests that version command output is never empty and always contains required fields (version, commit, build date).

Runs against locally built binary at `../../bin/kdo` (run `mage build:binary` first).

### TestProperty_VersionFormatConsistency

**Feature**: automated-release-pipeline, Property 1  
**Validates**: Requirements 6.5

Tests that version command output is deterministic and produces consistent results across multiple invocations.

Runs against locally built binary at `../../bin/kdo` (run `mage build:binary` first).

**Running Property Tests**:
```bash
# Run all property tests
go test -v -tags=integration ./test/release/... -run TestProperty

# Run specific property test
go test -v -tags=integration ./test/release/... -run TestProperty_VersionInformationNonEmpty
```

Each property test runs 100 iterations by default to ensure comprehensive coverage.

## Requirements

- Go 1.21+
- Docker (for container image tests)
- Internet connection (for downloading release artifacts)

## Test Data

Test artifacts should be downloaded from actual GitHub releases or test releases. The helpers support:

- **Binary formats**: tar.gz (Linux/macOS), zip (Windows)
- **Container registries**: GHCR, Docker Hub
- **Checksum formats**: SHA256 checksums.txt

## Error Handling

All helper functions:
- Use `t.Helper()` to provide accurate error locations
- Return descriptive errors with context
- Clean up resources automatically via `t.Cleanup()`

## Integration Tests

### TestSuccessfulRelease

**Feature**: automated-release-pipeline  
**Validates**: Requirements 1.3, 4.2, 4.3

End-to-end integration test that validates the complete release workflow:

1. Creates and pushes a test tag (`v0.0.1-test`)
2. Waits for GitHub Actions workflow to complete
3. Verifies all artifacts are published to GitHub Release
4. Verifies checksums are correct
5. Verifies container images are accessible
6. Cleans up test release

**Prerequisites**:
- `GITHUB_TOKEN` environment variable set (with repo and packages:write permissions)
- `gh` CLI installed and authenticated
- Docker installed (for container verification)
- Git repository with push access

**Usage**:
```bash
export GITHUB_TOKEN="ghp_xxxxxxxxxxxx"
export KDO_INTEGRATION=1
go test -v -tags=integration ./test/integration/... -run TestSuccessfulRelease -timeout 30m
```

**Note**: This test takes 15-20 minutes to complete as it waits for the actual GitHub Actions workflow to finish.

**Cleanup**: The test automatically cleans up the test release and tags, even if the test fails.

## Future Enhancements

Potential improvements for this infrastructure:

1. Mock GitHub API for testing without real releases
2. Local test artifact generation
3. Parallel artifact download and validation
4. Caching of downloaded artifacts
5. Support for additional archive formats
6. Enhanced container platform detection
