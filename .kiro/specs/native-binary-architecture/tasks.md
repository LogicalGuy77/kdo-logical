# Implementation Plan: Native Binary Architecture

## Overview

This plan transforms KodeOps from a Docker container-first architecture to a native binary architecture. Tasks are organized to build incrementally, with each step validating core functionality through tests before proceeding.

**Important**: kdo does NOT install OpenCode. Users must install OpenCode separately from https://github.com/sst/opencode. The install command has been removed from kdo.

## Tasks

- [x] 1. Create Binary Manager foundation
  - [x] 1.1 Create `internal/opencode/platform.go` with platform detection and asset name generation
    - Implement `Platform` struct with OS and Arch fields
    - Implement `DetectPlatform()` function using runtime.GOOS and runtime.GOARCH
    - Implement `SupportedPlatforms` variable with all supported combinations
    - Implement `AssetName(version string)` method for platform-specific binary names
    - Implement `BinaryPath()` method for platform-appropriate installation paths
    - **Note**: Binary path now points to ~/.opencode/bin/ (OpenCode's standard location)
    - _Requirements: 1.1, 1.5, 8.1, 8.2, 8.3, 8.5_
  
  - [x] 1.2 Write property tests for platform detection and asset naming
    - **Property 1: Platform Detection Validity**
    - **Property 2: Asset Name Generation Correctness**
    - **Property 3: Binary Path Platform Appropriateness**
    - **Validates: Requirements 1.1, 1.5, 8.1, 8.2, 8.3**

  - [x] 1.3 Create `internal/opencode/version.go` with semantic version comparison
    - Implement `ParseVersion(s string)` function
    - Implement `CompareVersions(a, b string)` function returning -1, 0, or 1
    - Implement `IsVersionAtLeast(current, minimum string)` function
    - _Requirements: 8.1_

  - [x] 1.4 Write property tests for version comparison
    - **Property 4: Semantic Version Ordering**
    - **Validates: Requirements 8.1**

- [x] 2. Checkpoint - Ensure platform and version tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 3. Implement Binary Manager download and verification
  - [x] 3.1 ~~Create `internal/opencode/checksum.go` with SHA256 verification~~ **SIMPLIFIED**
    - **Note**: Checksum verification removed - kdo does not download binaries
    - _Requirements: N/A - download functionality removed_

  - [x] 3.2 ~~Write property tests for checksum verification~~ **REMOVED**
    - **Note**: Checksum tests removed - kdo does not download binaries
    - _Requirements: N/A - download functionality removed_

  - [x] 3.3 Create `internal/opencode/binary.go` with simplified BinaryManager implementation
    - Implement `BinaryManager` interface (detection only, no installation)
    - Implement `IsBinaryInstalled()` method to check if OpenCode exists
    - Implement `GetInstalledVersion()` method
    - Implement `GetBinaryPath()` method returning ~/.opencode/bin/opencode
    - **Note**: kdo does NOT download or install OpenCode - users install it separately
    - _Requirements: 1.1, 1.2, 1.3, 1.5_

  - [x] 3.4 Write unit tests for BinaryManager
    - Test binary detection logic
    - Test version extraction
    - Test path generation
    - _Requirements: 1.2_

- [x] 4. Checkpoint - Ensure binary manager tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 5. Implement Config and Environment Setup
  - [x] 5.1 Create `internal/opencode/config.go` with simplified ConfigManager
    - Implement `ConfigManager` interface (leverages OpenCode's native config merging)
    - Implement `GetGlobalConfigPath()` returning ~/.kdo/
    - Implement `GetWorkspaceConfigPath(workspacePath)` returning .kdo/
    - Implement `EnsureGlobalConfigDir()` to create ~/.kdo/ if missing
    - Implement `InitializeGlobalConfig()` to copy default components on install
    - Note: OpenCode handles its own config discovery and merging internally
    - _Requirements: 3.1, 3.2, 3.5, 3.6_

  - [x] 5.2 Write unit tests for ConfigManager
    - Test directory path generation
    - Test directory creation
    - Test default component initialization
    - _Requirements: 3.1, 3.2_

  - [x] 5.3 Add godotenv dependency and create environment setup
    - Add `github.com/joho/godotenv` to go.mod
    - Create `internal/opencode/environment.go` with environment handling
    - Implement `LoadDotenvIfExists(workspacePath)` using godotenv
    - Implement `ValidateRequiredEnvVars()` for OPENROUTER_API_KEY
    - Implement `BuildOpenCodeEnv()` to prepare environment for subprocess
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6_

  - [x] 5.4 Write property tests for environment handling
    - **Property 6: Environment Variable Pass-Through**
    - **Property 7: Required Environment Validation**
    - **Validates: Requirements 6.1, 6.2, 6.3, 6.4**

- [x] 6. Checkpoint - Ensure config and environment tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 7. Implement MCP Configuration
  - [x] 7.1 Create `internal/opencode/mcp.go` with MCP config generation
    - Implement `GenerateMCPConfig(env map[string]string)` function
    - Include GitHub, Memory, Context7, Tavily, AWS Docs servers
    - Conditionally enable servers based on environment variable presence
    - _Requirements: 4.1, 4.2, 4.3, 4.5, 4.6_

  - [x] 7.2 Write property tests for MCP config generation
    - **Property 8: MCP Config Environment Sensitivity**
    - **Validates: Requirements 4.2, 4.6**

- [x] 8. Implement Process Manager
  - [x] 8.1 Create `internal/opencode/process.go` with ProcessManager implementation
    - Implement `ProcessManager` interface
    - Implement `Start(ctx, opts)` method with PTY support
    - Implement signal forwarding (SIGINT, SIGTERM)
    - Implement exit code propagation
    - _Requirements: 2.1, 2.3, 2.4, 2.5, 2.6_

  - [x] 8.2 Write property tests for process management
    - **Property 11: Exit Code Propagation**
    - **Property 13: Working Directory Configuration**
    - **Validates: Requirements 2.4, 7.1, 7.2**

  - [x] 8.3 Create `internal/opencode/workspace.go` with workspace validation
    - Implement `ValidateWorkspace(path string)` function
    - Check path exists and is accessible
    - _Requirements: 7.3, 7.4_

  - [x] 8.4 Write property tests for workspace validation
    - **Property 10: Workspace Path Validation**
    - **Validates: Requirements 7.3, 7.4**

- [x] 9. Checkpoint - Ensure process manager tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 10. Update CLI Commands
  - [x] 10.1 Rewrite `cmd/kdo/start.go` for native binary architecture
    - Remove Docker-related code
    - Use BinaryManager to check if OpenCode is installed (error if not)
    - Use ConfigManager to load and merge configuration
    - Use ProcessManager to launch OpenCode TUI
    - Pass environment variables from config
    - **Note**: Requires pre-installed OpenCode, does not auto-install
    - _Requirements: 2.1, 2.2, 5.1, 6.1, 6.2, 6.3, 6.4, 7.1, 7.2_

  - [x] 10.2 ~~Rewrite `cmd/kdo/install.go` for native binary~~ **REMOVED**
    - **Note**: The install command was removed. kdo does NOT install OpenCode.
    - Users must install OpenCode separately from https://github.com/sst/opencode
    - _Requirements: N/A - install functionality removed_

  - [x] 10.3 Update `cmd/kdo/status.go` for native binary
    - Show OpenCode binary installation status and version
    - Show Global_Config and Workspace_Config paths
    - Show environment variable status
    - _Requirements: 5.2_

  - [x] 10.4 Update `cmd/kdo/doctor.go` for native binary
    - Check OpenCode binary installation (suggest GitHub install if missing)
    - Check configuration directories
    - Check required environment variables
    - Check MCP server dependencies (npx, uvx)
    - _Requirements: 5.4_

  - [x] 10.5 Update `cmd/kdo/version.go` to show OpenCode version
    - Show kdo version
    - Show installed OpenCode version (if installed)
    - **Note**: Removed update check functionality
    - _Requirements: 5.5_

- [x] 11. Remove Docker-related code
  - [x] 11.1 Delete `internal/docker/` package entirely
    - Remove all files in internal/docker/
    - _Requirements: 9.2_

  - [x] 11.2 Delete Docker-specific CLI commands
    - Delete `cmd/kdo/stop.go`
    - Delete `cmd/kdo/attach.go`
    - Delete `cmd/kdo/logs.go`
    - Delete `cmd/kdo/exec.go`
    - Delete `cmd/kdo/clean.go`
    - Delete `cmd/kdo/uninstall.go`
    - Delete `cmd/kdo/stream.go`
    - Delete `cmd/kdo/install_native.go` (install command removed)
    - _Requirements: 9.3, 5.7_

  - [x] 11.3 Delete Docker configuration files
    - Delete `docker/Dockerfile`
    - Delete `docker/entrypoint.sh`
    - Delete `docker/` directory
    - _Requirements: 9.4_

  - [x] 11.4 Update `cmd/kdo/root.go` to remove Docker command registrations
    - Remove registerSubcommands for deleted commands
    - Remove Docker-related error handling
    - _Requirements: 9.3_

  - [x] 11.5 Remove Docker SDK dependency from go.mod
    - Remove github.com/docker/docker
    - Remove github.com/containerd/errdefs
    - Run `go mod tidy`
    - _Requirements: 9.1_

- [x] 12. Update Build System
  - [x] 12.1 Remove Docker-related Mage targets from `magefiles/magefile.go`
    - Remove docker:buildProd, docker:buildDev, docker:build, docker:push, docker:multiarch
    - Remove dev:start, dev:rebuild (Docker-based dev commands)
    - _Requirements: 9.6_

  - [x] 12.2 Update MCP server handlers to remove Docker operations
    - Update `magefiles/mcp-handlers.go` to remove Docker-related handlers
    - _Requirements: 9.6_

- [x] 13. Embed Default Configuration
  - [x] 13.1 Create embedded filesystem for default components
    - Use Go embed directive to include defaults/agent/, defaults/command/, defaults/skill/
    - Create extraction function to copy to Global_Config on install
    - _Requirements: 3.2_

- [x] 14. Update existing OpenCode package
  - [x] 14.1 Refactor `internal/opencode/executor.go` to remove Docker dependency
    - Remove Docker client usage
    - Update to use new ProcessManager
    - _Requirements: 9.1_

  - [x] 14.2 Update `internal/opencode/mapper.go` if needed
    - Review and update any Docker-related mappings
    - _Requirements: 9.1_

  - [x] 14.3 Update `internal/opencode/output.go` if needed
    - Review and update any Docker-related output handling
    - _Requirements: 9.1_

- [x] 15. Final checkpoint - Run full test suite
  - Ensure all tests pass, ask the user if questions arise.

- [x] 16. Update Documentation
  - [x] 16.1 Update README.md for native binary architecture
    - Update installation instructions
    - Update usage examples
    - Remove Docker references
    - _Requirements: 9.5_

  - [x] 16.2 Update docs/QUICKSTART.md
    - Update getting started guide
    - Remove Docker prerequisites
    - _Requirements: 9.5_

  - [x] 16.3 Update docs/CONFIGURATION.md
    - Document Global_Config and Workspace_Config
    - Document environment variables
    - _Requirements: 9.5_

  - [x] 16.4 Update docs/USERGUIDE.md
    - Update command reference
    - Remove Docker-specific sections
    - _Requirements: 9.5_

## Notes

- All tasks are required for comprehensive testing
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases
