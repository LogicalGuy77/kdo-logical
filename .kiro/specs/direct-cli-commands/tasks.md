# Implementation Plan: Direct CLI Commands

## Overview

This implementation plan breaks down the direct CLI commands feature into discrete coding tasks. The approach is incremental: first establish the core infrastructure (command mapper, executor), then implement command groups, and finally add output handling and error management.

## Tasks

- [x] 1. Create command mapper and executor infrastructure
  - [x] 1.1 Create `internal/opencode/mapper.go` with CommandMapping struct and mapping functions
    - Define CommandMapping struct with Group, Name, SlashCmd, Args, Description fields
    - Implement GetMapping(group, name) function
    - Implement ListMappings(group) function
    - Define all 20 command mappings (8 SDLC, 9 dev, 3 reports)
    - _Requirements: 1.2-1.9, 2.2-2.9, 3.2-3.4_
  
  - [x] 1.2 Write property test for command mapper
    - **Property 1: Command Mapping Correctness**
    - **Validates: Requirements 1.2-1.9, 2.2-2.9, 3.2-3.4**
  
  - [x] 1.3 Create `internal/opencode/executor.go` with Executor interface and implementation
    - Define ExecuteOptions struct
    - Define Executor interface with Execute and GetSessionID methods
    - Implement NewExecutor constructor
    - Implement Execute method that builds and runs OpenCode command
    - _Requirements: 1.2, 2.3, 3.2, 4.2_

- [x] 2. Extend Docker client for command execution
  - [x] 2.1 Add RunCommand method to `internal/docker/client.go`
    - Implement docker exec wrapper for running commands in container
    - Support streaming output via io.Writer
    - Handle TTY allocation for interactive commands
    - _Requirements: 4.2, 5.1_
  
  - [x] 2.2 Add EnsureContainer method to `internal/docker/client.go`
    - Check for existing running KDO container
    - Start new container if none running
    - Return container ID and whether it was newly started
    - _Requirements: 4.1, 4.2, 4.3_
  
  - [x] 2.3 Add GetRunningKDOContainer method to `internal/docker/client.go`
    - Query for running containers with KDO label
    - Return first matching container or nil
    - _Requirements: 4.1, 4.2_
  
  - [x] 2.4 Write property test for container singleton
    - **Property 2: Container Singleton Invariant**
    - **Validates: Requirements 4.1, 4.2, 4.8**

- [x] 3. Checkpoint - Ensure infrastructure tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 4. Implement SDLC command group
  - [x] 4.1 Create `cmd/kdo/sdlc.go` with sdlc parent command
    - Define sdlcCmd with Use, Short, Long descriptions
    - Add to rootCmd in init()
    - _Requirements: 1.1_
  
  - [x] 4.2 Implement prfaq subcommand
    - Accept idea argument (required)
    - Call executor with /sdlc/prfaq command
    - _Requirements: 1.2_
  
  - [x] 4.3 Implement concept subcommand
    - Accept idea argument (required)
    - Call executor with /sdlc/concept command
    - _Requirements: 1.3_
  
  - [x] 4.4 Implement persona subcommand
    - Accept description argument (required)
    - Call executor with /sdlc/persona command
    - _Requirements: 1.4_
  
  - [x] 4.5 Implement usecase subcommand
    - Accept description argument (required)
    - Call executor with /sdlc/usecase command
    - _Requirements: 1.5_
  
  - [x] 4.6 Implement hla, hld, lld, roadmap subcommands
    - No arguments required
    - Call executor with respective /sdlc/* commands
    - _Requirements: 1.6, 1.7, 1.8, 1.9_
  
  - [x] 4.7 Write unit tests for SDLC commands
    - Test argument parsing
    - Test help output
    - _Requirements: 9.1_

- [x] 5. Implement dev command group
  - [x] 5.1 Create `cmd/kdo/dev.go` with dev parent command
    - Define devCmd with Use, Short, Long descriptions
    - Add to rootCmd in init()
    - _Requirements: 2.1_
  
  - [x] 5.2 Implement tasks subcommand
    - No arguments required
    - Call executor with /dev/tasks command
    - _Requirements: 2.2_
  
  - [x] 5.3 Implement implement subcommand
    - Accept task-id and feature arguments (required)
    - Call executor with /dev/implement command
    - _Requirements: 2.3_
  
  - [x] 5.4 Implement implement-all subcommand
    - Accept feature argument (required)
    - Call executor with /dev/implement-all command
    - _Requirements: 2.4_
  
  - [x] 5.5 Implement review, design, spec, feature, status subcommands
    - Handle arguments as specified in requirements
    - Call executor with respective /dev/* commands
    - _Requirements: 2.5, 2.6, 2.7, 2.8, 2.9_
  
  - [x] 5.6 Write unit tests for dev commands
    - Test argument parsing
    - Test help output
    - _Requirements: 9.2_

- [x] 6. Implement reports command group
  - [x] 6.1 Create `cmd/kdo/reports.go` with reports parent command
    - Define reportsCmd with Use, Short, Long descriptions
    - Add to rootCmd in init()
    - _Requirements: 3.1_
  
  - [x] 6.2 Implement wbr, mbr, qbr subcommands
    - No arguments required
    - Call executor with respective /reports/* commands
    - _Requirements: 3.2, 3.3, 3.4_
  
  - [x] 6.3 Write unit tests for reports commands
    - Test help output
    - _Requirements: 9.3_

- [x] 7. Checkpoint - Ensure command groups work
  - Ensure all tests pass, ask the user if questions arise.

- [x] 8. Implement output handling
  - [x] 8.1 Create `internal/opencode/output.go` with OutputHandler
    - Implement streaming output to stdout
    - Implement file output with --output flag
    - Implement JSON formatting with --format json flag
    - Implement quiet mode with --quiet flag
    - _Requirements: 5.1, 5.2, 5.3, 5.4_
  
  - [x] 8.2 Write property test for JSON format validity
    - **Property 7: JSON Format Validity**
    - **Validates: Requirements 5.3**
  
  - [x] 8.3 Write property test for quiet mode
    - **Property 8: Quiet Mode Suppression**
    - **Validates: Requirements 5.4**
  
  - [x] 8.4 Write property test for error output routing
    - **Property 9: Error Output Routing**
    - **Validates: Requirements 5.5**

- [x] 9. Implement container lifecycle management
  - [x] 9.1 Add one-shot mode logic to executor
    - Stop container after command if newly started and no --no-stop flag
    - _Requirements: 4.3_
  
  - [x] 9.2 Add --no-stop flag handling
    - Skip container stop when flag is set
    - _Requirements: 4.4_
  
  - [x] 9.3 Add --container flag handling
    - Use specified container for execution
    - Return error if container not found
    - _Requirements: 4.5, 4.6_
  
  - [x] 9.4 Add container status message
    - Display whether using existing or new container
    - _Requirements: 4.7_
  
  - [x] 9.5 Write property test for one-shot mode
    - **Property 3: One-Shot Mode Cleanup**
    - **Validates: Requirements 4.3**
  
  - [x] 9.6 Write property test for no-stop flag
    - **Property 4: No-Stop Flag Persistence**
    - **Validates: Requirements 4.4**

- [x] 10. Implement session management
  - [x] 10.1 Add --continue flag handling
    - Pass --continue to OpenCode run command
    - _Requirements: 7.1_
  
  - [x] 10.2 Add --session flag handling
    - Pass --session to OpenCode run command
    - _Requirements: 7.2_
  
  - [x] 10.3 Display session ID after completion
    - Parse session ID from OpenCode output
    - Display to user for future reference
    - _Requirements: 7.3_
  
  - [x] 10.4 Write property test for session ID display
    - **Property 11: Session ID Display**
    - **Validates: Requirements 7.3**

- [x] 11. Implement error handling
  - [x] 11.1 Add API key validation
    - Check OPENROUTER_API_KEY before execution
    - Return helpful error message if missing
    - _Requirements: 6.1, 6.2_
  
  - [x] 11.2 Add Docker and image validation
    - Check Docker is running
    - Check KodeOps image exists
    - Return appropriate error messages
    - _Requirements: 8.1, 8.2_
  
  - [x] 11.3 Add exit code handling
    - Return non-zero exit code on failure
    - Propagate OpenCode error messages
    - _Requirements: 8.3, 8.4_
  
  - [x] 11.4 Add verbose mode
    - Display detailed execution info with --verbose
    - _Requirements: 8.5_
  
  - [x] 11.5 Write property test for exit codes
    - **Property 10: Failure Exit Code**
    - **Validates: Requirements 8.3**

- [x] 12. Implement environment variable handling
  - [x] 12.1 Pass environment variables to container
    - Pass OPENROUTER_API_KEY, GITHUB_TOKEN, TAVILY_API_KEY
    - _Requirements: 6.3, 6.4, 6.5_
  
  - [x] 12.2 Add --workdir flag handling
    - Mount specified directory as workspace
    - _Requirements: 6.5_
  
  - [x] 12.3 Write property test for environment propagation
    - **Property 12: Environment Variable Propagation**
    - **Validates: Requirements 6.3, 6.4, 6.5**

- [x] 13. Checkpoint - Ensure all features work
  - Ensure all tests pass, ask the user if questions arise.

- [x] 14. Add shell completion and documentation
  - [x] 14.1 Add shell completion for command groups
    - Register completion for sdlc, dev, reports commands
    - Register completion for all subcommands
    - _Requirements: 9.5_
  
  - [x] 14.2 Update docs/USERGUIDE.md
    - Document all direct CLI commands
    - Add usage examples for each command group
    - Document flags (--output, --format, --quiet, --no-stop, --container, --continue, --session)
    - _Requirements: 9.6_

- [x] 15. Final checkpoint - Full test suite
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- All tasks are required for comprehensive testing
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases
