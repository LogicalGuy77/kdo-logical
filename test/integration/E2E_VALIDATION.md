# End-to-End Release Validation Guide

This guide explains how to perform a complete end-to-end validation of the KDO automated release pipeline.

## Overview

The end-to-end validation tests the complete release workflow from tag creation to artifact verification:

1. **Tag Creation** - Creates and pushes a test tag (`v0.0.1-test`)
2. **Workflow Monitoring** - Monitors GitHub Actions workflow execution
3. **Job Verification** - Verifies all jobs (CI, release, docker) complete successfully
4. **Artifact Verification** - Verifies all release artifacts are published correctly
5. **Binary Testing** - Downloads and executes binaries to verify functionality
6. **Container Testing** - Pulls and runs container images to verify functionality
7. **Checksum Verification** - Verifies SHA256 checksums for all archives
8. **Cleanup** - Removes test release and tag

## Prerequisites

Before running the validation, ensure you have:

- [x] Git installed and configured
- [x] GitHub CLI (`gh`) installed and authenticated
- [x] Docker installed and running
- [x] `sha256sum` utility available (standard on Linux/macOS)
- [x] Push access to the repository
- [x] Clean working directory (no uncommitted changes)

### Installing Prerequisites

#### GitHub CLI

```bash
# macOS
brew install gh

# Linux (Debian/Ubuntu)
curl -fsSL https://cli.github.com/packages/githubcli-archive-keyring.gpg | sudo dd of=/usr/share/keyrings/githubcli-archive-keyring.gpg
echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/githubcli-archive-keyring.gpg] https://cli.github.com/packages stable main" | sudo tee /etc/apt/sources.list.d/github-cli.list > /dev/null
sudo apt update
sudo apt install gh

# Authenticate
gh auth login
```

#### Docker

```bash
# macOS
brew install --cask docker

# Linux (Debian/Ubuntu)
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER
```

## Running the Validation

### Option 1: Mage Target (Recommended)

The Mage target provides a user-friendly interface with progress indicators:

```bash
# Run from repository root
mage release:e2e

# Or with custom test tag
TEST_TAG=v0.0.2-test mage release:e2e
```

**Features**:
- Automatic prerequisite checking
- Real-time progress updates
- Automatic cleanup on completion
- Detailed error messages
- Cross-platform support (macOS/Linux)

**Expected Duration**: 15-30 minutes

**Output Example**:
```
=== KDO Release Pipeline E2E Validation ===

Checking prerequisites...
✓ All prerequisites met

Cleaning up any existing test release...
✓ Cleanup complete

Creating test tag: v0.0.1-test
✓ Tag created and pushed

Monitoring workflow execution...
This may take up to 30 minutes...

View workflow at: https://github.com/actualyze-ai/kdo/actions/workflows/release.yml

Workflow still running... (elapsed: 5m)
✓ Workflow completed successfully

Verifying GitHub Release...
✓ Asset found: kdo_0.0.1-test_linux_amd64.tar.gz
✓ Asset found: kdo_0.0.1-test_linux_arm64.tar.gz
✓ Asset found: kdo_0.0.1-test_darwin_amd64.tar.gz
✓ Asset found: kdo_0.0.1-test_darwin_arm64.tar.gz
✓ Asset found: kdo_0.0.1-test_windows_amd64.zip
✓ Asset found: checksums.txt

Testing binary download and execution...
Version output: Version: 0.0.1-test, Commit: abc123, Built: 2025-01-14T12:34:56Z
✓ Binary version verified

Verifying container images...
✓ Container image pulled successfully
Container version output: Version: 0.0.1-test, Commit: abc123, Built: 2025-01-14T12:34:56Z
✓ Container version verified

Verifying checksums...
✓ Checksums verified

=== All validations passed! ===

Cleaning up test release...
⚠ Note: Container images in GHCR must be deleted manually
Visit: https://github.com/actualyze-ai/kdo/pkgs/container/kdo

✓ End-to-end validation completed successfully!
```

### Option 2: Go Integration Test

The Go integration test provides programmatic validation with detailed test output:

```bash
# Run from repository root
go test -v -tags=integration ./test/integration -run TestEndToEndRelease -timeout 45m
```

**Features**:
- Detailed test assertions
- Structured test output
- Integration with Go testing framework
- Automatic cleanup with defer
- Comprehensive error reporting

**Expected Duration**: 15-30 minutes

**Output Example**:
```
=== RUN   TestEndToEndRelease
    e2e_release_test.go:45: Cleaning up any existing test release...
    e2e_release_test.go:49: Creating test tag: v0.0.1-test
    e2e_release_test.go:52: Created and pushed tag: v0.0.1-test
    e2e_release_test.go:59: Monitoring workflow execution...
    e2e_release_test.go:61: Workflow completed successfully
    e2e_release_test.go:64: Verifying all jobs completed successfully...
    e2e_release_test.go:65: ✓ All workflow jobs completed successfully
    e2e_release_test.go:68: Verifying GitHub Release...
    e2e_release_test.go:69: ✓ GitHub Release verified
    e2e_release_test.go:72: Verifying binary archives...
    e2e_release_test.go:73: ✓ All binary archives verified
    e2e_release_test.go:76: Testing binary download and execution...
    e2e_release_test.go:77: Version output: Version: 0.0.1-test, Commit: abc123, Built: 2025-01-14T12:34:56Z
    e2e_release_test.go:78: ✓ Binary execution verified
    e2e_release_test.go:81: Verifying container images...
    e2e_release_test.go:82: ✓ Container images verified
    e2e_release_test.go:85: Testing container execution...
    e2e_release_test.go:86: ✓ Container execution verified
    e2e_release_test.go:89: Verifying checksums...
    e2e_release_test.go:90: ✓ All checksums verified
    e2e_release_test.go:92: ✅ End-to-end release validation completed successfully!
--- PASS: TestEndToEndRelease (1234.56s)
PASS
```

### Option 3: Manual Validation

For manual step-by-step validation, follow these steps:

#### 1. Create Test Tag

```bash
git tag -a v0.0.1-test -m "Test release v0.0.1-test"
git push origin v0.0.1-test
```

#### 2. Monitor Workflow

```bash
# Watch workflow execution
gh run watch

# Or view in browser
open https://github.com/actualyze-ai/kdo/actions/workflows/release.yml
```

#### 3. Verify GitHub Release

```bash
# View release
gh release view v0.0.1-test

# List assets
gh release view v0.0.1-test --json assets -q '.assets[].name'
```

**Expected assets**:
- `kdo_0.0.1-test_linux_amd64.tar.gz`
- `kdo_0.0.1-test_linux_arm64.tar.gz`
- `kdo_0.0.1-test_darwin_amd64.tar.gz`
- `kdo_0.0.1-test_darwin_arm64.tar.gz`
- `kdo_0.0.1-test_windows_amd64.zip`
- `checksums.txt`

#### 4. Test Binary

```bash
# Download archive
gh release download v0.0.1-test -p "kdo_0.0.1-test_linux_amd64.tar.gz"

# Extract
tar -xzf kdo_0.0.1-test_linux_amd64.tar.gz

# Run version command
./kdo version
```

**Expected output**:
```
Version: 0.0.1-test
Commit: abc123...
Built: 2025-01-14T12:34:56Z
```

#### 5. Test Container

```bash
# Pull image
docker pull ghcr.io/actualyze-ai/kdo:v0.0.1-test

# Run version command
docker run --rm ghcr.io/actualyze-ai/kdo:v0.0.1-test version
```

#### 6. Verify Checksums

```bash
# Download checksums
gh release download v0.0.1-test -p "checksums.txt"

# Verify
sha256sum -c checksums.txt --ignore-missing
```

**Expected output**:
```
kdo_0.0.1-test_linux_amd64.tar.gz: OK
```

#### 7. Cleanup

```bash
# Delete release
gh release delete v0.0.1-test --yes

# Delete local tag
git tag -d v0.0.1-test

# Delete remote tag
git push origin --delete v0.0.1-test

# Delete container images (manual via web UI)
open https://github.com/actualyze-ai/kdo/pkgs/container/kdo
```

## What Gets Validated

### 1. Workflow Execution

- [x] CI job completes successfully
- [x] Release job completes successfully
- [x] Docker job completes successfully
- [x] All jobs complete within timeout (30 minutes)
- [x] No jobs fail or are cancelled

### 2. GitHub Release

- [x] Release is created and published
- [x] Release is marked as pre-release (for test releases)
- [x] Release title matches tag name
- [x] Changelog is generated and included
- [x] All 6 assets are attached

### 3. Binary Archives

- [x] 5 platform archives are created (Linux, macOS, Windows)
- [x] Archives are in correct format (tar.gz for Linux/macOS, zip for Windows)
- [x] Archives contain all required files:
  - Binary (`kdo` or `kdo.exe`)
  - `LICENSE`
  - `README.md`
  - `docs/USERGUIDE.md`
  - `defaults/` directory with all contents

### 4. Binary Execution

- [x] Binary is executable
- [x] Version command runs successfully
- [x] Version output contains correct version number
- [x] Version output contains commit hash
- [x] Version output contains build date

### 5. Container Images

- [x] Images are pushed to GHCR
- [x] Images are tagged with version
- [x] Images are NOT tagged with `latest` (for pre-releases)
- [x] Images support both linux/amd64 and linux/arm64
- [x] Images can be pulled successfully

### 6. Container Execution

- [x] Container runs successfully
- [x] Version command works in container
- [x] Version output matches binary version

### 7. Checksums

- [x] `checksums.txt` is generated
- [x] Contains SHA256 hashes for all archives
- [x] Downloaded archives match checksums
- [x] Checksum verification passes

## Troubleshooting

### Workflow Fails at CI Stage

**Symptoms**: CI job fails, no artifacts published

**Diagnosis**:
```bash
# Check CI locally
mage ci
```

**Solution**: Fix lint or test failures, then re-run validation

### Workflow Fails at Release Stage

**Symptoms**: CI passes, release job fails, no GitHub Release

**Diagnosis**:
```bash
# Validate GoReleaser config
mage release:check

# Test locally
mage release:dry
```

**Solution**: Fix GoReleaser configuration, then re-run validation

### Workflow Fails at Docker Stage

**Symptoms**: CI and release pass, docker job fails, no container images

**Diagnosis**:
```bash
# Test Docker build locally
mage docker:build
```

**Solution**: Fix Dockerfile or build process, then re-run validation

### Binary Version Mismatch

**Symptoms**: Binary reports wrong version

**Diagnosis**: Check ldflags in `.goreleaser.yml`

**Solution**: Fix version extraction, then re-run validation

### Checksum Verification Fails

**Symptoms**: `sha256sum -c` reports mismatch

**Diagnosis**: Re-download archive and checksums.txt

**Solution**: If persistent, check GoReleaser checksum configuration

### Container Image Not Found

**Symptoms**: `docker pull` fails with 404

**Diagnosis**: Check GHCR authentication and permissions

**Solution**: Verify workflow has `packages: write` permission

## Cleanup

### Automatic Cleanup

Both the shell script and Go test automatically clean up:
- GitHub Release is deleted
- Local tag is deleted
- Remote tag is deleted

### Manual Cleanup

If automatic cleanup fails:

```bash
# Delete release
gh release delete v0.0.1-test --yes

# Delete tags
git tag -d v0.0.1-test
git push origin --delete v0.0.1-test
```

### Container Image Cleanup

Container images must be deleted manually via GitHub web UI:

1. Visit: https://github.com/actualyze-ai/kdo/pkgs/container/kdo
2. Find the test version (v0.0.1-test)
3. Click "Delete package version"
4. Confirm deletion

## CI/CD Integration

### Running in CI

The validation can be run in CI/CD pipelines:

```yaml
# .github/workflows/validate-release.yml
name: Validate Release Pipeline

on:
  schedule:
    - cron: '0 0 * * 0'  # Weekly on Sunday
  workflow_dispatch:

jobs:
  validate:
    runs-on: ubuntu-latest
    timeout-minutes: 45
    steps:
      - uses: actions/checkout@v4
      
      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      
      - name: Run E2E validation
        run: go test -v -tags=integration ./test/integration -run TestEndToEndRelease -timeout 45m
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

### Scheduled Validation

Consider running validation:
- **Weekly** - To catch regressions early
- **Before major releases** - To ensure pipeline works
- **After infrastructure changes** - To verify changes don't break pipeline

## Best Practices

### Before Running Validation

1. **Ensure clean state** - No uncommitted changes
2. **Update dependencies** - Run `go mod tidy`
3. **Run local tests** - Ensure `mage ci` passes
4. **Check workflow status** - No pending workflows

### During Validation

1. **Monitor progress** - Watch workflow execution
2. **Check logs** - Review job logs for warnings
3. **Be patient** - Full validation takes 15-30 minutes

### After Validation

1. **Review results** - Check all validations passed
2. **Clean up** - Ensure test artifacts are removed
3. **Document issues** - Report any failures or warnings

## Success Criteria

The validation is considered successful when:

- [x] All workflow jobs complete successfully
- [x] GitHub Release is created with all assets
- [x] All binaries execute and report correct version
- [x] All container images pull and run successfully
- [x] All checksums verify correctly
- [x] Cleanup completes without errors

## Next Steps

After successful validation:

1. **Document results** - Record validation date and outcome
2. **Update changelog** - Note validation in release notes
3. **Proceed with release** - Create actual release tag
4. **Monitor production** - Watch for issues in production release

## References

- [Release Guide](../../docs/RELEASE.md) - Complete release documentation
- [GoReleaser Docs](https://goreleaser.com/) - GoReleaser documentation
- [GitHub Actions Docs](https://docs.github.com/en/actions) - GitHub Actions documentation
- [Docker Buildx Docs](https://docs.docker.com/buildx/) - Docker Buildx documentation

---

**Last Updated**: January 2025  
**Maintainers**: KDO Team
