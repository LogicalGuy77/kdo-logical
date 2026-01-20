# Requirements Document

## Introduction

This document specifies requirements for the Container Go Toolchain Sync feature, which enables the KodeOps container to automatically detect and synchronize its Go toolchain version with the mounted workspace's `go.mod` requirements. This ensures the container development environment matches what local developers would use, leveraging Go's native toolchain management capabilities.

## Glossary

- **Container**: The Docker container running KodeOps (either production or development mode)
- **Workspace**: The directory mounted at `/workspace` inside the container, typically the user's project repository
- **Toolchain**: The Go compiler and associated tools at a specific version (e.g., go1.24.12)
- **Entrypoint**: The shell script (`/entrypoint.sh`) that runs when the container starts
- **Go_Mod**: The `go.mod` file that specifies Go module dependencies and toolchain requirements
- **Toolchain_Directive**: The `toolchain` line in go.mod specifying the exact Go version to use (e.g., `toolchain go1.24.12`)
- **Go_Directive**: The `go` line in go.mod specifying the minimum Go version required (e.g., `go 1.24.0`)
- **Toolchain_Cache**: A persistent directory (`/root/.kdo/toolchains`) for storing downloaded Go toolchains
- **Base_Go_Version**: The Go version installed in the container image at build time (currently 1.23.4)

## Requirements

### Requirement 1: Toolchain Version Detection

**User Story:** As a developer, I want the container to automatically detect the required Go version from my workspace's go.mod, so that I don't have to manually configure the Go version.

#### Acceptance Criteria

1. WHEN the container starts with a workspace mounted at /workspace, THE Entrypoint SHALL check for the existence of `/workspace/go.mod`
2. WHEN `/workspace/go.mod` exists and contains a `toolchain` directive, THE Entrypoint SHALL extract the Go version from that directive
3. WHEN `/workspace/go.mod` exists but has no `toolchain` directive, THE Entrypoint SHALL extract the Go version from the `go` directive
4. WHEN `/workspace/go.mod` does not exist, THE Entrypoint SHALL use the Base_Go_Version installed in the container
5. IF the go.mod file exists but cannot be parsed, THEN THE Entrypoint SHALL log a warning and use the Base_Go_Version

### Requirement 2: Toolchain Download and Installation

**User Story:** As a developer, I want the container to automatically download and install the correct Go version, so that I can start working immediately without manual setup.

#### Acceptance Criteria

1. WHEN the detected Go version differs from the currently active Go version, THE Entrypoint SHALL download the required Go toolchain from the official Go download server
2. WHEN downloading a Go toolchain, THE Entrypoint SHALL store it in the Toolchain_Cache directory
3. WHEN a required Go toolchain already exists in the Toolchain_Cache, THE Entrypoint SHALL use the cached version without re-downloading
4. WHEN the Go toolchain download completes successfully, THE Entrypoint SHALL configure the PATH to use the new toolchain
5. IF the Go toolchain download fails, THEN THE Entrypoint SHALL log an error and fall back to the Base_Go_Version
6. WHEN using a cached or downloaded toolchain, THE Entrypoint SHALL verify the toolchain is functional by running `go version`

### Requirement 3: Toolchain Cache Persistence

**User Story:** As a developer, I want downloaded Go toolchains to persist across container restarts, so that container startup is fast after the first run.

#### Acceptance Criteria

1. THE Container SHALL store downloaded Go toolchains in `/root/.kdo/toolchains/`
2. WHEN the host mounts `~/.kdo` to `/root/.kdo`, THE Toolchain_Cache SHALL persist across container restarts
3. WHEN multiple Go versions are cached, THE Entrypoint SHALL only use the version matching the workspace requirements
4. THE Toolchain_Cache SHALL use a directory structure of `/root/.kdo/toolchains/go<version>/` for each cached version

### Requirement 4: Development Setup Execution

**User Story:** As a developer, I want the container to run standard development setup commands, so that my development environment is fully configured.

#### Acceptance Criteria

1. WHEN the Go toolchain is ready and `/workspace/magefiles/` exists, THE Entrypoint SHALL run `mage setup` to install development dependencies
2. WHEN `mage setup` is not available but `/workspace/Makefile` exists with a `setup` target, THE Entrypoint SHALL run `make setup`
3. IF the development setup command fails, THEN THE Entrypoint SHALL log a warning but continue container startup
4. WHEN no setup mechanism is detected, THE Entrypoint SHALL skip the setup step and continue normally

### Requirement 5: Status Reporting

**User Story:** As a developer, I want clear feedback about the Go toolchain status, so that I understand what version is being used and any issues that occurred.

#### Acceptance Criteria

1. WHEN the container starts, THE Entrypoint SHALL display the detected Go version requirement from go.mod
2. WHEN downloading a Go toolchain, THE Entrypoint SHALL display download progress information
3. WHEN the Go toolchain is ready, THE Entrypoint SHALL display the active Go version
4. IF any toolchain-related warnings or errors occur, THEN THE Entrypoint SHALL display them with clear context
5. WHEN using a cached toolchain, THE Entrypoint SHALL indicate that the cached version is being used

### Requirement 6: Architecture Support

**User Story:** As a developer using different CPU architectures, I want the container to download the correct Go toolchain for my platform, so that the toolchain works correctly.

#### Acceptance Criteria

1. WHEN downloading a Go toolchain, THE Entrypoint SHALL detect the container's CPU architecture (amd64 or arm64)
2. WHEN downloading a Go toolchain, THE Entrypoint SHALL download the Linux variant matching the detected architecture
3. IF the required architecture variant is not available, THEN THE Entrypoint SHALL log an error and fall back to the Base_Go_Version

### Requirement 7: Environment Variable Override

**User Story:** As a developer, I want to override the automatic Go version detection, so that I can test with specific Go versions when needed.

#### Acceptance Criteria

1. WHEN the `KDO_GO_VERSION` environment variable is set, THE Entrypoint SHALL use that version instead of detecting from go.mod
2. WHEN `KDO_GO_VERSION` is set to "base", THE Entrypoint SHALL use the Base_Go_Version without any detection or download
3. WHEN `KDO_GO_VERSION` is set to an invalid version format, THE Entrypoint SHALL log an error and fall back to automatic detection
