# Implementation Plan: Fix Release Binary Artifacts

## Overview

This implementation plan fixes the GitHub release binary artifacts issue by updating the GoReleaser configuration to use the correct repository owner (`actualyze-ai` instead of `actualyze-ai`) and updating documentation with correct URLs and binary installation instructions.

## Tasks

- [x] 1. Fix GoReleaser configuration
  - [x] 1.1 Update `.goreleaser.yml` to use correct GitHub owner
    - Change `owner: actualyze-ai` to `owner: actualyze-ai` in the release section
    - _Requirements: 1.1, 1.2, 4.1_
  
  - [x] 1.2 Verify ldflags module path is correct
    - Ensure ldflags reference `github.com/actualyze-ai/kdo/internal/version` (this is the Go module path, not the GitHub owner)
    - _Requirements: 4.3_

- [x] 2. Update RELEASE.md documentation
  - [x] 2.1 Replace all `actualyze-ai/kdo` GitHub URLs with `actualyze-ai/kdo`
    - Update workflow monitoring URLs
    - Update release verification URLs
    - Update manual recovery procedure URLs
    - _Requirements: 2.1, 2.3, 4.2_

- [x] 3. Update README.md documentation
  - [x] 3.1 Replace all `actualyze-ai/kdo` GitHub URLs with `actualyze-ai/kdo`
    - Update repository links
    - Update issue tracker links
    - Update contributing links
    - _Requirements: 2.2_
  
  - [x] 3.2 Add binary installation instructions section
    - Add section after Docker installation showing binary download method
    - Include download command using `curl` or `wget`
    - Include extraction command (`tar -xzf` for Linux/macOS, unzip for Windows)
    - Include `chmod +x kdo` for making executable
    - Include `./kdo install` for system-wide installation
    - Provide platform-specific examples for Linux, macOS, and Windows
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6_

- [x] 4. Checkpoint - Validate configuration
  - Run `mage release:check` to validate GoReleaser configuration
  - Run `mage release:dry` to test build process locally
  - Ensure all tests pass, ask the user if questions arise.

- [x] 5. Final checkpoint - Verify all changes
  - Review all modified files for consistency
  - Verify no remaining references to `actualyze-ai/kdo` in GitHub URLs (except Go module path)
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- The Go module path (`github.com/actualyze-ai/kdo`) in ldflags is correct and should NOT be changed - this is the import path, not the GitHub repository location
- The Docker image registry (`ghcr.io/actualyze-ai/kdo`) is already correct
- After merging this fix, the next release should include binary artifacts in GitHub Releases
- Use `mage release:e2e` with a test tag to validate the complete pipeline before a production release
