# Requirements Document

## Introduction

This document specifies the requirements for fixing the GitHub release binary artifacts issue. Currently, when releases are created, only source code is delivered as artifacts on GitHub. The Docker containers are built and pushed successfully, but the binary artifacts are not included in the release because GoReleaser is configured to publish to the wrong GitHub repository owner.

## Glossary

- **GoReleaser**: A release automation tool for Go projects that builds binaries, creates archives, and publishes to GitHub Releases
- **GHCR**: GitHub Container Registry, where Docker images are published
- **Release_Workflow**: The GitHub Actions workflow (`.github/workflows/release.yml`) that orchestrates the release process
- **Binary_Artifacts**: The compiled executables for different platforms (Linux, macOS, Windows) distributed via GitHub Releases

## Requirements

### Requirement 1: Fix GoReleaser GitHub Owner Configuration

**User Story:** As a release engineer, I want GoReleaser to publish to the correct GitHub repository, so that binary artifacts are included in GitHub Releases.

#### Acceptance Criteria

1. WHEN GoReleaser runs during a release THEN THE Release_Workflow SHALL publish binary artifacts to `actualyze-ai/kdo` repository
2. THE GoReleaser configuration SHALL specify `owner: actualyze-ai` in the release section
3. WHEN a release is created THEN THE Release_Workflow SHALL include all 5 binary archives (Linux amd64/arm64, macOS amd64/arm64, Windows amd64) in the GitHub Release
4. WHEN a release is created THEN THE Release_Workflow SHALL include the checksums.txt file in the GitHub Release

### Requirement 2: Update Documentation References

**User Story:** As a developer, I want all documentation to reference the correct repository owner, so that links and instructions work correctly.

#### Acceptance Criteria

1. THE RELEASE.md documentation SHALL reference `actualyze-ai/kdo` for all GitHub URLs
2. THE README.md documentation SHALL reference `actualyze-ai/kdo` for all GitHub URLs
3. WHEN documentation mentions monitoring release workflows THEN THE documentation SHALL provide the correct URL to `actualyze-ai/kdo` Actions

### Requirement 3: Add Binary Installation Instructions

**User Story:** As a user, I want clear instructions for downloading and installing binary releases, so that I can install KodeOps without using Docker.

#### Acceptance Criteria

1. THE README.md SHALL include instructions for downloading binary releases from GitHub Releases
2. THE README.md SHALL include instructions for extracting the downloaded archive
3. THE README.md SHALL include instructions for making the binary executable
4. THE README.md SHALL include instructions for running `./kdo install` to complete installation
5. THE README.md SHALL provide platform-specific instructions for Linux, macOS, and Windows
6. WHERE a one-liner installation script is provided THEN THE README.md SHALL include it as an alternative installation method

### Requirement 4: Verify Release Artifact Consistency

**User Story:** As a release engineer, I want the release configuration to be consistent across all components, so that releases work reliably.

#### Acceptance Criteria

1. THE GoReleaser configuration SHALL use the same repository owner as the Docker image registry configuration
2. WHEN verifying a release THEN THE documentation SHALL reference the correct repository for downloading artifacts
3. THE ldflags in GoReleaser SHALL reference the correct module path for version injection
