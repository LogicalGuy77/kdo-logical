# Implementation Plan: Operational Memory

## Overview

This plan implements a two-layer memory system for AI agents to remember operational knowledge across session compactions. The implementation follows CLEAN architecture with domain entities, use cases, and interface adapters.

## Tasks

- [x] 1. Create domain entities and validation
  - [x] 1.1 Create `internal/memory/issue.go` with Issue struct and Validate() method
    - Define Issue struct with all fields (Title, Symptom, RootCause, FixSteps, Files, Commands, timestamps)
    - Implement Validate() with all field constraints from design
    - Implement Equal() for comparison in tests
    - _Requirements: 1.3, 1.4, 1.5, 1.6, 1.7, 1.8_

  - [x] 1.2 Write property test for Issue JSON round-trip
    - **Property 1: Issue JSON Round-Trip**
    - **Validates: Requirements 10.1, 10.3**

  - [x] 1.3 Write property test for Issue field validation
    - **Property 3: Issue Field Validation**
    - **Validates: Requirements 1.3, 1.4, 1.5, 1.6, 1.7, 1.8**

  - [x] 1.4 Create `internal/memory/lesson.go` with Lesson struct and validation
    - Define Lesson struct with all fields (Title, Symptom, RootCause, Fix, Files)
    - Implement Validate() with word count and size constraints
    - Implement Equal() for comparison in tests
    - _Requirements: 4.4, 4.5_

  - [x] 1.5 Write property test for Lesson field validation
    - **Property 4: Lesson Field Validation**
    - **Validates: Requirements 4.4, 4.5**

  - [x] 1.6 Create `internal/memory/limits.go` with budget limit constants
    - Define all constants from design (MaxSessionIssues, MaxTitleLength, etc.)
    - _Requirements: 1.3-1.9, 4.3-4.5_

  - [x] 1.7 Create `internal/memory/errors.go` with typed errors
    - Define ErrValidation, ErrCapacity, ErrDuplicate, ErrNotFound, ErrParse
    - _Requirements: 9.3_

- [x] 2. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 3. Implement Markdown parser/formatter
  - [x] 3.1 Create `internal/memory/markdown.go` with ToMarkdown() and FromMarkdown()
    - Implement Lesson.ToMarkdown() to format lesson as Markdown
    - Implement FromMarkdown() to parse a lesson section from Markdown
    - Implement ParseLessonsFile() to parse entire lessons-learned.md
    - Implement FormatLessonsFile() to format all lessons to Markdown
    - _Requirements: 4.2, 10.2_

  - [x] 3.2 Write property test for Lesson Markdown round-trip
    - **Property 2: Lesson Markdown Round-Trip**
    - **Validates: Requirements 10.2, 10.4**

  - [x] 3.3 Write unit tests for Markdown edge cases
    - Test malformed Markdown handling
    - Test special characters in content
    - Test empty sections
    - _Requirements: 9.1_

- [x] 4. Implement session memory storage
  - [x] 4.1 Create `internal/memory/session_store.go` with FileSessionStore
    - Implement SessionStoragePath() with XDG_STATE_HOME support
    - Implement ComputeRepoKey() with SHA256 hashing
    - Implement Remember() with validation and upsert logic
    - Implement List() to return all issues
    - Implement Forget() to remove by title
    - Implement Count() to return issue count
    - Use atomic writes for file operations
    - _Requirements: 1.1, 1.2, 1.9, 1.10, 2.1, 2.2, 2.3_

  - [x] 4.2 Write property test for RepoKey computation
    - **Property 11: RepoKey Computation is Deterministic**
    - **Validates: Requirements 1.2**

  - [x] 4.3 Write property test for session capacity limit
    - **Property 5: Session Capacity Limit**
    - **Validates: Requirements 1.9**

  - [x] 4.4 Write property test for issue upsert behavior
    - **Property 7: Issue Upsert Behavior**
    - **Validates: Requirements 1.10**

  - [x] 4.5 Write unit tests for session store edge cases
    - Test file not found handling
    - Test malformed JSON handling
    - Test concurrent access
    - _Requirements: 9.2_

- [x] 5. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 6. Implement repo lesson storage
  - [x] 6.1 Create `internal/memory/lesson_store.go` with FileLessonStore
    - Implement RepoLessonsPath() returning .kdo/lessons-learned.md
    - Implement Add() with validation and duplicate checking
    - Implement List() to return all lessons
    - Implement Remove() to delete by title
    - Implement Check() to return statistics
    - Implement Find() to search lessons
    - Use atomic writes for file operations
    - _Requirements: 4.1, 4.3, 4.6, 6.1, 6.2, 6.3_

  - [x] 6.2 Write property test for repo capacity limit
    - **Property 6: Repo Capacity Limit**
    - **Validates: Requirements 4.3, 5.4**

  - [x] 6.3 Write property test for lesson duplicate rejection
    - **Property 8: Lesson Duplicate Rejection**
    - **Validates: Requirements 4.6**

  - [x] 6.4 Write unit tests for lesson store edge cases
    - Test file not found (creates new file)
    - Test malformed Markdown handling
    - Test size limit enforcement
    - _Requirements: 9.1_

- [x] 7. Implement issue detection and promotion
  - [x] 7.1 Create `internal/memory/detector.go` with Detector
    - Implement Detect() to search both session and repo stores
    - Implement matching against title, symptom, files, commands
    - Implement relevance ranking for results
    - _Requirements: 3.1, 3.2, 3.3, 3.4_

  - [x] 7.2 Add Promote() method to SessionStore
    - Implement promotion from session issue to repo lesson
    - Support optional removal from session after promotion
    - _Requirements: 5.1, 5.2, 5.3_

  - [x] 7.3 Write property test for detection searches both stores
    - **Property 9: Detection Searches Both Stores**
    - **Validates: Requirements 3.1, 3.2, 3.3**

  - [x] 7.4 Write property test for promotion preserves data
    - **Property 10: Promotion Preserves Data**
    - **Validates: Requirements 5.1, 5.2**

- [x] 8. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 9. Implement MCP tools
  - [x] 9.1 Create `internal/mcp/memory_tools.go` with tool definitions
    - Define all 9 memory tools (remember_issue, list_issues, forget_issue, detect_issues, add_lesson, promote_lesson, list_lessons, remove_lesson, check_lessons)
    - Follow existing ToolDefinition pattern from tools.go
    - _Requirements: 8.1-8.9_

  - [x] 9.2 Create `internal/mcp/memory_handlers.go` with tool handlers
    - Implement handlers for each memory tool
    - Wire handlers to SessionStore and LessonStore
    - Handle parameter extraction and validation
    - Format results as JSON for MCP response
    - _Requirements: 8.1-8.9_

  - [x] 9.3 Register memory tools in server.go
    - Add RegisterMemoryTools() call in NewServer()
    - Ensure tools are registered alongside existing Mage tools
    - _Requirements: 8.10, 8.11_

  - [x] 9.4 Write unit tests for MCP tool handlers
    - Test each handler with valid inputs
    - Test error handling for invalid inputs
    - _Requirements: 8.1-8.9_

- [x] 10. Implement CLI commands
  - [x] 10.1 Create `cmd/kdo/lesson.go` with lesson command group
    - Implement `kdo lesson` (interactive list and promote)
    - Implement `kdo lesson save <title>` (promote specific issue)
    - Implement `kdo lesson add` (manual lesson entry)
    - Implement `kdo lesson list` (show all lessons)
    - Implement `kdo lesson remove <title>` (delete lesson)
    - Implement `kdo lesson check` (validate and show stats)
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6_

  - [x] 10.2 Add lesson command to root.go
    - Register lessonCmd in init()
    - _Requirements: 7.1-7.6_

  - [x] 10.3 Write unit tests for CLI commands
    - Test each subcommand with mock stores
    - Test error handling and output formatting
    - _Requirements: 7.1-7.6_

- [x] 11. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 12. Write property test for malformed input handling
  - [x] 12.1 Write property test for malformed input handling
    - **Property 12: Malformed Input Handling**
    - **Validates: Requirements 9.1, 9.2, 9.3**

- [x] 13. Final integration and documentation
  - [x] 13.1 Create `.kdo/lessons-learned.md` template file
    - Add header with instructions
    - Add example lesson as documentation
    - _Requirements: 4.1_

  - [x] 13.2 Update AGENTS.md with operational memory documentation
    - Document MCP tools available
    - Document CLI commands
    - Document storage locations
    - _Requirements: 8.1-8.11, 7.1-7.6_

- [x] 14. Final checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 15. Implement MCP server configuration for memory tools
  - [x] 15.1 Add UUID dependency to go.mod
    - Run `go get github.com/google/uuid`
    - _Requirements: 11.7_

  - [x] 15.2 Add CLI flags to `cmd/kdo/mcp.go`
    - Add `--worktree` flag for worktree path override
    - Add `--session-id` flag for session ID override
    - _Requirements: 11.3, 11.4_

  - [x] 15.3 Implement `getWorktreePath()` helper function
    - Return provided path if set, otherwise use `os.Getwd()`
    - Convert to absolute path using `filepath.Abs()`
    - _Requirements: 11.1, 11.4_

  - [x] 15.4 Implement `getOrGenerateSessionID()` helper function
    - Return provided session ID if set
    - Otherwise generate UUID v4 using `uuid.New().String()`
    - _Requirements: 11.2, 11.3, 11.7_

  - [x] 15.5 Update `runMCPServe()` to pass worktree and session ID to server config
    - Call `getWorktreePath()` and `getOrGenerateSessionID()`
    - Pass `WorktreePath` and `SessionID` to `mcp.ServerConfig`
    - Log session ID and worktree path in verbose mode
    - _Requirements: 11.1, 11.2, 11.5, 11.6_

  - [x] 15.6 Write unit tests for MCP server configuration
    - Test `getWorktreePath()` with and without provided path
    - Test `getOrGenerateSessionID()` with and without provided ID
    - Test that memory tools are registered when config is provided
    - _Requirements: 11.1-11.7_

- [x] 16. Final checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- All tasks are required for comprehensive implementation
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties (12 properties total)
- Unit tests validate specific examples and edge cases
- The implementation follows existing patterns in `internal/mcp/` for consistency
- Tasks 1-14 implement the core memory system (completed)
- Tasks 15-16 implement MCP server configuration to expose memory tools via `kdo mcp serve`
