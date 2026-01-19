# Design Document

## Overview

This design specifies an automated release pipeline that unifies binary building and container image creation into a single GitHub Actions workflow. When a maintainer pushes a version tag (e.g., `v1.2.3`), the workflow automatically:

1. Validates code quality through CI (lint and test)
2. Builds multi-platform binaries using GoReleaser (5 platforms)
3. Builds multi-architecture Docker images using Docker Buildx (2 architectures)
4. Publishes binaries to GitHub Releases with changelog
5. Publishes container images to GitHub Container Registry

The design leverages existing tools (GoReleaser, Docker Buildx) and GitHub Actions features to create a maintainable, reproducible release process.

## Architecture

### Workflow Structure

```mermaid
graph TD
    A[Push Tag v*.*.*] --> B[Trigger Release Workflow]
    B --> C[CI Job: Lint & Test]
    C --> D{CI Passed?}
    D -->|No| E[Fail Workflow]
    D -->|Yes| F[Release Job: Build Binaries]
    D -->|Yes| G[Docker Job: Build Images]
    F --> H{Binaries Built?}
    G --> I{Images Built?}
    H -->|No| E
    I -->|No| E
    H -->|Yes| J[Publish to GitHub Releases]
    I -->|Yes| K[Push to GHCR]
    J --> L[Release Complete]
    K --> L
```

### Job Dependencies

The workflow consists of three jobs with dependencies:

1. **ci** - Runs lint and tests (no dependencies)
2. **release** - Builds and publishes binaries (depends on: ci)
3. **docker** - Builds and pushes container images (depends on: ci)

Jobs `release` and `docker` run in parallel after `ci` succeeds, maximizing pipeline efficiency.

## Components and Interfaces

### GitHub Actions Workflow (.github/workflows/release.yml)

**Purpose**: Orchestrates the complete release process

**Trigger**:
```yaml
on:
  push:
    tags:
      - 'v*.*.*'
```

**Jobs**:

1. **ci** - Code quality validation
   - Runs on: ubuntu-latest
   - Steps: checkout, setup Go, install Mage, run golangci-lint, run `mage ci`
   - Timeout: 15 minutes

2. **release** - Binary building and publishing
   - Runs on: ubuntu-latest
   - Depends on: ci
   - Steps: checkout, setup Go, run GoReleaser
   - Permissions: contents: write
   - Timeout: 20 minutes

3. **docker** - Container image building and publishing
   - Runs on: ubuntu-latest
   - Depends on: ci
   - Steps: checkout, setup Go, install Mage, build binary, setup Docker Buildx, login to GHCR, build and push multi-arch images
   - Permissions: contents: read, packages: write
   - Timeout: 20 minutes

### GoReleaser Configuration (.goreleaser.yml)

**Purpose**: Automates binary building, archiving, and GitHub Release creation

**Key Configuration**:

```yaml
builds:
  - id: kdo
    main: ./cmd/kdo
    binary: kdo
    env:
      - CGO_ENABLED=0
    goos: [linux, darwin, windows]
    goarch: [amd64, arm64]
    ignore:
      - goos: windows
        goarch: arm64
    ldflags:
      - -s -w
      - -X github.com/actualyze-ai/kdo/internal/version.Version={{.Version}}
      - -X github.com/actualyze-ai/kdo/internal/version.Commit={{.Commit}}
      - -X github.com/actualyze-ai/kdo/internal/version.BuildDate={{.Date}}

archives:
  - format: tar.gz
    format_overrides:
      - goos: windows
        format: zip
    files:
      - LICENSE
      - README.md
      - docs/USERGUIDE.md
      - defaults/**/*

checksum:
  name_template: "checksums.txt"
  algorithm: sha256

changelog:
  use: github
  sort: asc
  groups:
    - title: Features
      regexp: '^.*?feat(\([[:word:]]+\))??!?:.+'
      order: 0
    - title: Bug Fixes
      regexp: '^.*?fix(\([[:word:]]+\))??!?:.+'
      order: 1
    - title: Documentation
      regexp: '^.*?docs(\([[:word:]]+\))??!?:.+'
      order: 2
    - title: Other
      order: 999
  filters:
    exclude:
      - "^chore:"
      - "^ci:"
      - "^style:"
      - Merge pull request
      - Merge branch

release:
  draft: false
  prerelease: auto
```

**Platforms Built**:
- linux/amd64
- linux/arm64
- darwin/amd64
- darwin/arm64
- windows/amd64

**Archive Formats**:
- tar.gz for Linux and macOS
- zip for Windows

**Included Files**:
- Binary (kdo or kdo.exe)
- LICENSE
- README.md
- docs/USERGUIDE.md
- defaults/ directory (all OpenCode components)

### Docker Buildx Integration

**Purpose**: Builds multi-architecture container images

**Configuration**:

```yaml
- name: Set up Docker Buildx
  uses: docker/setup-buildx-action@v3

- name: Build and push multi-arch images
  env:
    TAG: ${{ github.ref_name }}
  run: |
    docker buildx build \
      --platform linux/amd64,linux/arm64 \
      -f docker/Dockerfile \
      -t ghcr.io/actualyze-ai/kdo:$TAG \
      -t ghcr.io/actualyze-ai/kdo:latest \
      --push .
```

**Platforms Built**:
- linux/amd64
- linux/arm64

**Image Tags**:
- `ghcr.io/actualyze-ai/kdo:<version>` (e.g., v1.2.3)
- `ghcr.io/actualyze-ai/kdo:latest` (only for non-pre-release versions)

**Pre-release Detection**:
```yaml
- name: Determine if pre-release
  id: prerelease
  run: |
    if [[ "${{ github.ref_name }}" =~ (alpha|beta|rc) ]]; then
      echo "is_prerelease=true" >> $GITHUB_OUTPUT
    else
      echo "is_prerelease=false" >> $GITHUB_OUTPUT
    fi

- name: Build and push
  run: |
    if [ "${{ steps.prerelease.outputs.is_prerelease }}" = "false" ]; then
      TAGS="-t ghcr.io/actualyze-ai/kdo:$TAG -t ghcr.io/actualyze-ai/kdo:latest"
    else
      TAGS="-t ghcr.io/actualyze-ai/kdo:$TAG"
    fi
    docker buildx build --platform linux/amd64,linux/arm64 -f docker/Dockerfile $TAGS --push .
```

### Version Package (internal/version/version.go)

**Purpose**: Provides version information embedded at build time

**Interface**:

```go
package version

var (
    Version   = "dev"
    Commit    = "unknown"
    BuildDate = "unknown"
)

func GetVersion() string {
    return Version
}

func GetCommit() string {
    return Commit
}

func GetBuildDate() string {
    return BuildDate
}

func GetFullVersion() string {
    return fmt.Sprintf("%s (commit: %s, built: %s)", Version, Commit, BuildDate)
}
```

**CLI Integration** (cmd/kdo/version.go):

```go
func init() {
    rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
    Use:   "version",
    Short: "Print version information",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Println(version.GetFullVersion())
    },
}
```

## Data Models

### Release Metadata

```go
type ReleaseMetadata struct {
    Version    string    // e.g., "1.2.3" (extracted from tag)
    Tag        string    // e.g., "v1.2.3" (git tag)
    Commit     string    // e.g., "abc123" (short commit hash)
    BuildDate  time.Time // Build timestamp
    IsPrerelease bool    // true if tag contains alpha/beta/rc
}
```

### Binary Artifact

```go
type BinaryArtifact struct {
    Platform     string // e.g., "linux", "darwin", "windows"
    Architecture string // e.g., "amd64", "arm64"
    Filename     string // e.g., "kdo-linux-amd64"
    ArchiveName  string // e.g., "kdo_1.2.3_linux_amd64.tar.gz"
    Checksum     string // SHA256 hash
}
```

### Container Image

```go
type ContainerImage struct {
    Registry     string   // "ghcr.io"
    Repository   string   // "actualyze-ai/kdo"
    Tags         []string // ["v1.2.3", "latest"]
    Platforms    []string // ["linux/amd64", "linux/arm64"]
    Digest       string   // Image digest (sha256:...)
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Version Information Embedded in Binaries

*For any* built binary (regardless of platform or architecture), running `kdo version` should display the version, commit hash, and build date, and all three values should be non-empty and match the release metadata.

**Validates: Requirements 2.2, 6.2, 6.5, 8.3**

### Property 2: Archive Contents Include Required Files

*For any* release archive (tar.gz or zip), extracting the archive should yield a directory containing the kdo binary, LICENSE, README.md, docs/USERGUIDE.md, and the defaults/ directory with all its contents.

**Validates: Requirements 2.4**

### Property 3: Container Images Tagged with Version

*For any* release, the container images pushed to GHCR should be tagged with the extracted version (without the 'v' prefix), and if the release is not a pre-release, should also be tagged as "latest".

**Validates: Requirements 3.2, 6.3**

### Property 4: Checksum Verification Round-Trip

*For any* binary archive in a release, downloading the archive, computing its SHA256 checksum, and comparing it to the corresponding entry in checksums.txt should result in a match.

**Validates: Requirements 8.5**

### Property 5: Version Extraction and Release Naming

*For any* version tag pushed (matching v*.*.*), the version extracted from the tag (removing the 'v' prefix) should match the GitHub Release name, and the release should be created with that exact version as its title.

**Validates: Requirements 6.1, 6.4**

### Property 6: GitHub Release Includes All Binary Archives

*For any* release, the GitHub Release should include exactly 5 binary archives (linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64) plus the checksums.txt file, for a total of 6 downloadable assets.

**Validates: Requirements 4.2**

## Error Handling

### Workflow Failure Scenarios

1. **CI Failure** (lint or test fails)
   - Workflow stops immediately
   - No binaries or containers are built
   - No artifacts are published
   - GitHub sends failure notification

2. **Binary Build Failure** (GoReleaser fails)
   - Release job fails
   - Docker job may still succeed (parallel execution)
   - No GitHub Release is created
   - No binaries are published
   - Workflow marked as failed

3. **Container Build Failure** (Docker Buildx fails)
   - Docker job fails
   - Release job may still succeed (parallel execution)
   - No container images are pushed to GHCR
   - Workflow marked as failed

4. **Authentication Failure** (GHCR login fails)
   - Docker job fails immediately
   - No container images are pushed
   - Workflow marked as failed

5. **Timeout** (workflow exceeds 30 minutes)
   - Workflow is cancelled
   - No artifacts are published
   - Workflow marked as failed

### Error Recovery

**Manual Recovery Steps**:

1. **Failed Release**:
   - Investigate failure in GitHub Actions logs
   - Fix the issue (code, configuration, or infrastructure)
   - Delete the failed tag: `git tag -d v1.2.3 && git push origin :refs/tags/v1.2.3`
   - Delete any partial GitHub Release (if created)
   - Re-push the tag: `git tag v1.2.3 && git push origin v1.2.3`

2. **Partial Success** (binaries published but containers failed):
   - Fix the Docker build issue
   - Manually run `mage docker:multiarch` with TAG environment variable
   - Verify images are pushed to GHCR

3. **Partial Success** (containers published but binaries failed):
   - Fix the GoReleaser issue
   - Manually run `goreleaser release` with appropriate flags
   - Verify GitHub Release is created with all artifacts

### Validation Checks

**Pre-flight Checks** (before building):
- Git tag matches semantic version pattern (v*.*.*) - handled by workflow trigger
- Go version matches go.mod requirement - handled by setup-go action
- All required files exist (LICENSE, README.md, etc.) - handled by GoReleaser

**Post-build Checks** (after building):
- All expected binary archives are created - handled by GoReleaser
- Checksums file is generated - handled by GoReleaser
- Container images are built for all platforms - handled by Docker Buildx
- Container images are pushed successfully - handled by Docker Buildx

## Testing Strategy

### Unit Tests

Unit tests are not applicable for this feature as it primarily involves configuration and orchestration. The correctness of the release pipeline is validated through integration tests and property-based tests.

### Property-Based Tests

Property-based tests validate the correctness properties defined above. These tests should run after a release is created (either in a test environment or as post-release validation).

**Test Framework**: Go testing with custom property test helpers

**Test Configuration**:
- Minimum 100 iterations per property test
- Each test tagged with: `Feature: automated-release-pipeline, Property N: <property text>`

**Property Test 1: Version Information Embedded**
```go
// Feature: automated-release-pipeline, Property 1: Version information embedded in binaries
func TestProperty_VersionInformationEmbedded(t *testing.T) {
    // For each platform binary in the release
    platforms := []struct{ os, arch string }{
        {"linux", "amd64"}, {"linux", "arm64"},
        {"darwin", "amd64"}, {"darwin", "arm64"},
        {"windows", "amd64"},
    }
    
    for _, p := range platforms {
        t.Run(fmt.Sprintf("%s-%s", p.os, p.arch), func(t *testing.T) {
            // Download binary for platform
            binary := downloadBinary(t, p.os, p.arch)
            
            // Run kdo version
            output := runBinary(t, binary, "version")
            
            // Verify version, commit, and build date are present and non-empty
            assert.Contains(t, output, "Version:")
            assert.Contains(t, output, "Commit:")
            assert.Contains(t, output, "Built:")
            
            // Verify values match release metadata
            metadata := getReleaseMetadata(t)
            assert.Contains(t, output, metadata.Version)
            assert.Contains(t, output, metadata.Commit)
        })
    }
}
```

**Property Test 2: Archive Contents**
```go
// Feature: automated-release-pipeline, Property 2: Archive contents include required files
func TestProperty_ArchiveContents(t *testing.T) {
    requiredFiles := []string{
        "kdo", // or kdo.exe for Windows
        "LICENSE",
        "README.md",
        "docs/USERGUIDE.md",
        "defaults/",
    }
    
    archives := listReleaseArchives(t)
    
    for _, archive := range archives {
        t.Run(archive, func(t *testing.T) {
            // Extract archive
            extractedDir := extractArchive(t, archive)
            
            // Verify all required files exist
            for _, file := range requiredFiles {
                path := filepath.Join(extractedDir, file)
                assert.FileExists(t, path)
            }
        })
    }
}
```

**Property Test 3: Container Image Tags**
```go
// Feature: automated-release-pipeline, Property 3: Container images tagged with version
func TestProperty_ContainerImageTags(t *testing.T) {
    metadata := getReleaseMetadata(t)
    
    // Verify version tag exists
    versionTag := metadata.Version // without 'v' prefix
    image := fmt.Sprintf("ghcr.io/actualyze-ai/kdo:%s", versionTag)
    assert.True(t, imageExists(t, image))
    
    // Verify latest tag exists if not pre-release
    if !metadata.IsPrerelease {
        latestImage := "ghcr.io/actualyze-ai/kdo:latest"
        assert.True(t, imageExists(t, latestImage))
    }
}
```

**Property Test 4: Checksum Verification**
```go
// Feature: automated-release-pipeline, Property 4: Checksum verification round-trip
func TestProperty_ChecksumVerification(t *testing.T) {
    // Download checksums.txt
    checksums := downloadChecksums(t)
    
    // For each archive in the release
    archives := listReleaseArchives(t)
    
    for _, archive := range archives {
        t.Run(archive, func(t *testing.T) {
            // Download archive
            data := downloadArchive(t, archive)
            
            // Compute SHA256
            hash := sha256.Sum256(data)
            computed := hex.EncodeToString(hash[:])
            
            // Compare to checksums.txt
            expected := checksums[archive]
            assert.Equal(t, expected, computed)
        })
    }
}
```

**Property Test 5: Version Extraction and Release Naming**
```go
// Feature: automated-release-pipeline, Property 5: Version extraction and release naming
func TestProperty_VersionExtractionAndReleaseNaming(t *testing.T) {
    // Get release metadata
    metadata := getReleaseMetadata(t)
    
    // Extract version from tag (remove 'v' prefix)
    expectedVersion := strings.TrimPrefix(metadata.Tag, "v")
    
    // Verify extracted version matches
    assert.Equal(t, expectedVersion, metadata.Version)
    
    // Verify GitHub Release name matches version
    release := getGitHubRelease(t, metadata.Tag)
    assert.Equal(t, metadata.Tag, release.Name)
}
```

**Property Test 6: GitHub Release Includes All Archives**
```go
// Feature: automated-release-pipeline, Property 6: GitHub release includes all binary archives
func TestProperty_GitHubReleaseIncludesAllArchives(t *testing.T) {
    expectedArchives := []string{
        "kdo_*_linux_amd64.tar.gz",
        "kdo_*_linux_arm64.tar.gz",
        "kdo_*_darwin_amd64.tar.gz",
        "kdo_*_darwin_arm64.tar.gz",
        "kdo_*_windows_amd64.zip",
        "checksums.txt",
    }
    
    // Get release assets
    release := getGitHubRelease(t, getCurrentTag())
    assets := release.Assets
    
    // Verify count
    assert.Equal(t, 6, len(assets))
    
    // Verify each expected archive exists
    for _, pattern := range expectedArchives {
        found := false
        for _, asset := range assets {
            if matched, _ := filepath.Match(pattern, asset.Name); matched {
                found = true
                break
            }
        }
        assert.True(t, found, "Expected archive matching %s not found", pattern)
    }
}
```

### Integration Tests

Integration tests validate the end-to-end release workflow in a test environment.

**Test Environment**:
- Separate test repository or branch
- Test releases with version tags like `v0.0.1-test`
- Automated cleanup of test releases

**Integration Test Scenarios**:

1. **Successful Release**
   - Push a test tag
   - Verify workflow completes successfully
   - Verify all artifacts are published
   - Verify checksums are correct
   - Verify container images are accessible

2. **Pre-release Handling**
   - Push a tag with "alpha", "beta", or "rc"
   - Verify GitHub Release is marked as pre-release
   - Verify "latest" tag is NOT applied to container images

3. **CI Failure Handling**
   - Introduce a lint error
   - Push a test tag
   - Verify workflow fails at CI stage
   - Verify no artifacts are published

4. **Binary Build Failure Handling**
   - Introduce a build error
   - Push a test tag
   - Verify workflow fails at release stage
   - Verify no GitHub Release is created

5. **Container Build Failure Handling**
   - Introduce a Docker build error
   - Push a test tag
   - Verify workflow fails at docker stage
   - Verify no container images are pushed

### Manual Testing

Manual testing validates the user experience and edge cases.

**Manual Test Cases**:

1. **Version Command**
   - Download binary for each platform
   - Run `kdo version`
   - Verify output includes version, commit, and build date

2. **Archive Extraction**
   - Download archive for each platform
   - Extract archive
   - Verify all required files are present
   - Verify binary is executable

3. **Container Image Pull**
   - Pull image by version tag: `docker pull ghcr.io/actualyze-ai/kdo:v1.2.3`
   - Pull image by latest tag: `docker pull ghcr.io/actualyze-ai/kdo:latest`
   - Run container: `docker run --rm ghcr.io/actualyze-ai/kdo:v1.2.3 version`
   - Verify version output matches release

4. **Checksum Verification**
   - Download binary archive
   - Download checksums.txt
   - Compute checksum: `sha256sum kdo_1.2.3_linux_amd64.tar.gz`
   - Compare to checksums.txt
   - Verify match

5. **Changelog Review**
   - View GitHub Release page
   - Verify changelog is present
   - Verify commits are grouped correctly
   - Verify excluded commits are not present

## Implementation Notes

### Workflow Permissions

The release workflow requires specific permissions:

```yaml
permissions:
  contents: write  # Create GitHub Releases
  packages: write  # Push to GHCR
```

### Environment Variables

The workflow uses these environment variables:

- `GITHUB_TOKEN` - Automatically provided by GitHub Actions
- `TAG` - Extracted from `github.ref_name` (e.g., "v1.2.3")

### GoReleaser Version

Use GoReleaser v2 (latest stable) for best compatibility with GitHub Actions and modern Go versions.

### Docker Buildx Setup

Docker Buildx must be set up before building multi-arch images:

```yaml
- name: Set up Docker Buildx
  uses: docker/setup-buildx-action@v3
```

### Binary Pre-build for Docker

The Docker job builds the binary first using Mage to ensure the binary is available for the Docker build:

```yaml
- name: Build Go binary
  run: mage build
```

This ensures the Dockerfile can copy the pre-built binary instead of building it inside the container.

### Changelog Customization

The changelog configuration in .goreleaser.yml can be customized to match project conventions. The current configuration groups commits by conventional commit types (feat, fix, docs) and excludes maintenance commits (chore, ci, style).

### Release Cadence

Recommended release cadence:
- **Patch releases** (bug fixes): As needed
- **Minor releases** (new features): Monthly or bi-weekly
- **Major releases** (breaking changes): Quarterly or as needed

### Version Numbering

Follow semantic versioning (semver):
- **Major** (1.0.0 → 2.0.0): Breaking changes
- **Minor** (1.0.0 → 1.1.0): New features (backward compatible)
- **Patch** (1.0.0 → 1.0.1): Bug fixes (backward compatible)

Pre-release versions:
- **Alpha** (1.0.0-alpha.1): Early testing
- **Beta** (1.0.0-beta.1): Feature complete, testing
- **RC** (1.0.0-rc.1): Release candidate

### Mage Integration

The existing Mage targets remain available for local development:

- `mage release:dry` - Test release build locally
- `mage release:check` - Validate GoReleaser configuration
- `mage release:local` - Build release artifacts locally
- `mage release:publish v1.2.3` - Create and push tag (triggers workflow)

The workflow does NOT use Mage for the release process itself, as GoReleaser provides better integration with GitHub Actions and GitHub Releases.
