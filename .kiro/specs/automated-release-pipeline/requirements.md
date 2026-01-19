# Requirements Document

## Introduction

This specification defines the requirements for an automated release pipeline that generates both production Docker containers and multi-platform binaries every time a release is created. The current system has separate workflows for Docker images (triggered on tags) and uses GoReleaser for binaries, but they are not fully integrated. This feature will unify and automate the complete release process.

## Glossary

- **Release**: A versioned distribution of the KDO software, triggered by pushing a git tag
- **Multi-Platform Binary**: Compiled executable for different operating systems (Linux, macOS, Windows) and architectures (amd64, arm64)
- **Production Container**: Docker image containing the KDO application, built for multiple architectures (linux/amd64, linux/arm64)
- **GitHub Actions Workflow**: Automated CI/CD pipeline that executes on specific triggers
- **GoReleaser**: Tool that automates building Go binaries, creating archives, and publishing GitHub releases
- **Docker Buildx**: Docker CLI plugin for building multi-architecture images
- **GitHub Container Registry (GHCR)**: Container registry hosted by GitHub at ghcr.io
- **Release Artifact**: Any file produced during the release process (binaries, archives, checksums, containers)

## Requirements

### Requirement 1: Unified Release Trigger

**User Story:** As a maintainer, I want to trigger a complete release by pushing a single git tag, so that I don't have to manage multiple release processes separately.

#### Acceptance Criteria

1. WHEN a git tag matching the pattern `v*.*.*` is pushed, THEN the Release_Workflow SHALL execute automatically
2. WHEN the Release_Workflow executes, THEN it SHALL build both multi-platform binaries and production containers in a single workflow run
3. WHEN the Release_Workflow completes successfully, THEN all artifacts SHALL be published to their respective registries (GitHub Releases and GHCR)
4. IF the Release_Workflow fails at any step, THEN it SHALL stop execution and report the failure without publishing partial artifacts

### Requirement 2: Multi-Platform Binary Generation

**User Story:** As a user, I want to download pre-built binaries for my operating system and architecture, so that I can install KDO without compiling from source.

#### Acceptance Criteria

1. WHEN the Release_Workflow executes, THEN GoReleaser SHALL build binaries for Linux (amd64, arm64), macOS (amd64, arm64), and Windows (amd64)
2. WHEN binaries are built, THEN they SHALL include version information (version, commit hash, build date) embedded via ldflags
3. WHEN binaries are packaged, THEN Linux and macOS binaries SHALL be in tar.gz archives and Windows binaries SHALL be in zip archives
4. WHEN archives are created, THEN they SHALL include LICENSE, README.md, USERGUIDE.md, and the defaults/ directory
5. WHEN all binaries are built, THEN a checksums.txt file SHALL be generated containing SHA256 hashes of all archives

### Requirement 3: Multi-Architecture Container Generation

**User Story:** As a user, I want to pull Docker images that work on my architecture (amd64 or arm64), so that I can run KDO in containers on different platforms.

#### Acceptance Criteria

1. WHEN the Release_Workflow executes, THEN Docker Buildx SHALL build production images for linux/amd64 and linux/arm64
2. WHEN container images are built, THEN they SHALL be tagged with the release version (e.g., ghcr.io/actualyze-ai/kdo:v1.2.3)
3. WHEN container images are built, THEN they SHALL also be tagged as "latest" if the release is not a pre-release
4. WHEN container images are built, THEN they SHALL be pushed to GitHub Container Registry (ghcr.io/actualyze-ai/kdo)
5. WHEN container images are pushed, THEN the workflow SHALL use GitHub token authentication with appropriate permissions

### Requirement 4: Release Asset Publishing

**User Story:** As a user, I want all release artifacts available in one place on GitHub Releases, so that I can easily find and download what I need.

#### Acceptance Criteria

1. WHEN GoReleaser completes, THEN it SHALL create a GitHub Release with the tag name as the release title
2. WHEN the GitHub Release is created, THEN it SHALL include all binary archives (tar.gz and zip files)
3. WHEN the GitHub Release is created, THEN it SHALL include the checksums.txt file
4. WHEN the GitHub Release is created, THEN it SHALL include an auto-generated changelog based on conventional commits
5. WHEN the release tag contains "alpha", "beta", or "rc", THEN the GitHub Release SHALL be marked as a pre-release

### Requirement 5: Workflow Dependencies and Ordering

**User Story:** As a maintainer, I want the release workflow to validate code quality before building artifacts, so that we don't publish broken releases.

#### Acceptance Criteria

1. WHEN the Release_Workflow starts, THEN it SHALL first run the CI pipeline (lint and test)
2. WHEN the CI pipeline passes, THEN the workflow SHALL proceed to build binaries and containers in parallel
3. WHEN either binary building or container building fails, THEN the workflow SHALL fail and not publish any artifacts
4. WHEN both binary building and container building succeed, THEN the workflow SHALL publish all artifacts
5. THE Release_Workflow SHALL complete within 30 minutes or timeout with a failure

### Requirement 6: Version Management

**User Story:** As a maintainer, I want version information automatically extracted from git tags, so that I don't have to manually update version strings in multiple places.

#### Acceptance Criteria

1. WHEN a release tag is pushed, THEN the version SHALL be extracted from the tag name (e.g., "v1.2.3" → "1.2.3")
2. WHEN binaries are built, THEN the version SHALL be embedded using ldflags in internal/version package
3. WHEN container images are built, THEN they SHALL be tagged with the extracted version
4. WHEN the GitHub Release is created, THEN it SHALL use the version as the release name
5. WHEN running `kdo version`, THEN it SHALL display the embedded version, commit hash, and build date

### Requirement 7: Container Registry Authentication

**User Story:** As a maintainer, I want the workflow to authenticate with GitHub Container Registry automatically, so that I don't have to manage separate credentials.

#### Acceptance Criteria

1. WHEN the Release_Workflow needs to push container images, THEN it SHALL authenticate using the GITHUB_TOKEN secret
2. WHEN authenticating with GHCR, THEN the workflow SHALL use the github.actor as the username
3. WHEN the workflow completes, THEN container images SHALL be publicly accessible at ghcr.io/actualyze-ai/kdo
4. THE workflow SHALL have "packages: write" permission to push to GHCR
5. THE workflow SHALL have "contents: write" permission to create GitHub Releases

### Requirement 8: Build Reproducibility

**User Story:** As a user, I want to verify that published binaries match the source code, so that I can trust the integrity of the release.

#### Acceptance Criteria

1. WHEN binaries are built, THEN they SHALL be built with CGO_ENABLED=0 for static linking
2. WHEN binaries are built, THEN they SHALL use the exact Go version specified in go.mod
3. WHEN binaries are built, THEN the commit hash SHALL be embedded and verifiable via `kdo version`
4. WHEN checksums are generated, THEN they SHALL use SHA256 algorithm
5. WHEN a user downloads a binary, THEN they SHALL be able to verify its checksum against checksums.txt

### Requirement 9: Changelog Generation

**User Story:** As a user, I want to see what changed in each release, so that I can understand new features, bug fixes, and breaking changes.

#### Acceptance Criteria

1. WHEN a GitHub Release is created, THEN GoReleaser SHALL generate a changelog from git commits since the previous tag
2. WHEN the changelog is generated, THEN it SHALL group commits by type (Features, Bug Fixes, Documentation, Other)
3. WHEN the changelog is generated, THEN it SHALL exclude commits with prefixes "chore:", "ci:", "style:", and merge commits
4. WHEN the changelog is generated, THEN it SHALL sort entries within each group in ascending order
5. THE changelog SHALL be included in the GitHub Release description

### Requirement 10: Failure Handling and Notifications

**User Story:** As a maintainer, I want to be notified when a release fails, so that I can investigate and fix issues quickly.

#### Acceptance Criteria

1. WHEN any step in the Release_Workflow fails, THEN the workflow SHALL mark the run as failed
2. WHEN the workflow fails, THEN GitHub SHALL send a notification to the repository maintainers
3. WHEN the workflow fails, THEN no partial artifacts SHALL be published to GitHub Releases or GHCR
4. WHEN investigating a failure, THEN the workflow logs SHALL clearly indicate which step failed and why
5. IF a release tag is pushed but the workflow fails, THEN the tag SHALL remain but no release SHALL be created
