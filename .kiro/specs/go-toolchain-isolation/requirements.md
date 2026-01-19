# Requirements Document

## Introduction

This specification defines requirements for improving Go toolchain and project isolation in the KodeOps repository through direct environmental setup and configuration changes. The goal is to achieve clean, idiomatic, platform-independent Go toolchain isolation equivalent in spirit to Python's `.venv`, but implemented using Go-native mechanisms and best practices.

## Glossary

- **Go_Toolchain**: The specific version of the Go compiler and tools used for building the project, controlled by the `toolchain` directive in go.mod
- **Tool_Version**: The specific version of development tools (linters, formatters, etc.) pinned via `@version` syntax
- **Project_Isolation**: Ensuring dependencies and tools are contained within the project scope without global installations
- **Development_Tools**: Linters, formatters, generators, and other development utilities used in the build process
- **Zero_Magic_Setup**: A developer can clone the repo and run `go build ./...` without any manual tool installation
- **Reproducible_Build**: A build that produces identical results across different environments using the same source code

## Requirements

### Requirement 1: Go Toolchain Version Control

**User Story:** As a developer, I want the Go toolchain version to be automatically managed per project, so that all team members and CI systems use the same Go version for consistent builds.

#### Acceptance Criteria

1. THE go.mod file SHALL contain a `go X.Y` directive specifying the minimum Go version
2. THE go.mod file SHALL contain a `toolchain goX.Y.Z` directive specifying the exact toolchain version (for Go ≥ 1.21)
3. WHEN a developer runs `go build` on a clean machine, THE system SHALL automatically download the correct Go toolchain version
4. WHEN using `go run <tool>@<version>`, THE system SHALL use the Go toolchain version from go.mod, not a global installation
5. THE project SHALL provide verification commands to confirm Go version consistency

### Requirement 2: Development Tools Isolation

**User Story:** As a developer, I want development tools to be version-locked and isolated from global installations, so that all team members use the same tool versions without manual setup.

#### Acceptance Criteria

1. THE project SHALL include a `tools.go` file with `//go:build tools` build constraint
2. THE tools.go file SHALL import all required development tools as blank imports
3. THE go.mod file SHALL pin exact versions for all development tools
4. THE Makefile SHALL reference tools using `go run <module>@<version>` syntax, not global binaries
5. WHEN a developer runs make targets, THE system SHALL use project-pinned tool versions automatically

### Requirement 3: Makefile Tool Integration

**User Story:** As a developer, I want the Makefile to use isolated tools without assuming global installations, so that build commands work consistently across environments.

#### Acceptance Criteria

1. THE Makefile SHALL define tool variables using `go run <module>@<version>` pattern
2. THE Makefile SHALL include a verification target to check Go version consistency
3. THE Makefile SHALL NOT assume global tool installations exist
4. WHEN make targets execute, THE system SHALL display which Go version is being used
5. THE Makefile SHALL include a `tools` target to verify tool availability

### Requirement 4: CI/CD Integration

**User Story:** As a DevOps engineer, I want CI builds to use the same Go and tool versions as local development, so that CI results are consistent with local builds.

#### Acceptance Criteria

1. THE CI configuration SHALL use `go-version-file: 'go.mod'` instead of hardcoded Go versions
2. THE CI SHALL NOT manually install development tools
3. THE CI SHALL use the same make targets as local development
4. WHEN CI runs, THE system SHALL use the Go toolchain version specified in go.mod
5. THE CI SHALL cache Go modules for faster builds

### Requirement 5: Zero-Magic Developer Experience

**User Story:** As a new developer joining the project, I want to be able to build and test the project immediately after cloning, without manual tool installation or configuration.

#### Acceptance Criteria

1. WHEN a developer runs `git clone <repo> && cd <repo> && go build ./...`, THE system SHALL complete successfully on a clean machine
2. THE project SHALL NOT require manual installation of development tools
3. THE project documentation SHALL clearly state that no manual setup is required
4. WHEN build dependencies are missing, THE system SHALL provide clear error messages with automatic resolution
5. THE project SHALL work identically on macOS, Linux, and CI environments

### Requirement 6: Dependency Management

**User Story:** As a developer, I want all project dependencies to be explicitly declared and reproducible, so that builds are consistent across different environments.

#### Acceptance Criteria

1. THE go.mod file SHALL declare all direct dependencies with explicit version constraints
2. THE go.sum file SHALL contain cryptographic checksums for all dependencies
3. THE project SHALL NOT use vendoring unless explicitly required for air-gapped environments
4. THE project SHALL NOT rely on globally installed packages
5. WHEN dependencies change, THE system SHALL update both go.mod and go.sum files

### Requirement 7: Documentation and Verification

**User Story:** As a developer, I want clear documentation and verification commands, so that I can understand and validate the project setup.

#### Acceptance Criteria

1. THE README.md SHALL document the zero-magic setup process
2. THE project SHALL provide commands to verify Go version consistency
3. THE documentation SHALL explain how tool versions are controlled
4. THE project SHALL include troubleshooting information for common setup issues
5. THE verification commands SHALL confirm that local and CI environments match
