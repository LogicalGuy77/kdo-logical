# Release Guide

This guide covers the complete release process for KodeOps, including creating releases, troubleshooting issues, and manual recovery procedures.

## Table of Contents

- [Overview](#overview)
- [Release Process](#release-process)
- [Version Numbering](#version-numbering)
- [Pre-Release Checklist](#pre-release-checklist)
- [Creating a Release](#creating-a-release)
- [Automated Release Pipeline](#automated-release-pipeline)
- [Verifying a Release](#verifying-a-release)
- [Troubleshooting](#troubleshooting)
- [Manual Recovery Procedures](#manual-recovery-procedures)
- [Release Artifacts](#release-artifacts)

## Overview

KodeOps uses a fully automated release pipeline that:

1. **Validates** code quality through CI (lint and tests)
2. **Builds** multi-platform binaries using GoReleaser
3. **Creates** multi-architecture Docker images using Docker Buildx
4. **Publishes** binaries to GitHub Releases and containers to GHCR
5. **Generates** changelogs from conventional commits

**Trigger**: Pushing a git tag matching `v*.*.*` (e.g., `v1.2.3`)

**Duration**: Typically 15-20 minutes for a complete release

## Release Process

### Quick Start

```bash
# 1. Validate GoReleaser configuration
mage release:check

# 2. Test release build locally (no publish)
mage release:dry

# 3. Create and push tag (triggers automated release)
mage release:publish v1.2.3
```

### Mage Release Targets

KodeOps provides four Mage targets for managing releases:

#### `mage release:check`

**Purpose**: Validates the GoReleaser configuration file (`.goreleaser.yml`)

**Usage**:
```bash
mage release:check
```

**What it does**:
- Validates `.goreleaser.yml` syntax
- Checks for configuration errors
- Verifies all required fields are present
- Reports any issues before attempting a build

**When to use**: Before creating a release to ensure configuration is valid

**Requirements**: GoReleaser must be installed (`mage setup`)

#### `mage release:dry`

**Purpose**: Performs a dry-run release build locally without publishing

**Usage**:
```bash
mage release:dry
```

**What it does**:
- Builds binaries for all platforms (Linux, macOS, Windows)
- Creates archives (tar.gz for Linux/macOS, zip for Windows)
- Generates checksums.txt
- Creates changelog from git commits
- Outputs everything to `dist/` directory (gitignored)
- **Does NOT** publish to GitHub or push containers

**When to use**: To test the complete release process locally before publishing

**Requirements**: GoReleaser must be installed (`mage setup`)

**Note**: Uses snapshot mode, so version will be `0.0.1-next` or similar

#### `mage release:local`

**Purpose**: Builds release artifacts locally without publishing to GitHub

**Usage**:
```bash
mage release:local
```

**What it does**:
- Builds binaries for all platforms
- Creates archives with proper version from git tag
- Generates checksums.txt
- Creates changelog
- Outputs to `dist/` directory
- **Does NOT** publish to GitHub or push containers

**When to use**: To build release artifacts locally for testing or manual distribution

**Requirements**: 
- GoReleaser must be installed (`mage setup`)
- A git tag must exist (e.g., `v1.2.3`)

**Note**: Requires a real git tag, unlike `release:dry` which uses snapshot mode

#### `mage release:publish <version>`

**Purpose**: Creates a git tag and pushes it to trigger the GitHub Actions release workflow

**Usage**:
```bash
# With or without 'v' prefix (both work)
mage release:publish v1.2.3
mage release:publish 1.2.3
```

**What it does**:
1. Validates version format
2. Creates an annotated git tag (e.g., `v1.2.3`)
3. Pushes the tag to GitHub origin
4. Triggers `.github/workflows/release.yml` workflow
5. Displays helpful information about monitoring the release

**What it does NOT do**:
- Does NOT build binaries locally
- Does NOT publish artifacts directly
- Does NOT push container images

**The GitHub Actions workflow then**:
- Runs CI checks (lint and test)
- Builds multi-platform binaries using GoReleaser
- Builds multi-arch Docker images using Docker Buildx
- Publishes binaries to GitHub Releases
- Pushes Docker images to GitHub Container Registry

**When to use**: To create and publish an official release

**Requirements**: 
- Git repository must be clean (no uncommitted changes)
- Must be on `main` branch (recommended)
- Must have push access to the repository

**Monitoring**: After running, monitor the workflow at:
- https://github.com/actualyze-ai/kdo/actions/workflows/release.yml

### Detailed Steps

#### 1. Prepare for Release

```bash
# Ensure you're on main branch
git checkout main
git pull origin main

# Verify all tests pass
mage ci

# Validate GoReleaser configuration
mage release:check
```

#### 2. Test Release Locally

```bash
# Dry-run release build (no publish)
mage release:dry

# This will:
# - Build binaries for all platforms
# - Create archives
# - Generate checksums
# - Create changelog
# - Output to dist/ directory (gitignored)
```

#### 3. Create Release Tag

```bash
# Option 1: Use Mage helper (recommended)
mage release:publish v1.2.3

# Option 2: Manual tag creation
git tag -a v1.2.3 -m "Release v1.2.3"
git push origin v1.2.3
```

#### 4. Monitor Release

```bash
# Watch GitHub Actions workflow
# https://github.com/actualyze-ai/kdo/actions

# Or use GitHub CLI
gh run watch
```

#### 5. Verify Release

See [Verifying a Release](#verifying-a-release) section below.

## Version Numbering

KodeOps follows [Semantic Versioning 2.0.0](https://semver.org/):

### Format: MAJOR.MINOR.PATCH

- **MAJOR** (1.0.0 → 2.0.0): Breaking changes
  - Removed features
  - Changed CLI flags or behavior
  - Incompatible API changes
  - Dropped Go version support

- **MINOR** (1.0.0 → 1.1.0): New features (backward compatible)
  - New commands or flags
  - New functionality
  - New environment variables
  - Deprecations (not removals)

- **PATCH** (1.0.0 → 1.0.1): Bug fixes (backward compatible)
  - Bug fixes
  - Security patches
  - Documentation fixes
  - Performance improvements

### Pre-Release Versions

- **Alpha** (`v1.0.0-alpha.1`): Early testing, unstable
- **Beta** (`v1.0.0-beta.1`): Feature complete, testing
- **RC** (`v1.0.0-rc.1`): Release candidate, final testing

**Pre-release behavior:**
- GitHub Release marked as "pre-release"
- Container images tagged with version only (no `latest` tag)

## Pre-Release Checklist

Before creating a release, ensure:

- [ ] All tests pass locally (`mage ci`)
- [ ] All PRs for the release are merged
- [ ] CHANGELOG.md is up-to-date (if manually maintained)
- [ ] Version number follows semantic versioning
- [ ] Breaking changes are documented
- [ ] GoReleaser configuration is valid (`mage release:check`)
- [ ] Local dry-run succeeds (`mage release:dry`)
- [ ] You're on the `main` branch
- [ ] Your local branch is up-to-date with origin

## Creating a Release

### Using Mage (Recommended)

```bash
# Create and push tag in one command
mage release:publish v1.2.3
```

This command:
1. Validates the version format
2. Creates an annotated git tag
3. Pushes the tag to origin
4. Triggers the GitHub Actions release workflow

### Manual Tag Creation

```bash
# Create annotated tag
git tag -a v1.2.3 -m "Release v1.2.3"

# Push tag to trigger release
git push origin v1.2.3
```

**Important**: Always use annotated tags (`-a` flag), not lightweight tags.

## Automated Release Pipeline

### Workflow Overview

The release workflow (`.github/workflows/release.yml`) consists of three jobs:

```mermaid
graph TD
    A[Push Tag v*.*.*] --> B[CI Job]
    B --> C{CI Passed?}
    C -->|No| D[Fail - No Artifacts Published]
    C -->|Yes| E[Release Job]
    C -->|Yes| F[Docker Job]
    E --> G[Publish Binaries to GitHub Releases]
    F --> H[Push Images to GHCR]
    G --> I[Release Complete]
    H --> I
```

### Job Details

#### 1. CI Job (15 minutes timeout)

**Purpose**: Validate code quality before building artifacts

**Steps**:
- Checkout code
- Setup Go (version from go.mod)
- Install Mage
- Run golangci-lint
- Run `mage ci` (lint + test + build)

**On Failure**: Workflow stops, no artifacts published

#### 2. Release Job (20 minutes timeout)

**Purpose**: Build and publish multi-platform binaries

**Steps**:
- Checkout code with full git history
- Setup Go
- Run GoReleaser with GitHub token

**Outputs**:
- 5 binary archives (Linux amd64/arm64, macOS amd64/arm64, Windows amd64)
- checksums.txt with SHA256 hashes
- Auto-generated changelog
- GitHub Release

**On Failure**: No GitHub Release created, no binaries published

#### 3. Docker Job (20 minutes timeout)

**Purpose**: Build and push multi-architecture container images

**Steps**:
- Checkout code
- Setup Go
- Install Mage
- Build binary (`mage build:binary`)
- Setup Docker Buildx
- Login to GHCR
- Detect pre-release status
- Build and push multi-arch images

**Outputs**:
- Container images for linux/amd64 and linux/arm64
- Tagged with version (e.g., `ghcr.io/actualyze-ai/kdo:v1.2.3`)
- Tagged with `latest` (only for non-pre-release versions)

**On Failure**: No container images pushed to GHCR

### Parallel Execution

The `release` and `docker` jobs run in parallel after `ci` succeeds, reducing total pipeline time.

## Verifying a Release

### 1. Check GitHub Release

```bash
# View release on GitHub
gh release view v1.2.3

# Or visit:
# https://github.com/actualyze-ai/kdo/releases/tag/v1.2.3
```

**Verify**:
- [ ] Release exists and is published
- [ ] Changelog is present and accurate
- [ ] 6 assets are attached (5 archives + checksums.txt)
- [ ] Pre-release flag is correct

### 2. Verify Binary Archives

```bash
# Download and verify checksums
gh release download v1.2.3 -p "checksums.txt"
gh release download v1.2.3 -p "kdo_*_linux_amd64.tar.gz"

# Verify checksum
sha256sum -c checksums.txt --ignore-missing
```

**Expected archives**:
- `kdo_1.2.3_linux_amd64.tar.gz`
- `kdo_1.2.3_linux_arm64.tar.gz`
- `kdo_1.2.3_darwin_amd64.tar.gz`
- `kdo_1.2.3_darwin_arm64.tar.gz`
- `kdo_1.2.3_windows_amd64.zip`

### 3. Test Binary

```bash
# Extract archive
tar -xzf kdo_1.2.3_linux_amd64.tar.gz

# Run version command
./kdo version

# Expected output:
# Version: 1.2.3
# Commit: abc123...
# Built: 2025-01-14T12:34:56Z
```

**Verify**:
- [ ] Version matches release tag
- [ ] Commit hash is present
- [ ] Build date is recent

### 4. Verify Container Images

```bash
# Pull image by version tag
docker pull ghcr.io/actualyze-ai/kdo:v1.2.3

# Pull latest tag (non-pre-release only)
docker pull ghcr.io/actualyze-ai/kdo:latest

# Run version command
docker run --rm ghcr.io/actualyze-ai/kdo:v1.2.3 version
```

**Testing Pre-Release Containers with kdo CLI:**

```bash
# Option 1: Environment variable
export KDO_IMAGE_TAG=v0.1.0-alpha.3
kdo start

# Option 2: Command-line flag
kdo start --image-tag v0.1.0-alpha.3

# Option 3: Configuration file
kdo config set image-tag v0.1.0-alpha.3
kdo start
```

**Verify**:
- [ ] Image pulls successfully
- [ ] Version command works
- [ ] Version matches release tag
- [ ] `latest` tag exists (for non-pre-release)

### 5. Verify Archive Contents

```bash
# Extract and list contents
tar -tzf kdo_1.2.3_linux_amd64.tar.gz

# Expected files:
# kdo (or kdo.exe for Windows)
# LICENSE
# README.md
# docs/USERGUIDE.md
# defaults/ (directory with all contents)
```

## Troubleshooting

### Common Issues

#### Issue: CI Job Fails

**Symptoms**:
- Workflow stops at CI job
- Lint or test failures reported
- No artifacts published

**Diagnosis**:
```bash
# Run CI locally
mage ci

# Check specific failures
mage lint
mage test:unit
```

**Solution**:
1. Fix lint or test failures locally
2. Commit and push fixes
3. Delete failed tag: `git tag -d v1.2.3 && git push origin :refs/tags/v1.2.3`
4. Re-create tag after fixes are merged

#### Issue: Release Job Fails

**Symptoms**:
- CI passes but release job fails
- GoReleaser errors in logs
- No GitHub Release created

**Diagnosis**:
```bash
# Validate GoReleaser config
mage release:check

# Test release locally
mage release:dry
```

**Common Causes**:
- Invalid `.goreleaser.yml` configuration
- Missing or incorrect ldflags
- Build errors for specific platforms
- GitHub token permission issues

**Solution**:
1. Fix GoReleaser configuration
2. Test with `mage release:dry`
3. Delete failed tag and re-create after fix

#### Issue: Docker Job Fails

**Symptoms**:
- CI and release jobs pass
- Docker job fails
- No container images in GHCR

**Diagnosis**:
```bash
# Test Docker build locally
mage docker:build

# Test multi-arch build
mage docker:multiarch
```

**Common Causes**:
- Docker build errors
- GHCR authentication issues
- Buildx configuration problems
- Missing binary in build context

**Solution**:
1. Fix Dockerfile or build process
2. Test locally with `mage docker:build`
3. Container images can be built manually (see recovery procedures)

#### Issue: Partial Success (Binaries Published, Containers Failed)

**Symptoms**:
- GitHub Release exists with binaries
- Container images missing from GHCR
- Docker job failed

**Solution**:
See [Manual Container Build](#manual-container-build) in recovery procedures.

#### Issue: Partial Success (Containers Published, Binaries Failed)

**Symptoms**:
- Container images in GHCR
- No GitHub Release
- Release job failed

**Solution**:
See [Manual Binary Release](#manual-binary-release) in recovery procedures.

#### Issue: Wrong Version in Binaries

**Symptoms**:
- Binary reports incorrect version
- Version shows "dev" or wrong number

**Diagnosis**:
```bash
# Check ldflags in .goreleaser.yml
# Verify version extraction from tag
```

**Solution**:
1. Fix ldflags configuration in `.goreleaser.yml`
2. Delete release and tag
3. Re-create release with corrected configuration

#### Issue: Checksums Don't Match

**Symptoms**:
- Downloaded archive fails checksum verification
- SHA256 mismatch

**Diagnosis**:
```bash
# Download archive and checksums
gh release download v1.2.3

# Verify manually
sha256sum kdo_1.2.3_linux_amd64.tar.gz
grep linux_amd64 checksums.txt
```

**Solution**:
- If checksums.txt is wrong: Delete release, fix GoReleaser config, re-release
- If archive is corrupted: Re-download from GitHub
- If persistent: Check for network issues or GitHub CDN problems

#### Issue: Pre-Release Flag Incorrect

**Symptoms**:
- Stable release marked as pre-release
- Pre-release not marked correctly

**Diagnosis**:
```bash
# Check tag name
git tag -l "v1.2.3"

# Check GoReleaser config
grep "prerelease:" .goreleaser.yml
```

**Solution**:
1. Verify tag name follows convention (alpha/beta/rc for pre-releases)
2. Check GoReleaser `prerelease: auto` configuration
3. Manually edit GitHub Release if needed

### Debugging Workflow Failures

#### View Workflow Logs

```bash
# List recent workflow runs
gh run list --workflow=release.yml

# View specific run
gh run view <run-id>

# Download logs
gh run download <run-id>
```

#### Check Job Status

```bash
# Watch workflow in real-time
gh run watch

# View specific job logs
gh run view <run-id> --job=<job-id>
```

#### Common Error Messages

**"GoReleaser failed: invalid config"**
- Run `mage release:check` locally
- Fix `.goreleaser.yml` syntax or configuration

**"Docker build failed: no such file"**
- Ensure binary is built before Docker build
- Check Dockerfile COPY paths

**"Authentication failed: GHCR"**
- Verify workflow has `packages: write` permission
- Check GitHub token is valid

**"Tag already exists"**
- Delete existing tag: `git push origin :refs/tags/v1.2.3`
- Re-create with correct version

## Manual Recovery Procedures

### Manual Binary Release

If the release job fails but you need to publish binaries manually:

```bash
# 1. Ensure you're on the correct commit
git checkout v1.2.3

# 2. Set GitHub token
export GITHUB_TOKEN="ghp_xxxxx"

# 3. Run GoReleaser manually
goreleaser release --clean

# This will:
# - Build all binaries
# - Create archives
# - Generate checksums
# - Create GitHub Release
# - Upload all artifacts
```

**Verify**:
```bash
gh release view v1.2.3
```

### Manual Container Build

If the docker job fails but you need to publish containers manually:

```bash
# 1. Checkout the release tag
git checkout v1.2.3

# 2. Build the binary
mage build:binary

# 3. Login to GHCR
echo $GITHUB_TOKEN | docker login ghcr.io -u USERNAME --password-stdin

# 4. Build and push multi-arch images
export TAG=v1.2.3
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -f docker/Dockerfile \
  -t ghcr.io/actualyze-ai/kdo:$TAG \
  -t ghcr.io/actualyze-ai/kdo:latest \
  --push .
```

**For pre-releases** (omit `latest` tag):
```bash
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -f docker/Dockerfile \
  -t ghcr.io/actualyze-ai/kdo:$TAG \
  --push .
```

**Verify**:
```bash
docker pull ghcr.io/actualyze-ai/kdo:v1.2.3
docker run --rm ghcr.io/actualyze-ai/kdo:v1.2.3 version
```

### Deleting a Failed Release

If a release is partially published and needs to be deleted:

```bash
# 1. Delete GitHub Release
gh release delete v1.2.3 --yes

# 2. Delete git tag locally
git tag -d v1.2.3

# 3. Delete git tag remotely
git push origin :refs/tags/v1.2.3

# 4. Delete container images (if published)
# This requires GitHub web UI or API:
# https://github.com/actualyze-ai/kdo/pkgs/container/kdo
# Click on the version and delete
```

### Fixing a Released Version

If a release has critical bugs and needs immediate fix:

**Option 1: Patch Release (Recommended)**
```bash
# 1. Fix the bug on main
git checkout main
# ... make fixes ...
git commit -m "fix: critical bug in feature X"

# 2. Create patch release
mage release:publish v1.2.4
```

**Option 2: Yank Release (Rare)**
```bash
# 1. Mark release as pre-release (discourages downloads)
gh release edit v1.2.3 --prerelease

# 2. Add warning to release notes
gh release edit v1.2.3 --notes "⚠️ This release has been yanked due to critical bug. Use v1.2.4 instead."

# 3. Create fixed release
mage release:publish v1.2.4
```

### Re-Running Failed Workflow

If workflow fails due to transient issues (network, GitHub API):

```bash
# 1. Re-run failed jobs only
gh run rerun <run-id> --failed

# 2. Re-run entire workflow
gh run rerun <run-id>
```

**Note**: This only works if the tag still exists and points to the same commit.

## Release Artifacts

### Binary Archives

**Platforms**:
- Linux: amd64, arm64 (tar.gz)
- macOS: amd64, arm64 (tar.gz)
- Windows: amd64 (zip)

**Archive Contents**:
- `kdo` binary (or `kdo.exe` for Windows)
- `LICENSE` - Apache 2.0 license
- `README.md` - Project overview
- `docs/USERGUIDE.md` - User guide
- `defaults/` - OpenCode components (agents, commands, skills, templates)

**Naming Convention**:
```
kdo_<version>_<os>_<arch>.<format>

Examples:
- kdo_1.2.3_linux_amd64.tar.gz
- kdo_1.2.3_darwin_arm64.tar.gz
- kdo_1.2.3_windows_amd64.zip
```

### Checksums

**File**: `checksums.txt`

**Format**: SHA256 hashes for all archives
```
abc123...  kdo_1.2.3_linux_amd64.tar.gz
def456...  kdo_1.2.3_linux_arm64.tar.gz
...
```

**Verification**:
```bash
sha256sum -c checksums.txt
```

### Container Images

**Registry**: GitHub Container Registry (ghcr.io)

**Repository**: `ghcr.io/actualyze-ai/kdo`

**Tags**:
- Version tag: `v1.2.3` (always created)
- Latest tag: `latest` (only for non-pre-release versions)

**Platforms**:
- linux/amd64
- linux/arm64

**Image Contents**:
- Ubuntu 24.04 base
- Go 1.23.4 (placeholder until 1.24 release)
- Node.js 22.x
- Pre-installed MCP servers (GitHub, Memory, Context7, etc.)
- KodeOps binary and defaults

### GitHub Release

**URL**: `https://github.com/actualyze-ai/kdo/releases/tag/v1.2.3`

**Contents**:
- Release title (version number)
- Auto-generated changelog
- 6 downloadable assets (5 archives + checksums.txt)
- Pre-release flag (for alpha/beta/rc versions)

**Changelog Format**:
```markdown
## Features
- feat(scope): description

## Bug Fixes
- fix(scope): description

## Documentation
- docs(scope): description

## Other
- Other changes
```

## Best Practices

### Before Releasing

1. **Test thoroughly** - Run full CI pipeline locally
2. **Review changes** - Ensure all intended changes are included
3. **Update docs** - Keep documentation in sync with changes
4. **Check breaking changes** - Document any breaking changes clearly
5. **Validate version** - Ensure version number follows semver

### During Release

1. **Monitor workflow** - Watch GitHub Actions for failures
2. **Be available** - Be ready to respond to issues
3. **Don't force-push** - Never force-push to main during release

### After Release

1. **Verify artifacts** - Test binaries and containers
2. **Announce release** - Update community channels
3. **Monitor issues** - Watch for bug reports
4. **Update milestones** - Close completed milestones

### Release Cadence

**Recommended**:
- **Patch releases**: As needed for critical bugs
- **Minor releases**: Every 2-4 weeks for new features
- **Major releases**: Every 3-6 months for breaking changes

**Pre-releases**:
- **Alpha**: Weekly during development
- **Beta**: 1-2 weeks before minor/major release
- **RC**: 1 week before minor/major release

## Additional Resources

- [Semantic Versioning](https://semver.org/)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [GoReleaser Documentation](https://goreleaser.com/)
- [Docker Buildx Documentation](https://docs.docker.com/buildx/)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)

## End-to-End Validation

Before creating a production release, you can validate the complete release pipeline using the end-to-end validation suite.

### Quick Validation

```bash
# Run automated validation using Mage
mage release:e2e

# Or with custom test tag
TEST_TAG=v0.0.2-test mage release:e2e
```

This will:
1. Create a test release tag (`v0.0.1-test`)
2. Monitor workflow execution
3. Verify all artifacts are published correctly
4. Test downloading and running binaries
5. Test pulling and running container images
6. Verify checksums
7. Clean up test release

**Duration**: 15-30 minutes

### Detailed Validation Guide

For comprehensive validation instructions, see:
- [E2E Validation Guide](../test/integration/E2E_VALIDATION.md)

### When to Run Validation

Run end-to-end validation:
- **Before major releases** - Ensure pipeline works correctly
- **After workflow changes** - Verify changes don't break pipeline
- **After infrastructure changes** - Confirm GitHub Actions or GHCR still work
- **Weekly** - Catch regressions early (can be automated)

## Getting Help

If you encounter issues not covered in this guide:

1. **Check existing issues**: [GitHub Issues](https://github.com/actualyze-ai/kdo/issues)
2. **Ask in discussions**: [GitHub Discussions](https://github.com/actualyze-ai/kdo/discussions)
3. **Join Discord**: [KodeOps Community](https://discord.gg/kodeops)
4. **Contact maintainers**: [davidlapsleyio@gmail.com](mailto:davidlapsleyio@gmail.com)

---

**Last Updated**: January 2025  
**Maintainers**: KodeOps Team
