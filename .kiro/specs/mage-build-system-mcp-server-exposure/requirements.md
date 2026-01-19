# Requirements Document

## Introduction

This document specifies the requirements for exposing the Mage build system targets via a dedicated Model Context Protocol (MCP) server implemented entirely within the `magefiles/` directory. The feature will provide comprehensive access to all Mage build targets through standardized MCP tools while maintaining complete isolation from the main codebase. This will enable AI assistants to perform complete build automation workflows, from compilation and testing to release management, through the MCP protocol.

**Critical Design Principle: Build System Isolation**

The MCP server implementation must be completely encapsulated within the `magefiles/` directory to ensure that broken builds in the main codebase do not prevent access to build tools. This prevents the chicken-and-egg problem where build failures would render the build system itself inaccessible through the MCP interface.

The implementation will be a standalone MCP server located in `magefiles/mcp-server.go` that communicates with Mage targets via CLI execution rather than Go imports. The server will use the `//go:build mage` build tag and maintain minimal external dependencies (only standard library, Mage, and MCP protocol libraries).

The primary goal is to create a reliable bridge between AI assistants and the KodeOps build system that remains functional regardless of the main codebase state, allowing for automated development workflows, CI/CD operations, and release management through natural language interactions.

This specification focuses on implementing a self-contained MCP server with proper isolation, parameter handling, error management, and execution environment configuration.

## Glossary

- **Mage_Target**: A build automation function defined in the `magefiles/magefile.go` file, organized into namespaces (e.g., `Build.Binary`, `Test.Unit`, `Docker.BuildProd`).
- **MCP_Tool**: A callable function exposed through the Model Context Protocol that AI assistants can invoke to perform specific build operations.
- **Tool_Registry**: The internal component responsible for mapping Mage targets to MCP tools with their schemas, parameters, and execution handlers.
- **Namespace_Tool**: An MCP tool that corresponds to a specific Mage namespace function (e.g., `build_binary` maps to `Build.Binary`).
- **Parameter_Schema**: JSON schema definition that describes the input parameters required for a specific MCP tool.
- **Execution_Environment**: The runtime context in which Mage targets are executed, including working directory, environment variables, and timeout settings.
- **Tool_Handler**: The function responsible for validating parameters, executing the corresponding Mage target, and formatting the response.
- **Build_Namespace**: The collection of Mage targets related to binary compilation and artifact management.
- **Test_Namespace**: The collection of Mage targets related to running various types of tests and generating coverage reports.
- **Lint_Namespace**: The collection of Mage targets related to code quality checks and formatting.
- **Docker_Namespace**: The collection of Mage targets related to container image building and management.
- **Release_Namespace**: The collection of Mage targets related to release preparation, validation, and publishing.
- **Dev_Namespace**: The collection of Mage targets related to development environment setup and container management.

## Requirements

### Requirement 1: Complete Build Namespace Coverage

**User Story:** As an AI assistant, I want to access all build-related Mage targets through MCP tools, so that I can perform complete build workflows for users.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `build_binary` tool that maps to the `Build.Binary` Mage target.
2. THE Tool_Registry SHALL expose a `build_all` tool that maps to the `Build.All` Mage target.
3. THE Tool_Registry SHALL expose a `build_clean` tool that maps to the `Build.Clean` Mage target.
4. WHEN a Build_Namespace tool is invoked, THE MCP_Server SHALL execute the corresponding Mage target with proper error handling.
5. WHEN a Build_Namespace tool succeeds, THE MCP_Server SHALL return the build output as text content.
6. WHEN a Build_Namespace tool fails, THE MCP_Server SHALL return an error result with the failure message and any available output.

### Requirement 2: Complete Test Namespace Coverage

**User Story:** As an AI assistant, I want to access all testing Mage targets through MCP tools, so that I can run comprehensive test suites for users.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `test_unit` tool that maps to the `Test.Unit` Mage target.
2. THE Tool_Registry SHALL expose a `test_integration` tool that maps to the `Test.Integration` Mage target.
3. THE Tool_Registry SHALL expose a `test_property` tool that maps to the `Test.Property` Mage target.
4. THE Tool_Registry SHALL expose a `test_coverage` tool that maps to the `Test.Coverage` Mage target.
5. THE Tool_Registry SHALL expose a `test_all` tool that maps to the `Test.All` Mage target.
6. THE Tool_Registry SHALL expose a `test_container` tool that maps to the `Test.Container` Mage target.
7. WHEN a Test_Namespace tool is invoked, THE MCP_Server SHALL return test output including pass/fail status and any generated artifacts.

### Requirement 3: Complete Lint Namespace Coverage

**User Story:** As an AI assistant, I want to access all code quality Mage targets through MCP tools, so that I can ensure code meets quality standards.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `lint_check` tool that maps to the `Lint.Check` Mage target.
2. THE Tool_Registry SHALL expose a `lint_fmt` tool that maps to the `Lint.Fmt` Mage target.
3. THE Tool_Registry SHALL expose a `lint_sanity` tool that maps to the `Lint.Sanity` Mage target.
4. WHEN a Lint_Namespace tool is invoked, THE MCP_Server SHALL return lint output including any violations found and formatting changes made.

### Requirement 4: Complete Docker Namespace Coverage

**User Story:** As an AI assistant, I want to access all Docker-related Mage targets through MCP tools, so that I can manage container images for users.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `docker_build_prod` tool that maps to the `Docker.BuildProd` Mage target.
2. THE Tool_Registry SHALL expose a `docker_build_dev` tool that maps to the `Docker.BuildDev` Mage target.
3. THE Tool_Registry SHALL expose a `docker_build` tool that maps to the `Docker.Build` Mage target.
4. THE Tool_Registry SHALL expose a `docker_push` tool that maps to the `Docker.Push` Mage target.
5. THE Tool_Registry SHALL expose a `docker_multiarch` tool that maps to the `Docker.Multiarch` Mage target.
6. WHEN a Docker_Namespace tool is invoked, THE MCP_Server SHALL return Docker command output including image IDs and push status.

### Requirement 5: Complete Release Namespace Coverage

**User Story:** As an AI assistant, I want to access all release-related Mage targets through MCP tools, so that I can help users with release workflows.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `release_check` tool that maps to the `Release.Check` Mage target.
2. THE Tool_Registry SHALL expose a `release_dry` tool that maps to the `Release.Dry` Mage target.
3. THE Tool_Registry SHALL expose a `release_local` tool that maps to the `Release.Local` Mage target.
4. THE Tool_Registry SHALL expose a `release_full` tool that maps to the `Release.Full` Mage target.
5. THE Tool_Registry SHALL expose a `release_publish` tool that maps to the `Release.Publish` Mage target.
6. THE Tool_Registry SHALL expose a `release_e2e` tool that maps to the `Release.E2E` Mage target.
7. THE `release_publish` tool SHALL require a `version` string parameter that is passed to the Mage target.
8. WHEN the `release_e2e` tool is invoked, THE MCP_Server SHALL handle the extended execution time required for end-to-end validation.

### Requirement 6: Development Namespace Coverage

**User Story:** As an AI assistant, I want to access development environment Mage targets through MCP tools, so that I can help users set up and manage their development environment.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `dev_start` tool that maps to the `Dev.Start` Mage target.
2. THE Tool_Registry SHALL expose a `dev_rebuild` tool that maps to the `Dev.Rebuild` Mage target.
3. WHEN a Dev_Namespace tool is invoked, THE MCP_Server SHALL return container startup status and any relevant connection information.

### Requirement 7: Setup and CI Tool Coverage

**User Story:** As an AI assistant, I want to access setup and CI Mage targets through MCP tools, so that I can help users configure their environment and run CI workflows.

#### Acceptance Criteria

1. THE Tool_Registry SHALL expose a `setup` tool that maps to the `Setup` Mage target.
2. THE Tool_Registry SHALL expose a `ci` tool that maps to the `CI` Mage target.
3. WHEN the `setup` tool is invoked, THE MCP_Server SHALL return installation progress and dependency status.
4. WHEN the `ci` tool is invoked, THE MCP_Server SHALL return the combined output of all CI pipeline steps.

### Requirement 8: Parameter Validation and Schema Generation

**User Story:** As an AI assistant, I want accurate tool schemas with proper parameter validation, so that I can correctly invoke tools with the right parameters.

#### Acceptance Criteria

1. WHEN the MCP_Server receives a `tools/list` request, THE MCP_Server SHALL return all Mage-based tools with their complete schemas.
2. FOR ALL tools, THE Tool_Registry SHALL provide descriptive names that clearly indicate their purpose and corresponding Mage target.
3. FOR ALL tools with parameters, THE Tool_Registry SHALL provide JSON schema definitions that specify parameter types, descriptions, and requirements.
4. THE `release_publish` tool SHALL define a required `version` parameter with type `string` and appropriate validation.
5. WHEN a tool is invoked with missing required parameters, THE MCP_Server SHALL return a validation error before attempting execution.
6. WHEN a tool is invoked with invalid parameter types, THE MCP_Server SHALL return a type validation error.

### Requirement 9: Execution Environment Management

**User Story:** As a developer, I want Mage targets to execute in the correct environment, so that builds and operations work correctly regardless of how they are invoked.

#### Acceptance Criteria

1. WHEN a Mage-based tool is executed, THE MCP_Server SHALL run the corresponding Mage target in the current working directory.
2. WHEN a Mage-based tool is executed, THE MCP_Server SHALL inherit all environment variables from the parent process.
3. WHEN a Mage-based tool is executed, THE MCP_Server SHALL capture both stdout and stderr from the Mage execution.
4. WHEN a Mage-based tool is executed, THE MCP_Server SHALL preserve the exit code from the Mage target execution.
5. IF a tool execution exceeds the 30-minute timeout, THEN THE MCP_Server SHALL terminate the process and return a timeout error.
6. WHEN the `release_e2e` tool is executed, THE MCP_Server SHALL allow for extended execution time up to 60 minutes due to the comprehensive validation process.

### Requirement 10: Error Handling and Output Formatting

**User Story:** As an AI assistant, I want clear error messages and properly formatted output, so that I can provide meaningful feedback to users.

#### Acceptance Criteria

1. WHEN a Mage target succeeds, THE MCP_Server SHALL return the complete output as formatted text content.
2. WHEN a Mage target fails with a non-zero exit code, THE MCP_Server SHALL return an error result that includes both the error message and any captured output.
3. WHEN a Mage target times out, THE MCP_Server SHALL return a timeout error that specifies the duration limit.
4. WHEN a Mage target is canceled, THE MCP_Server SHALL return a cancellation error.
5. WHEN the Mage binary is not found or cannot be executed, THE MCP_Server SHALL return a clear error indicating the execution environment issue.
6. FOR ALL error responses, THE MCP_Server SHALL preserve any partial output that was captured before the error occurred.

### Requirement 11: Tool Discovery and Documentation

**User Story:** As an AI assistant, I want comprehensive tool documentation, so that I can understand what each tool does and how to use it effectively.

#### Acceptance Criteria

1. FOR ALL Mage-based tools, THE Tool_Registry SHALL provide descriptions that explain the tool's purpose and expected behavior.
2. FOR ALL Mage-based tools, THE Tool_Registry SHALL indicate which Mage target the tool corresponds to.
3. FOR ALL tools with parameters, THE Tool_Registry SHALL provide parameter descriptions that explain their purpose and expected values.
4. THE tool descriptions SHALL match the functionality described in the Mage target comments and documentation.
5. WHEN listing tools, THE MCP_Server SHALL organize tools by their namespace (build, test, lint, docker, release, dev) for better discoverability.

### Requirement 12: Build System Isolation and Independence

**User Story:** As a developer, I want the Mage MCP server to remain functional even when the main codebase has build failures, so that I can use build tools to fix broken builds.

#### Acceptance Criteria

1. THE MCP server SHALL be implemented entirely within the `magefiles/` directory using the file `magefiles/mcp-server.go`.
2. THE MCP server implementation SHALL use the `//go:build mage` build tag for proper isolation.
3. THE MCP server SHALL NOT import any packages from the main codebase (no imports from `internal/`, `cmd/`, or other project packages).
4. THE MCP server SHALL only depend on standard library, Mage framework, and MCP protocol libraries.
5. THE MCP server SHALL execute Mage targets via CLI commands rather than direct Go function calls.
6. WHEN the main codebase has compilation errors, THE MCP server SHALL remain buildable and functional.
7. THE MCP server SHALL be startable using `mage -f magefiles/mcp-server.go` without requiring the main codebase to compile.

### Requirement 13: Standalone MCP Server Implementation

**User Story:** As a developer, I want a standalone MCP server that communicates with Mage via CLI, so that build tools are always available regardless of codebase state.

#### Acceptance Criteria

1. THE MCP server SHALL implement the complete MCP protocol independently using available Go MCP libraries.
2. THE MCP server SHALL register all Mage-based tools without relying on existing MCP infrastructure patterns.
3. THE MCP server SHALL use stdio transport for MCP communication.
4. THE MCP server SHALL execute Mage targets by invoking `mage <target>` as subprocess commands.
5. THE MCP server SHALL handle tool parameter validation independently using JSON schema validation.
6. THE MCP server SHALL format all responses according to MCP protocol standards without external dependencies.

## Assumptions

1. **Build System Isolation**: The MCP server implementation will be completely isolated within the `magefiles/` directory to ensure availability during main codebase build failures.

2. **Mage Binary Availability**: The `mage` binary is available in the system PATH when the MCP server is running, as this is required for executing Mage targets via CLI.

3. **Working Directory Context**: The MCP server will be started from the repository root directory containing a valid `magefiles/magefile.go` file, ensuring Mage targets can be discovered and executed.

4. **Environment Variable Inheritance**: The MCP server process will inherit environment variables from its parent process, ensuring build operations have access to necessary configuration (e.g., `GOPATH`, `GOOS`, `GOARCH`).

5. **Tool Naming Convention**: Tool names will use underscore separation (e.g., `build_binary`) for consistency and clarity.

6. **Parameter Passing**: Mage targets that accept parameters will receive them as command-line arguments via subprocess execution.

7. **Timeout Requirements**: Most Mage targets will complete within the default 30-minute timeout, with the exception of `release_e2e` which requires extended time for comprehensive validation.

8. **MCP Protocol Libraries**: Go libraries for implementing MCP protocol servers are available and can be included as dependencies in the isolated magefiles module.

9. **Development Environment**: The feature will be developed and tested in an environment where all Mage targets can be successfully executed, including Docker operations and release workflows.

10. **CLI Execution Model**: All Mage target execution will occur through CLI subprocess invocation rather than direct Go function calls to maintain isolation.