# GitHub Actions Workflows

This document describes the CI/CD workflows for the KodeOps project.

## Overview

| Workflow | Trigger | Purpose |
|----------|---------|---------|
| `ci.yml` | Push/PR to `main` | Lint, test, and build validation |
| `release.yml` | Tag push (`v*.*.*`) | Build binaries, Docker images, and publish release |

## CI Workflow (`ci.yml`)

Runs on every push and pull request to the `main` branch.

### Pipeline Steps

```
┌─────────────────────────────────────────────────────────────┐
│                      CI Pipeline                            │
├─────────────────────────────────────────────────────────────┤
│  1. Checkout code                                           │
│  2. Setup Go 1.24.12                                        │
│  3. Install Mage build system                               │
│  4. Run golangci-lint (5 minute timeout)                    │
│  5. Run `mage ci` (lint → test:unit → build)                │
│  6. [Optional] Run integration tests                        │
└─────────────────────────────────────────────────────────────┘
```

### What `mage ci` Does

1. **Lint** - Runs `golangci-lint` with project configuration
2. **Test:Unit** - Runs unit tests with race detection, including magefiles tests
3. **Build** - Compiles the binary for the current platform

### Integration Tests

Integration tests are **disabled by default** to keep CI fast. To enable:

1. Set repository variable `KDO_RUN_INTEGRATION` to `true`
2. Integration tests require Docker and run real container operations

### Environment Variables

| Variable | Source | Purpose |
|----------|--------|---------|
| `KDO_RUN_INTEGRATION` | Repository variable | Enable integration tests |

## Release Workflow (`release.yml`)

Triggered when a version tag is pushed (e.g., `v1.0.0`, `v0.1.0-alpha.1`).

### Pipeline Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Release Pipeline                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌─────────────┐                                            │
│  │     CI      │  ← Runs first (lint, test, build)          │
│  └──────┬──────┘                                            │
│         │                                                   │
│         ▼                                                   │
│  ┌──────┴──────┐                                            │
│  │             │                                            │
│  ▼             ▼                                            │
│ ┌───────┐  ┌────────┐                                       │
│ │Release│  │ Docker │  ← Run in parallel after CI passes    │
│ └───────┘  └────────┘                                       │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Jobs

#### 1. CI Job

Same as the CI workflow - ensures code quality before release.

#### 2. Release Job

Builds and publishes binary releases:

```
┌─────────────────────────────────────────────────────────────┐
│                     Release Job                             │
├─────────────────────────────────────────────────────────────┤
│  1. Checkout code (full history for changelog)              │
│  2. Setup Go                                                │
│  3. Install Syft (SBOM generation)                          │
│  4. Install Cosign (artifact signing)                       │
│  5. Delete existing release (for re-runs)                   │
│  6. Run GoReleaser                                          │
│     - Build binaries for 5 platforms                        │
│     - Create universal macOS binary                         │
│     - Generate checksums                                    │
│     - Generate SBOMs                                        │
│     - Create GitHub release                                 │
│     - Update Homebrew formula                               │
│  7. Sign checksums with Cosign (keyless OIDC)               │
│  8. Upload signatures to release                            │
└─────────────────────────────────────────────────────────────┘
```

**Platforms Built:**
- `linux/amd64`
- `linux/arm64`
- `darwin/amd64`
- `darwin/arm64`
- `darwin/all` (universal binary)
- `windows/amd64`

#### 3. Docker Job

Builds and pushes multi-architecture Docker images:

```
┌─────────────────────────────────────────────────────────────┐
│                     Docker Job                              │
├─────────────────────────────────────────────────────────────┤
│  1. Checkout code                                           │
│  2. Setup Go and build binary                               │
│  3. Setup Docker Buildx                                     │
│  4. Login to GitHub Container Registry                      │
│  5. Determine if pre-release                                │
│  6. Build and push multi-arch images                        │
│     - linux/amd64                                           │
│     - linux/arm64                                           │
└─────────────────────────────────────────────────────────────┘
```

**Image Tags:**
- Stable releases (`v1.0.0`): Tagged with version AND `latest`
- Pre-releases (`v1.0.0-alpha.1`): Tagged with version only

**Registry:** `ghcr.io/actualyze-ai/kdo`

### Secrets Required

| Secret | Purpose | Required |
|--------|---------|----------|
| `GITHUB_TOKEN` | Auto-provided, used for releases and GHCR | Yes (automatic) |
| `HOMEBREW_TAP_TOKEN` | Push to homebrew-tap repo | Optional (falls back to GITHUB_TOKEN) |

### Permissions

The release workflow requires these permissions:

```yaml
permissions:
  contents: write    # Create releases, upload assets
  packages: write    # Push to GHCR
  id-token: write    # Cosign OIDC keyless signing
```

## GoReleaser Configuration

The release process is configured in `.goreleaser.yml`:

### Key Features

1. **Universal macOS Binary** - Combines amd64 and arm64 into single binary
2. **Reproducible Builds** - Uses commit timestamp for deterministic output
3. **SBOM Generation** - Creates Software Bill of Materials for each archive
4. **Cosign Signing** - Keyless OIDC signing via Sigstore
5. **Homebrew Formula** - Auto-updates `actualyze-ai/homebrew-tap`
6. **Changelog** - Auto-generated from conventional commits

### Homebrew Formula

GoReleaser automatically updates the Homebrew formula with:
- New version and download URLs
- SHA256 checksums
- Uninstall hook (cleans up containers, images, data)
- Caveats with getting started instructions

## Triggering a Release

### Standard Release

```bash
# Validate configuration
mage release:check

# Test locally (no publish)
mage release:dry

# Create and push tag
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

### Pre-release

```bash
git tag -a v1.0.0-alpha.1 -m "Alpha release"
git push origin v1.0.0-alpha.1
```

Pre-releases are automatically detected by the `-alpha`, `-beta`, or `-rc` suffix.

## Verifying Releases

### Verify Checksums

```bash
# Download checksums and signature
curl -LO https://github.com/actualyze-ai/kdo/releases/download/v1.0.0/checksums.txt
curl -LO https://github.com/actualyze-ai/kdo/releases/download/v1.0.0/checksums.txt.sig
curl -LO https://github.com/actualyze-ai/kdo/releases/download/v1.0.0/checksums.txt.pem

# Verify signature
cosign verify-blob \
  --certificate checksums.txt.pem \
  --signature checksums.txt.sig \
  checksums.txt

# Verify binary checksum
sha256sum -c checksums.txt --ignore-missing
```

### Verify Docker Image

```bash
# Pull and inspect
docker pull ghcr.io/actualyze-ai/kdo:v1.0.0
docker inspect ghcr.io/actualyze-ai/kdo:v1.0.0
```

## Troubleshooting

### Release Failed Mid-Way

The workflow automatically deletes existing releases before re-uploading, so you can safely re-run a failed release:

```bash
# Re-trigger by deleting and re-pushing tag
git tag -d v1.0.0
git push origin :refs/tags/v1.0.0
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

### Homebrew Formula Not Updated

Check that `HOMEBREW_TAP_TOKEN` secret has write access to `actualyze-ai/homebrew-tap`. If not set, it falls back to `GITHUB_TOKEN` which may not have cross-repo permissions.

### Docker Build Failed

1. Check that `docker/Dockerfile` is valid
2. Ensure the Go binary builds successfully (`mage build:binary`)
3. Check GHCR login succeeded

### Integration Tests Failing

Integration tests require Docker. If running locally:

```bash
export KDO_INTEGRATION=1
mage test:integration
```

## Local Development

### Run CI Locally

```bash
mage ci
```

### Test Release Locally

```bash
# Dry run (no publish)
mage release:dry

# Build artifacts locally
mage release:local
```

### Build Docker Images Locally

```bash
mage docker:build      # Both prod and dev
mage docker:buildProd  # Production only
mage docker:buildDev   # Development only
```

## Architecture Decisions

### Why Mage?

- Pure Go, cross-platform
- No shell script dependencies
- Type-safe build targets
- Isolated from main codebase (build system works even when code is broken)

### Why GoReleaser?

- Industry standard for Go projects
- Handles cross-compilation, checksums, changelog
- Native Homebrew formula generation
- SBOM and signing support

### Why Cosign Keyless?

- No key management required
- OIDC-based identity from GitHub Actions
- Verifiable provenance via Sigstore transparency log

### Why Separate CI and Release Jobs?

- CI must pass before any release artifacts are created
- Release and Docker jobs run in parallel for speed
- Failure isolation - Docker failure doesn't block binary release
