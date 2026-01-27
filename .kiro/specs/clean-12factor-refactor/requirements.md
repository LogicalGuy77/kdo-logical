# Requirements Document

## Introduction

This document specifies the requirements for refactoring the kdo codebase to fully conform with CLEAN architecture and 12-Factor App principles. The refactoring will establish clear architectural boundaries, improve testability, and ensure the codebase follows industry best practices for maintainable, scalable software.

## Glossary

- **Entity**: A domain object containing enterprise-wide business rules with no external dependencies
- **Use_Case**: Application-specific business logic that orchestrates entities and defines port interfaces
- **Port**: An interface defined in the use cases layer that abstracts external dependencies
- **Adapter**: An implementation of a port interface that handles external communication
- **Container**: A Docker container managed by kdo for running OpenCode
- **Lesson**: A persistent knowledge record stored in the repository
- **Issue**: An ephemeral debugging record stored in session memory
- **Session**: A unique execution context for AI agent interactions
- **Backing_Service**: Any external service accessed via network (Docker daemon, APIs)

## Requirements

### Requirement 1: Entity Layer Isolation

**User Story:** As a developer, I want domain entities to be pure business objects with no external dependencies, so that business rules are testable in isolation and reusable across different contexts.

#### Acceptance Criteria

1. THE Entity_Layer SHALL contain only domain models and business rules with zero external package imports
2. WHEN an Entity validates its state, THE Entity SHALL return domain-specific error types defined within the entities package
3. THE Container_Entity SHALL encapsulate container lifecycle state transitions and validation rules
4. THE Lesson_Entity SHALL encapsulate lesson validation rules including field constraints and word count limits
5. THE Issue_Entity SHALL encapsulate issue validation rules including field constraints and timestamp management
6. THE Session_Entity SHALL encapsulate session state and issue collection management
7. WHEN Entity methods are called, THE Entity SHALL NOT perform any I/O operations (file, network, database)

### Requirement 2: Use Case Layer Definition

**User Story:** As a developer, I want application logic encapsulated in use cases with clearly defined port interfaces, so that business workflows are independent of infrastructure concerns.

#### Acceptance Criteria

1. THE Use_Case_Layer SHALL define port interfaces for all external dependencies
2. WHEN a Use_Case requires external data, THE Use_Case SHALL access it through a port interface
3. THE Container_Use_Cases SHALL orchestrate container lifecycle operations (create, start, stop, remove, list)
4. THE Lesson_Use_Cases SHALL orchestrate lesson management operations (add, list, remove, find, promote)
5. THE Session_Use_Cases SHALL orchestrate session memory operations (remember, list, forget, detect)
6. THE MCP_Use_Cases SHALL orchestrate MCP tool execution and memory tool handling
7. WHEN a Use_Case completes, THE Use_Case SHALL return domain entities or domain-specific result types
8. THE Use_Case_Layer SHALL NOT import from the adapters or frameworks layers

### Requirement 3: Port Interface Design

**User Story:** As a developer, I want well-defined port interfaces that abstract external dependencies, so that implementations can be swapped without changing business logic.

#### Acceptance Criteria

1. THE Container_Repository_Port SHALL define methods for container CRUD operations
2. THE Config_Provider_Port SHALL define methods for reading configuration values
3. THE Lesson_Storage_Port SHALL define methods for persistent lesson storage
4. THE Session_Storage_Port SHALL define methods for ephemeral session storage
5. THE Docker_Client_Port SHALL define methods for Docker API interactions
6. WHEN a port interface is defined, THE Port SHALL use only domain types in its method signatures
7. THE Port interfaces SHALL be defined in the usecases/ports package

### Requirement 4: Adapter Implementation

**User Story:** As a developer, I want adapters that implement port interfaces and handle all external communication, so that infrastructure concerns are isolated from business logic.

#### Acceptance Criteria

1. THE Docker_Adapter SHALL implement the Container_Repository_Port and Docker_Client_Port interfaces
2. THE Config_Adapter SHALL implement the Config_Provider_Port interface using Viper
3. THE File_Lesson_Adapter SHALL implement the Lesson_Storage_Port interface
4. THE File_Session_Adapter SHALL implement the Session_Storage_Port interface
5. WHEN an Adapter receives external data, THE Adapter SHALL map it to domain types before returning
6. WHEN an Adapter sends data externally, THE Adapter SHALL map domain types to external formats
7. THE Adapter_Layer SHALL NOT contain business logic beyond data mapping

### Requirement 5: CLI Handler Refactoring

**User Story:** As a developer, I want CLI handlers to be thin translation layers that delegate to use cases, so that command handling is separated from business logic.

#### Acceptance Criteria

1. WHEN a CLI command is executed, THE Handler SHALL translate CLI arguments to use case input
2. WHEN a Use_Case returns, THE Handler SHALL translate the result to CLI output
3. THE CLI_Handler SHALL NOT contain business logic (validation, orchestration, decisions)
4. THE CLI_Handler SHALL use dependency injection to receive use case instances
5. WHEN an error occurs, THE Handler SHALL translate domain errors to user-friendly messages
6. THE CLI_Handler line count SHALL NOT exceed 20 lines per handler function

### Requirement 6: Environment-Based Configuration

**User Story:** As a developer, I want all configuration to come from environment variables with sensible defaults, so that the application follows 12-Factor principles.

#### Acceptance Criteria

1. THE System SHALL read all configuration from environment variables
2. WHEN an environment variable is not set, THE System SHALL use a documented default value
3. THE System SHALL NOT hardcode configuration values in source code
4. THE System SHALL support the KDO_ prefix for application-specific settings
5. THE System SHALL support standard names for external service credentials (OPENROUTER_API_KEY, GITHUB_TOKEN)
6. WHEN configuration is invalid, THE System SHALL fail fast with a descriptive error message

### Requirement 7: Backing Services as Attached Resources

**User Story:** As a developer, I want backing services treated as attached resources accessed via configuration, so that services can be swapped without code changes.

#### Acceptance Criteria

1. THE System SHALL access the Docker daemon via environment-configured connection
2. THE System SHALL access external APIs via environment-configured endpoints and credentials
3. WHEN a backing service is unavailable, THE System SHALL return a descriptive error
4. THE System SHALL NOT assume backing service locations are hardcoded
5. THE Backing_Service connections SHALL be established at runtime, not compile time

### Requirement 8: Stateless Process Execution

**User Story:** As a developer, I want each command invocation to be stateless, so that the application can scale and recover gracefully.

#### Acceptance Criteria

1. WHEN a CLI command executes, THE Process SHALL NOT rely on in-memory state from previous invocations
2. THE System SHALL NOT cache data in global variables between command executions
3. WHEN state persistence is needed, THE System SHALL use backing services (files, containers)
4. THE Docker_Client SHALL be created fresh for each command execution
5. THE System SHALL NOT use singleton patterns that persist state across invocations

### Requirement 9: Stream-Based Logging

**User Story:** As a developer, I want all output written to stdout/stderr, so that logs can be captured and routed by the execution environment.

#### Acceptance Criteria

1. THE System SHALL write all informational output to stdout
2. THE System SHALL write all error output to stderr
3. THE System SHALL NOT write to log files directly
4. WHEN verbose mode is enabled, THE System SHALL write debug information to stdout
5. THE System SHALL NOT use logging frameworks that write to files by default

### Requirement 10: Proper Exit Codes

**User Story:** As a developer, I want proper exit codes for all command outcomes, so that scripts and CI/CD pipelines can detect success or failure.

#### Acceptance Criteria

1. WHEN a command succeeds, THE System SHALL exit with code 0
2. WHEN a command fails due to user error, THE System SHALL exit with code 2
3. WHEN a command fails due to system error, THE System SHALL exit with code 1
4. THE System SHALL NOT exit with code 0 when an error occurs
5. WHEN multiple errors occur, THE System SHALL exit with the most severe error code

### Requirement 11: Dependency Inversion

**User Story:** As a developer, I want dependencies to point inward toward higher-level policies, so that the architecture supports testability and flexibility.

#### Acceptance Criteria

1. THE Entity_Layer SHALL NOT import from Use_Case, Adapter, or Framework layers
2. THE Use_Case_Layer SHALL NOT import from Adapter or Framework layers
3. THE Adapter_Layer SHALL import from Use_Case_Layer only for port interfaces
4. THE Framework_Layer SHALL wire dependencies using dependency injection
5. WHEN a layer needs functionality from an outer layer, THE Layer SHALL define a port interface

### Requirement 12: Fast Startup and Graceful Shutdown

**User Story:** As a developer, I want the application to start quickly and shut down gracefully, so that it behaves well in containerized and automated environments.

#### Acceptance Criteria

1. THE System SHALL start and be ready to execute commands within 1 second
2. WHEN SIGTERM is received, THE System SHALL initiate graceful shutdown
3. WHEN shutting down, THE System SHALL complete in-progress operations or timeout after 10 seconds
4. THE System SHALL release all resources (connections, file handles) on shutdown
5. THE System SHALL NOT leave orphaned processes or connections after shutdown
