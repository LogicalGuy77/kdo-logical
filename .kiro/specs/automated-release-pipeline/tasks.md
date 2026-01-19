# Implementation Plan: Automated Release Pipeline

## Overview

This implementation plan breaks down the automated release pipeline into discrete, actionable tasks. The approach is to:

1. Create the new GitHub Actions release workflow
2. Update GoReleaser configuration for complete binary building
3. Integrate Docker multi-arch building into the workflow
4. Add property-based tests for release validation
5. Update documentation and validate the complete pipeline

## Tasks

- [x] 1. Create GitHub Actions release workflow
  - Create `.github/workflows/release.yml` with three jobs: ci, release, docker
  - Configure workflow trigger for tags matching `v*.*.*`
  - Set up job dependencies (release and docker depend on ci)
  - Configure permissions (contents: write, packages: write)
  - Set timeouts for each job (ci: 15min, release: 20min, docker: 20min)
  - _Requirements: 1.1, 1.2, 5.1, 5.2, 5.5, 7.4, 7.5_

- [x] 2. Implement CI job in release workflow
  - Add checkout step
  - Add Go setup step (use go.mod version)
  - Add Mage installation step
  - Add golangci-lint step
  - Add `mage ci` execution step
  - _Requirements: 5.1, 8.2_

- [x] 3. Implement release job for binary building
  - Add checkout step with fetch-depth: 0 for full git history
  - Add Go setup step
  - Add GoReleaser installation step
  - Add GoReleaser execution step with GITHUB_TOKEN
  - Configure job to depend on ci job
  - _Requirements: 1.2, 2.1, 4.1, 5.2, 6.1_

- [x] 4. Implement docker job for container building
  - Add checkout step
  - Add Go setup step
  - Add Mage installation step
  - Add binary build step (`mage build`)
  - Add Docker Buildx setup step
  - Add GHCR login step with GITHUB_TOKEN
  - Add pre-release detection step
  - Add multi-arch build and push step with conditional latest tag
  - Configure job to depend on ci job
  - _Requirements: 1.2, 3.1, 3.2, 3.3, 3.4, 3.5, 5.2, 7.1, 7.2, 7.3_

- [x] 5. Update GoReleaser configuration
  - [x] 5.1 Verify builds section for all platforms
    - Ensure linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64 are configured
    - Verify CGO_ENABLED=0 for static linking
    - Verify ldflags include Version, Commit, and BuildDate
    - Add ignore rule for windows/arm64
    - _Requirements: 2.1, 2.2, 6.2, 8.1_

  - [x] 5.2 Verify archives section
    - Ensure tar.gz format for Linux and macOS
    - Ensure zip format override for Windows
    - Verify files list includes LICENSE, README.md, docs/USERGUIDE.md, defaults/**/*
    - _Requirements: 2.3, 2.4_

  - [x] 5.3 Verify checksum configuration
    - Ensure checksums.txt is generated
    - Verify SHA256 algorithm is used
    - _Requirements: 2.5, 8.4_

  - [x] 5.4 Verify changelog configuration
    - Ensure GitHub changelog is enabled
    - Verify commit grouping (Features, Bug Fixes, Documentation, Other)
    - Verify exclusion filters (chore, ci, style, merge commits)
    - Verify ascending sort order
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5_

  - [x] 5.5 Verify release configuration
    - Ensure draft: false
    - Ensure prerelease: auto (detects alpha/beta/rc)
    - Verify GitHub owner and repo are correct
    - _Requirements: 4.1, 4.4, 4.5_

- [x] 6. Update version package
  - Verify internal/version/version.go has Version, Commit, BuildDate variables
  - Verify GetFullVersion() function formats output correctly
  - Verify cmd/kdo/version.go command displays full version information
  - _Requirements: 6.2, 6.5_

- [x] 7. Checkpoint - Validate workflow configuration
  - Run `mage release:check` to validate GoReleaser configuration
  - Review `.github/workflows/release.yml` for syntax errors
  - Verify all job dependencies are correct
  - Ensure all tests pass, ask the user if questions arise.

- [x] 8. Create property-based test infrastructure
  - Create `test/release/` directory for release validation tests
  - Create helper functions for downloading release artifacts
  - Create helper functions for extracting archives
  - Create helper functions for running binaries
  - Create helper functions for checking container images
  - Create helper functions for parsing checksums.txt
  - _Requirements: 8.5_

- [x] 9. Write property test for version information
  - **Property 1: Version Information Embedded in Binaries**
  - **Validates: Requirements 2.2, 6.2, 6.5, 8.3**
  - Test that all platform binaries contain version, commit, and build date
  - Verify values match release metadata
  - _Requirements: 2.2, 6.2, 6.5, 8.3_

- [x] 10. Write property test for archive contents
  - **Property 2: Archive Contents Include Required Files**
  - **Validates: Requirements 2.4**
  - Test that all archives contain required files (binary, LICENSE, README.md, USERGUIDE.md, defaults/)
  - _Requirements: 2.4_

- [x] 11. Write property test for container image tags
  - **Property 3: Container Images Tagged with Version**
  - **Validates: Requirements 3.2, 6.3**
  - Test that container images are tagged with version
  - Test that latest tag is applied for non-pre-releases
  - _Requirements: 3.2, 6.3_

- [x] 12. Write property test for checksum verification
  - **Property 4: Checksum Verification Round-Trip**
  - **Validates: Requirements 8.5**
  - Test that downloaded archives match checksums in checksums.txt
  - _Requirements: 8.5_

- [x] 13. Write property test for version extraction
  - **Property 5: Version Extraction and Release Naming**
  - **Validates: Requirements 6.1, 6.4**
  - Test that version is correctly extracted from tag
  - Test that GitHub Release name matches version
  - _Requirements: 6.1, 6.4_

- [x] 14. Write property test for release assets
  - **Property 6: GitHub Release Includes All Binary Archives**
  - **Validates: Requirements 4.2**
  - Test that GitHub Release includes all 5 binary archives plus checksums.txt
  - _Requirements: 4.2_

- [x] 15. Create integration test for successful release
  - Create test that pushes a test tag (v0.0.1-test)
  - Verify workflow completes successfully
  - Verify all artifacts are published
  - Verify checksums are correct
  - Verify container images are accessible
  - Clean up test release
  - _Requirements: 1.3, 4.2, 4.3_

- [x] 16. Create integration test for pre-release handling
  - Create test that pushes a pre-release tag (v0.0.1-alpha.1)
  - Verify GitHub Release is marked as pre-release
  - Verify latest tag is NOT applied to container images
  - Clean up test release
  - _Requirements: 4.5, 3.3_

- [x] 17. Create integration test for CI failure handling
  - Create test that introduces a lint error
  - Push a test tag
  - Verify workflow fails at CI stage
  - Verify no artifacts are published
  - Clean up test tag
  - _Requirements: 1.4, 5.3, 10.3_

- [x] 18. Create integration test for binary build failure
  - Create test that introduces a build error
  - Push a test tag
  - Verify workflow fails at release stage
  - Verify no GitHub Release is created
  - Clean up test tag
  - _Requirements: 1.4, 5.3, 10.3_

- [x] 19. Create integration test for container build failure
  - Create test that introduces a Docker build error
  - Push a test tag
  - Verify workflow fails at docker stage
  - Verify no container images are pushed
  - Clean up test tag
  - _Requirements: 1.4, 5.3, 10.3_

- [x] 20. Update documentation
  - Update README.md with release process instructions
  - Update CONTRIBUTING.md with release guidelines
  - Add release troubleshooting guide to docs/
  - Document manual recovery procedures
  - _Requirements: 10.4_

- [x] 21. Update Mage release targets
  - Verify `mage release:check` validates GoReleaser config
  - Verify `mage release:dry` runs local test build
  - Verify `mage release:local` builds artifacts locally
  - Update `mage release:publish` to document that it triggers the workflow
  - _Requirements: 6.1_

- [x] 22. Remove old Docker workflow job from ci.yml
  - Remove the docker job from `.github/workflows/ci.yml`
  - Keep only the ci job in ci.yml
  - Update ci.yml to run on push and pull_request to main
  - _Requirements: 1.1_

- [x] 23. Final checkpoint - End-to-end validation
  - Create a test release tag (v0.0.1-test)
  - Monitor workflow execution
  - Verify all jobs complete successfully
  - Verify all artifacts are published correctly
  - Test downloading and running binaries
  - Test pulling and running container images
  - Verify checksums
  - Clean up test release
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- All tasks have been completed
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Integration tests validate end-to-end workflows
- The workflow uses existing tools (GoReleaser, Docker Buildx) to minimize custom code
- All configuration is declarative (YAML) for maintainability
- Documentation includes comprehensive release guide at docs/RELEASE.md
- E2E validation guide available at test/integration/E2E_VALIDATION.md
