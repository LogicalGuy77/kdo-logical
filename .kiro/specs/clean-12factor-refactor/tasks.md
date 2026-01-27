# Implementation Plan: CLEAN and 12-Factor Architecture Refactor

## Overview

This implementation plan refactors the kdo codebase to conform with CLEAN architecture and 12-Factor App principles. The refactoring is incremental—each task builds on previous tasks and maintains a working codebase throughout.

## Tasks

- [x] 1. Create Entities Layer
  - [x] 1.1 Create domain error types in `internal/entities/errors.go`
    - Define ValidationError, NotFoundError, CapacityError types
    - Implement Error() method for each type
    - Define domain constants (MaxTitleLength, MaxSessionIssues, etc.)
    - _Requirements: 1.2_

  - [x] 1.2 Create Container entity in `internal/entities/container.go`
    - Define ContainerState and ContainerMode types
    - Define Container struct with ID, Name, Image, State, Mode, CreatedAt, Ports, Mounts
    - Define PortMapping and MountMapping structs
    - Implement IsRunning(), IsManaged(), Validate() methods
    - _Requirements: 1.3_

  - [x] 1.3 Create Lesson entity in `internal/entities/lesson.go`
    - Move Lesson struct from internal/memory/lesson.go
    - Implement Validate() with all field constraints
    - Implement WordCount() method
    - Implement Equal() for testing
    - _Requirements: 1.4_

  - [x] 1.4 Create Issue entity in `internal/entities/issue.go`
    - Move Issue struct from internal/memory/issue.go
    - Implement Validate() with all field constraints
    - Implement ToLesson() conversion method
    - Implement Equal() for testing
    - _Requirements: 1.5_

  - [x] 1.5 Create Session entity in `internal/entities/session.go`
    - Define Session struct with ID, RepoKey, Issues, CreatedAt, UpdatedAt
    - Implement AddIssue(), FindIssue(), RemoveIssue() methods
    - Enforce MaxSessionIssues constraint
    - _Requirements: 1.6_

  - [x] 1.6 Write property tests for entity validation
    - **Property 1: Entity Validation Consistency**
    - **Validates: Requirements 1.2, 1.3, 1.4, 1.5, 1.6**

- [x] 2. Checkpoint - Entities Layer Complete
  - Ensure all tests pass, ask the user if questions arise.

- [x] 3. Create Port Interfaces
  - [x] 3.1 Create ContainerRepository port in `internal/usecases/ports/container.go`
    - Define Create, Start, Stop, Remove, Get, List, GetRunning methods
    - Define CreateContainerInput struct using domain types
    - _Requirements: 3.1, 3.6_

  - [x] 3.2 Create ConfigProvider port in `internal/usecases/ports/config.go`
    - Define GetString, GetInt, GetBool, IsSet methods
    - _Requirements: 3.2, 3.6_

  - [x] 3.3 Create LessonStorage port in `internal/usecases/ports/lesson_storage.go`
    - Define Add, List, Remove, Find, Stats methods
    - Define StorageStats struct
    - _Requirements: 3.3, 3.6_

  - [x] 3.4 Create SessionStorage port in `internal/usecases/ports/session_storage.go`
    - Define Load, Save methods
    - _Requirements: 3.4, 3.6_

  - [x] 3.5 Write static analysis test for port interface types
    - **Property 4: Port Interface Domain Types**
    - **Validates: Requirements 3.6**

- [x] 4. Create Container Use Cases
  - [x] 4.1 Create StartUseCase in `internal/usecases/container/start.go`
    - Define StartInput and StartOutput structs
    - Implement Execute() method with container lifecycle logic
    - Handle existing container reuse vs. new container creation
    - _Requirements: 2.3, 2.7_

  - [x] 4.2 Create StopUseCase in `internal/usecases/container/stop.go`
    - Define StopInput struct
    - Implement Execute() method
    - _Requirements: 2.3_

  - [x] 4.3 Create ListUseCase in `internal/usecases/container/list.go`
    - Define ListInput and ListOutput structs
    - Implement Execute() method
    - _Requirements: 2.3_

  - [x] 4.4 Create EnsureUseCase in `internal/usecases/container/ensure.go`
    - Define EnsureInput and EnsureOutput structs
    - Implement Execute() method with singleton pattern
    - _Requirements: 2.3_

  - [x] 4.5 Write property tests for container use cases
    - **Property 3: Use Case Orchestration Correctness**
    - **Validates: Requirements 2.3, 2.7**

- [x] 5. Create Lesson and Session Use Cases
  - [x] 5.1 Create AddLessonUseCase in `internal/usecases/lesson/add.go`
    - Implement Execute() with validation
    - _Requirements: 2.4_

  - [x] 5.2 Create ListLessonsUseCase in `internal/usecases/lesson/list.go`
    - Implement Execute() method
    - _Requirements: 2.4_

  - [x] 5.3 Create RememberIssueUseCase in `internal/usecases/session/remember.go`
    - Implement Execute() with validation and session update
    - _Requirements: 2.5_

  - [x] 5.4 Create PromoteIssueUseCase in `internal/usecases/session/promote.go`
    - Implement Execute() with issue-to-lesson conversion
    - _Requirements: 2.5_

  - [x] 5.5 Write property tests for lesson and session use cases
    - **Property 3: Use Case Orchestration Correctness**
    - **Validates: Requirements 2.4, 2.5**

- [x] 6. Checkpoint - Use Cases Layer Complete
  - Ensure all tests pass, ask the user if questions arise.

- [x] 7. Create Docker Adapter
  - [x] 7.1 Create Mapper in `internal/adapters/docker/mapper.go`
    - Implement ToDockerConfig() for domain → Docker conversion
    - Implement ToEntity() for Docker → domain conversion
    - Implement ToEntities() for batch conversion
    - _Requirements: 4.5, 4.6_

  - [x] 7.2 Create ContainerAdapter in `internal/adapters/docker/container.go`
    - Implement ContainerRepository interface
    - Use Mapper for type conversions
    - Wrap Docker SDK errors with context
    - _Requirements: 4.1_

  - [x] 7.3 Refactor existing Docker client in `internal/adapters/docker/client.go`
    - Move from internal/docker/ to internal/adapters/docker/
    - Update imports throughout codebase
    - _Requirements: 4.1_

  - [x] 7.4 Write property tests for Docker mapper
    - **Property 5: Adapter Mapping Round-Trip**
    - **Validates: Requirements 4.5, 4.6**

- [x] 8. Create Config Adapter
  - [x] 8.1 Create ViperAdapter in `internal/adapters/config/viper.go`
    - Implement ConfigProvider interface
    - Delegate to viper package
    - _Requirements: 4.2_

  - [x] 8.2 Create environment helpers in `internal/adapters/config/env.go`
    - Implement GetEnvWithDefault() helper
    - Implement RequireEnv() helper with fail-fast
    - _Requirements: 6.1, 6.2, 6.6_

  - [x] 8.3 Write property tests for config adapter
    - **Property 9: Environment Configuration**
    - **Validates: Requirements 6.1, 6.2, 6.4**

- [x] 9. Create Storage Adapters
  - [x] 9.1 Create FileLessonStorage in `internal/adapters/storage/lesson_file.go`
    - Implement LessonStorage interface
    - Move markdown parsing from internal/memory/
    - _Requirements: 4.3_

  - [x] 9.2 Create FileSessionStorage in `internal/adapters/storage/session_file.go`
    - Implement SessionStorage interface
    - Move JSON handling from internal/memory/
    - _Requirements: 4.4_

  - [x] 9.3 Write property tests for storage adapters
    - **Property 5: Adapter Mapping Round-Trip**
    - **Validates: Requirements 4.5, 4.6**

- [x] 10. Checkpoint - Adapters Layer Complete
  - Ensure all tests pass, ask the user if questions arise.

- [x] 11. Create CLI Handlers
  - [x] 11.1 Create StartHandler in `internal/adapters/cli/start.go`
    - Implement Handle() method (< 20 lines)
    - Map CLI args to use case input
    - Map use case output to CLI output
    - _Requirements: 5.1, 5.2, 5.6_

  - [x] 11.2 Create StopHandler in `internal/adapters/cli/stop.go`
    - Implement Handle() method (< 20 lines)
    - _Requirements: 5.1, 5.2, 5.6_

  - [x] 11.3 Create StatusHandler in `internal/adapters/cli/status.go`
    - Implement Handle() method (< 20 lines)
    - _Requirements: 5.1, 5.2, 5.6_

  - [x] 11.4 Create LessonHandler in `internal/adapters/cli/lesson.go`
    - Implement handlers for add, list, remove, promote
    - _Requirements: 5.1, 5.2, 5.6_

  - [x] 11.5 Create error translator in `internal/adapters/cli/errors.go`
    - Map domain errors to user-friendly messages
    - _Requirements: 5.5_

  - [x] 11.6 Write property tests for CLI handlers
    - **Property 6: CLI Argument Translation**
    - **Property 7: CLI Result Translation**
    - **Property 8: CLI Error Translation**
    - **Validates: Requirements 5.1, 5.2, 5.5**

- [x] 12. Refactor cmd/kdo Commands
  - [x] 12.1 Refactor start.go to use StartHandler
    - Wire dependencies (Docker adapter, config adapter, use case, handler)
    - Remove business logic from command
    - _Requirements: 5.4_

  - [x] 12.2 Refactor stop.go to use StopHandler
    - Wire dependencies
    - Remove business logic from command
    - _Requirements: 5.4_

  - [x] 12.3 Refactor status.go to use StatusHandler
    - Wire dependencies
    - Remove business logic from command
    - _Requirements: 5.4_

  - [x] 12.4 Refactor lesson.go to use LessonHandler
    - Wire dependencies
    - Remove business logic from command
    - _Requirements: 5.4_

  - [x] 12.5 Write integration tests for refactored commands
    - Test end-to-end command execution
    - _Requirements: 5.1, 5.2_

- [x] 13. Checkpoint - CLI Layer Complete
  - Ensure all tests pass, ask the user if questions arise.

- [x] 14. Implement 12-Factor Compliance
  - [x] 14.1 Audit and fix configuration handling
    - Ensure all config comes from environment variables
    - Add defaults for all optional config
    - Document all environment variables
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5_

  - [x] 14.2 Audit and fix backing service access
    - Ensure Docker daemon accessed via environment config
    - Ensure APIs accessed via environment config
    - _Requirements: 7.1, 7.2, 7.4_

  - [x] 14.3 Audit and fix stateless execution
    - Remove any global state
    - Ensure fresh client creation per command
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_

  - [x] 14.4 Audit and fix output routing
    - Ensure info to stdout, errors to stderr
    - Remove any file-based logging
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5_

  - [x] 14.5 Audit and fix exit codes
    - Ensure correct exit codes for all scenarios
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5_

  - [x] 14.6 Write property tests for 12-Factor compliance
    - **Property 9: Environment Configuration**
    - **Property 10: Backing Service Error Handling**
    - **Property 11: Stateless Execution**
    - **Property 12: Output Stream Routing**
    - **Property 13: Exit Code Correctness**
    - **Validates: Requirements 6.1-6.6, 7.3, 8.1, 8.4, 9.1-9.4, 10.1-10.5**

- [x] 15. Implement Startup and Shutdown
  - [x] 15.1 Optimize startup time
    - Lazy initialization where possible
    - Measure and ensure < 1 second startup
    - _Requirements: 12.1_

  - [x] 15.2 Implement graceful shutdown
    - Handle SIGTERM signal
    - Complete in-progress operations with timeout
    - Release all resources
    - _Requirements: 12.2, 12.3, 12.4, 12.5_

  - [x] 15.3 Write property tests for startup and shutdown
    - **Property 14: Startup Time**
    - **Property 15: Graceful Shutdown**
    - **Validates: Requirements 12.1, 12.3, 12.4, 12.5**

- [x] 16. Write Static Analysis Tests
  - [x] 16.1 Create dependency rule test in `test/structure_test.go`
    - Verify entities has no forbidden imports
    - Verify usecases has no forbidden imports
    - Verify adapters only imports ports from usecases
    - **Property 2: Dependency Rule Enforcement**
    - **Validates: Requirements 1.1, 2.8, 11.1, 11.2, 11.3**

- [x] 17. Cleanup and Migration
  - [x] 17.1 Remove deprecated packages
    - Remove internal/memory/ (moved to entities + adapters)
    - Remove internal/docker/ (moved to adapters/docker/)
    - Remove internal/config/ (moved to adapters/config/)
    - Update all imports
    - **BLOCKED**: See `.kiro/specs/clean-12factor-refactor/migration-status.md` for details
    - The deprecated packages are still actively used by 30+ files
    - Migration requires adding missing functionality to new adapters first

  - [x] 17.2 Update documentation
    - Update AGENTS.md with new structure
    - Update README.md architecture section

- [x] 18. Final Checkpoint
  - Ensure all tests pass, ask the user if questions arise.
  - Run full test suite: `mage test:all`
  - Run linter: `mage lint:check`
  - Verify CI passes

## Notes

- All tasks including property tests are required for comprehensive coverage
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases
- The refactoring is incremental—existing functionality is preserved throughout
