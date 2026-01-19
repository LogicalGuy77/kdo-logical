# Implementation Plan: Container Go Toolchain Sync

## Overview

This implementation plan breaks down the Container Go Toolchain Sync feature into discrete coding tasks. The feature is primarily implemented in the container entrypoint script (`docker/entrypoint.sh`) with supporting test infrastructure. Tasks are ordered to build incrementally, with each step validating core functionality before proceeding.

## Tasks

- [x] 1. Implement progress reporting functions
  - [x] 1.1 Add color code constants and phase/step/progress print functions to entrypoint.sh
    - Add CYAN, BLUE color codes alongside existing RED, GREEN, YELLOW, NC
    - Implement `print_phase()`, `print_step()`, `print_progress()` functions
    - Implement `print_success()`, `print_warning()`, `print_error()` functions
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_

- [x] 2. Implement Go version detection
  - [x] 2.1 Create `detect_go_version()` function in entrypoint.sh
    - Parse go.mod for `toolchain go<version>` directive (preferred)
    - Fall back to `go <version>` directive if no toolchain directive
    - Return empty string if file doesn't exist or can't be parsed
    - Use grep/sed for parsing to avoid external dependencies
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5_
  - [x] 2.2 Write property test for go.mod version extraction
    - **Property 1: go.mod Version Extraction Round-Trip**
    - Generate random valid go.mod content with version directives
    - Verify extracted version matches input
    - **Validates: Requirements 1.1, 1.2, 1.3**

- [x] 3. Implement toolchain cache management
  - [x] 3.1 Create cache directory constants and helper functions
    - Define `TOOLCHAIN_CACHE="/root/.kdo/toolchains"`
    - Implement `is_toolchain_cached()` function
    - Implement `get_cached_toolchain_path()` function
    - _Requirements: 3.1, 3.3, 3.4_
  - [x] 3.2 Write property test for cache path generation
    - **Property 3: Cache Path Generation**
    - Generate random valid version strings
    - Verify path format is `/root/.kdo/toolchains/go<version>`
    - **Validates: Requirements 3.4**

- [x] 4. Implement architecture detection and URL generation
  - [x] 4.1 Create `detect_architecture()` function
    - Map `uname -m` output to Go architecture names
    - x86_64 → amd64, aarch64 → arm64
    - Default to amd64 for unknown architectures
    - _Requirements: 6.1, 6.3_
  - [x] 4.2 Create `get_download_url()` function
    - Generate URL: `https://go.dev/dl/go<version>.linux-<arch>.tar.gz`
    - Use detected architecture
    - _Requirements: 6.2_
  - [x] 4.3 Write property test for download URL generation
    - **Property 6: Download URL Generation**
    - Generate random versions and architectures
    - Verify URL format matches specification
    - **Validates: Requirements 6.1, 6.2**

- [x] 5. Implement toolchain download with progress
  - [x] 5.1 Create `download_toolchain()` function
    - Download from go.dev with curl
    - Display progress bar during download
    - Extract to cache directory
    - Handle download failures gracefully
    - _Requirements: 2.1, 2.2, 5.2_
  - [x] 5.2 Create `download_with_progress()` helper function
    - Use curl with progress output
    - Display custom progress bar format
    - _Requirements: 5.2_

- [x] 6. Implement toolchain activation
  - [x] 6.1 Create `activate_toolchain()` function
    - Prepend toolchain bin directory to PATH
    - Export updated PATH
    - Verify activation with `go version`
    - _Requirements: 2.4, 2.6_
  - [x] 6.2 Write property test for PATH configuration
    - **Property 4: PATH Configuration Correctness**
    - Verify PATH has toolchain bin prepended after activation
    - **Validates: Requirements 2.4**

- [x] 7. Implement environment variable override
  - [x] 7.1 Create `resolve_go_version()` function
    - Check KDO_GO_VERSION environment variable first
    - Handle "base" special value
    - Validate version format
    - Fall back to go.mod detection
    - _Requirements: 7.1, 7.2, 7.3_
  - [x] 7.2 Write property test for environment variable override
    - **Property 7: Environment Variable Override**
    - Generate random version strings (valid and invalid)
    - Verify override behavior matches specification
    - **Validates: Requirements 7.1, 7.3**

- [x] 8. Implement development setup runner
  - [x] 8.1 Create `run_dev_setup()` function
    - Check for magefiles/ directory → run `mage setup`
    - Check for Makefile with setup target → run `make setup`
    - Skip if neither exists
    - Continue on failure (non-fatal)
    - _Requirements: 4.1, 4.2, 4.3, 4.4_
  - [x] 8.2 Write property test for setup detection logic
    - **Property 5: Setup Detection Logic**
    - Generate random workspace states
    - Verify correct setup mechanism is detected
    - **Validates: Requirements 4.4**

- [x] 9. Checkpoint - Unit tests pass
  - Ensure all unit tests pass
  - Ensure all property tests pass
  - Ask the user if questions arise

- [x] 10. Integrate toolchain sync into entrypoint
  - [x] 10.1 Create main `sync_go_toolchain()` orchestration function
    - Call resolve_go_version()
    - Check cache or download
    - Activate toolchain
    - Display progress at each phase
    - _Requirements: 1.1, 2.1, 2.3, 3.2, 5.1, 5.3, 5.5_
  - [x] 10.2 Update entrypoint.sh main flow
    - Add Phase 1: Environment Validation (existing)
    - Add Phase 2: Go Toolchain Sync (new)
    - Add Phase 3: Development Setup (new)
    - Add Phase 4: Ready (new)
    - Call sync_go_toolchain() after environment validation
    - Call run_dev_setup() after toolchain sync
    - _Requirements: 5.1, 5.3_

- [x] 11. Update Dockerfiles
  - [x] 11.1 Update Dockerfile.dev to create toolchain cache directory
    - Add `RUN mkdir -p /root/.kdo/toolchains`
    - Document base Go version in comments
    - _Requirements: 3.1_
  - [x] 11.2 Update Dockerfile to create toolchain cache directory
    - Add `RUN mkdir -p /root/.kdo/toolchains`
    - Document base Go version in comments
    - _Requirements: 3.1_

- [x] 12. Checkpoint - Integration verification
  - Ensure all tests pass
  - Manually test container startup with different go.mod versions
  - Ask the user if questions arise

- [x] 13. Write integration tests
  - [x] 13.1 Write integration test for toolchain sync flow
    - Start container with workspace containing go.mod
    - Verify correct Go version is active
    - _Requirements: 1.1, 1.2, 2.1, 2.4_
  - [x] 13.2 Write integration test for cache persistence
    - Start container, download toolchain
    - Restart container
    - Verify cache is used (no re-download)
    - _Requirements: 2.3, 3.2_
  - [x] 13.3 Write integration test for fallback behavior
    - Start container with invalid/missing go.mod
    - Verify base version is used
    - _Requirements: 1.4, 1.5, 2.5_

- [x] 14. Update documentation
  - [x] 14.1 Update TOOLCHAIN-ISOLATION.md with container sync information
    - Document how container toolchain sync works
    - Document KDO_GO_VERSION override
    - Document cache location and persistence
    - _Requirements: 7.1, 7.2_
  - [x] 14.2 Update AGENTS.md with new environment variables
    - Add KDO_GO_VERSION to environment variables table
    - Add KDO_GO_SKIP_SETUP to environment variables table
    - _Requirements: 7.1_

- [x] 15. Final checkpoint - All tests pass
  - Ensure all unit tests pass
  - Ensure all property tests pass
  - Ensure all integration tests pass (if enabled)
  - Ask the user if questions arise

## Notes

- All tasks are required for comprehensive implementation
- The implementation is primarily in bash within `docker/entrypoint.sh`
- Property tests will be implemented in Go using gopter, testing the bash functions via subprocess calls
- Integration tests require `KDO_INTEGRATION=1` and a running Docker daemon
- The base Go version (currently 1.23.4) is defined in the Dockerfiles and serves as the fallback
