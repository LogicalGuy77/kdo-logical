# Requirements Document

## Introduction

This document specifies the requirements for integrating a built-in Model Context Protocol (MCP) server into the `kdo` binary. The MCP server will expose all Mage build targets as MCP tools, enabling AI assistants to interact with the KodeOps build system through the standardized MCP protocol. The implementation will use the `mark3labs/mcp-go` framework, the most popular Go MCP implementation with a clean, idiomatic API.

## Glossary

- **MCP_Server**: The Model Context Protocol server component embedded within the `kdo` binary that handles JSON-RPC communication over stdio.
- **MCP_Tool**: A callable function exposed through the MCP protocol that AI assistants can invoke to perform actions.
- **Mage_Target**: A build automation target defined in the `magefiles/magefile.go` file (e.g., `Build.Binary`, `Test.Unit`, `Docker.Build`).
- **Tool_Registry**: The internal component that maps Mage targets to MCP tools with their schemas and handlers.
- **Stdio_Transport**: The communication layer using standard input/output streams for MCP protocol messages.

## Requirements

### Requirement 1: MCP Server Command

**User Story:** As a developer, I want to start an MCP server from the `kdo` CLI, so that AI assistants can interact with the KodeOps build system.

#### Acceptance Criteria

1. WHEN a user runs `kdo mcp serve`, THE MCP_Server SHALL start and listen for JSON-RPC messages on stdio.
2. WHEN the MCP_Server starts, THE MCP_Server SHALL announce its capabilities including name "kdo" and version matching the CLI version.
3. WHEN the MCP_Server receives a SIGTERM or SIGINT signal, THE MCP_Server SHALL shut down gracefully within 5 seconds.
4. WHEN the MCP_Server encounters a fatal error during startup, THE MCP_Server SHALL exit with a non-zero exit code and log the error to stderr.
5. IF the `--verbose` flag is provided, THEN THE MCP_Server SHALL log debug information to stderr.

### Requirement 2: Build Namespace Tools

**User Story:** As an AI assistant, I want to invoke build targets through MCP, so that I can compile the `kdo` binary for users.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `build_binary` tool that compiles `kdo` for the current OS/architecture.
2. THE Tool_Registry SHALL expose a `build_all` tool that compiles `kdo` for all supported platforms.
3. THE Tool_Registry SHALL expose a `build_clean` tool that removes build artifacts.
4. WHEN a build tool is invoked, THE MCP_Server SHALL return the build output as text content.
5. WHEN a build tool fails, THE MCP_Server SHALL return an error result with the failure message.

### Requirement 3: Test Namespace Tools

**User Story:** As an AI assistant, I want to run tests through MCP, so that I can validate code changes for users.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `test_unit` tool that runs unit tests with race detection.
2. THE Tool_Registry SHALL expose a `test_integration` tool that runs integration tests.
3. THE Tool_Registry SHALL expose a `test_property` tool that runs property-based tests.
4. THE Tool_Registry SHALL expose a `test_coverage` tool that generates coverage reports.
5. THE Tool_Registry SHALL expose a `test_all` tool that runs all test types.
6. WHEN a test tool is invoked, THE MCP_Server SHALL return test output including pass/fail status.

### Requirement 4: Lint Namespace Tools

**User Story:** As an AI assistant, I want to run code quality checks through MCP, so that I can ensure code meets standards.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `lint_check` tool that runs golangci-lint.
2. THE Tool_Registry SHALL expose a `lint_fmt` tool that formats Go source files.
3. THE Tool_Registry SHALL expose a `lint_sanity` tool that runs fmt, lint, and unit tests.
4. WHEN a lint tool is invoked, THE MCP_Server SHALL return lint output including any violations found.

### Requirement 5: Docker Namespace Tools

**User Story:** As an AI assistant, I want to manage Docker images through MCP, so that I can build and push container images.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `docker_build_prod` tool that builds the production Docker image.
2. THE Tool_Registry SHALL expose a `docker_build_dev` tool that builds the development Docker image.
3. THE Tool_Registry SHALL expose a `docker_build` tool that builds both production and development images.
4. THE Tool_Registry SHALL expose a `docker_push` tool that pushes the production image to the registry.
5. THE Tool_Registry SHALL expose a `docker_multiarch` tool that builds and pushes multi-arch images.
6. WHEN a Docker tool is invoked, THE MCP_Server SHALL return the Docker command output.

### Requirement 6: Release Namespace Tools

**User Story:** As an AI assistant, I want to manage releases through MCP, so that I can help users with release workflows.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `release_check` tool that validates goreleaser configuration.
2. THE Tool_Registry SHALL expose a `release_dry` tool that performs a dry-run release build.
3. THE Tool_Registry SHALL expose a `release_local` tool that builds release artifacts locally.
4. THE Tool_Registry SHALL expose a `release_full` tool that builds all release artifacts.
5. WHEN a release tool is invoked, THE MCP_Server SHALL return the release command output.

### Requirement 7: Setup and CI Tools

**User Story:** As an AI assistant, I want to run setup and CI workflows through MCP, so that I can help users configure their environment.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `setup` tool that installs development dependencies.
2. THE Tool_Registry SHALL expose a `ci` tool that runs the full CI pipeline (lint, test, build).
3. WHEN the setup tool is invoked, THE MCP_Server SHALL return installation progress and status.
4. WHEN the CI tool is invoked, THE MCP_Server SHALL return the combined output of all CI steps.

### Requirement 8: Tool Schema Generation

**User Story:** As an AI assistant, I want accurate tool schemas, so that I can correctly invoke tools with proper parameters.

#### Acceptance Criteria

1. WHEN the MCP_Server receives a `tools/list` request, THE MCP_Server SHALL return all registered tools with their schemas.
2. FOR ALL tools, THE Tool_Registry SHALL provide a description explaining the tool's purpose.
3. FOR ALL tools with parameters, THE Tool_Registry SHALL provide JSON schema definitions for inputs.
4. THE `release_publish` tool SHALL require a `version` string parameter.
5. WHEN a tool is invoked with invalid parameters, THE MCP_Server SHALL return a validation error.

### Requirement 9: Tool Execution Environment

**User Story:** As a developer, I want tools to execute in the correct environment, so that builds work correctly.

#### Acceptance Criteria

1. WHEN a tool is executed, THE MCP_Server SHALL run the corresponding Mage target in the current working directory.
2. WHEN a tool is executed, THE MCP_Server SHALL inherit environment variables from the parent process.
3. WHEN a tool is executed, THE MCP_Server SHALL capture both stdout and stderr from the Mage target.
4. IF a tool execution times out after 30 minutes, THEN THE MCP_Server SHALL terminate the process and return a timeout error.

### Requirement 10: Protocol Compliance

**User Story:** As an MCP client developer, I want the server to comply with the MCP specification, so that standard clients work correctly.

#### Acceptance Criteria

1. THE MCP_Server SHALL implement MCP specification version 2024-11-05 or later.
2. THE MCP_Server SHALL respond to `initialize` requests with server capabilities.
3. THE MCP_Server SHALL respond to `tools/list` requests with the tool catalog.
4. THE MCP_Server SHALL respond to `tools/call` requests by executing the specified tool.
5. WHEN an unknown method is received, THE MCP_Server SHALL return a method-not-found error.
6. FOR ALL JSON-RPC responses, THE MCP_Server SHALL include the correct `id` from the request.
