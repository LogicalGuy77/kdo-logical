# Implementation Plan: MCP Server Integration

## Overview

This plan implements an MCP server within the `kdo` binary that exposes all Mage build targets as MCP tools. The implementation uses the `mark3labs/mcp-go` framework and follows the existing project structure.

## Tasks

- [x] 1. Add mcp-go dependency and create executor foundation
  - [x] 1.1 Add `github.com/mark3labs/mcp-go` dependency to go.mod
    - Run `go get github.com/mark3labs/mcp-go`
    - _Requirements: 10.1_
  - [x] 1.2 Implement Mage executor in `internal/mcp/executor.go`
    - Create `ExecutorConfig` struct with WorkDir, Timeout, Verbose fields
    - Create `Executor` struct and `NewExecutor` constructor
    - Create `ExecuteResult` struct with Output, ExitCode, Duration, Error fields
    - Implement `Execute(ctx, target, args)` method that runs `mage` via `os/exec`
    - Capture both stdout and stderr into combined output
    - Handle context cancellation and timeout (30 minutes default)
    - _Requirements: 9.1, 9.2, 9.3, 9.4_
  - [x] 1.3 Write unit tests for executor
    - Test working directory is respected
    - Test environment variable inheritance
    - Test timeout handling with mock
    - Test output capture from both streams
    - _Requirements: 9.1, 9.2, 9.3, 9.4_
  - [x] 1.4 Write property test for output stream capture
    - **Property 6: Output Captures Both Streams**
    - **Validates: Requirements 9.3**

- [x] 2. Implement tool registry with all Mage targets
  - [x] 2.1 Create tool definitions in `internal/mcp/tools.go`
    - Define `ToolDefinition` struct with Name, Description, MageTarget, Parameters
    - Define `ParameterDef` struct with Name, Type, Description, Required
    - Create `GetToolDefinitions()` function returning all 22 tool definitions
    - _Requirements: 2.1, 2.2, 2.3, 3.1-3.5, 4.1-4.3, 5.1-5.5, 6.1-6.4, 7.1, 7.2_
  - [x] 2.2 Implement tool registration function
    - Create `RegisterTools(srv, executor)` function
    - Use `mcp.NewTool()` with descriptions and parameters
    - Use `mcp.WithString()` for the `release_publish` version parameter
    - Add tool handlers that call executor
    - _Requirements: 8.1, 8.2, 8.3, 8.4_
  - [x] 2.3 Write unit tests for tool registry
    - Verify all 22 tools are registered
    - Verify all tools have non-empty descriptions
    - Verify `release_publish` has required `version` parameter
    - _Requirements: 8.1, 8.2, 8.3, 8.4_
  - [x] 2.4 Write property test for tool metadata completeness
    - **Property 4: Tool Metadata Completeness**
    - **Validates: Requirements 8.2, 8.3**

- [x] 3. Checkpoint - Ensure executor and registry tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 4. Implement MCP server with protocol handling
  - [x] 4.1 Implement MCP server in `internal/mcp/server.go`
    - Create `ServerConfig` struct with Name, Version, Verbose fields
    - Create `Server` struct wrapping `server.MCPServer` and `Executor`
    - Implement `NewServer(cfg)` that creates mcp-go server with tool capabilities
    - Call `RegisterTools()` to add all tools
    - Implement `Serve(ctx)` that runs `server.ServeStdio()`
    - _Requirements: 1.1, 1.2, 10.1, 10.2, 10.3, 10.4_
  - [x] 4.2 Implement tool call handlers
    - Create handler functions that extract parameters and call executor
    - Return `mcp.NewToolResultText()` for success
    - Return `mcp.NewToolResultError()` for failures
    - Handle parameter validation for `release_publish`
    - _Requirements: 2.4, 2.5, 8.5_
  - [x] 4.3 Write unit tests for server
    - Test server creation with valid config
    - Test server info contains correct name and version
    - _Requirements: 1.2, 10.2_
  - [x] 4.4 Write property test for server version announcement
    - **Property 1: Server Version Announcement**
    - **Validates: Requirements 1.2**
  - [x] 4.5 Write property test for tool execution output
    - **Property 2: Tool Execution Returns Text Content**
    - **Validates: Requirements 2.4, 3.6, 4.4, 5.6, 6.5, 7.3, 7.4**
  - [x] 4.6 Write property test for error results
    - **Property 3: Failed Execution Returns Error Result**
    - **Validates: Requirements 2.5**
  - [x] 4.7 Write property test for parameter validation
    - **Property 5: Invalid Parameters Return Validation Error**
    - **Validates: Requirements 8.5**

- [x] 5. Checkpoint - Ensure server tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 6. Implement CLI command and signal handling
  - [x] 6.1 Create MCP command in `cmd/kdo/mcp.go`
    - Create `mcpCmd` as parent command with `Use: "mcp"`
    - Create `mcpServeCmd` with `Use: "serve"`
    - Implement `runMCPServe()` that creates and starts server
    - Pass verbose flag from global flags
    - _Requirements: 1.1, 1.5_
  - [x] 6.2 Implement graceful shutdown
    - Set up signal handling for SIGTERM and SIGINT
    - Use context cancellation to stop server
    - Ensure shutdown completes within 5 seconds
    - _Requirements: 1.3_
  - [x] 6.3 Implement error handling and exit codes
    - Exit with code 1 on startup errors
    - Log errors to stderr
    - _Requirements: 1.4_
  - [x] 6.4 Register MCP command in root.go
    - Add `rootCmd.AddCommand(mcpCmd)` in init()
    - _Requirements: 1.1_
  - [x] 6.5 Write unit tests for MCP command
    - Test command registration
    - Test verbose flag handling
    - _Requirements: 1.1, 1.5_

- [x] 7. Checkpoint - Ensure CLI tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 8. Implement protocol compliance tests
  - [x] 8.1 Write protocol unit tests in `internal/mcp/protocol_test.go`
    - Test initialize request/response format
    - Test tools/list request/response format
    - Test tools/call request/response format
    - Test unknown method returns error
    - _Requirements: 10.2, 10.3, 10.4, 10.5_
  - [x] 8.2 Write property test for JSON-RPC ID matching
    - **Property 7: JSON-RPC Response ID Matching**
    - **Validates: Requirements 10.6**

- [x] 9. Implement integration tests
  - [x] 9.1 Create integration test in `test/integration/mcp_test.go`
    - Start `kdo mcp serve` as subprocess
    - Send initialize request via stdin
    - Verify initialize response
    - Send tools/list request
    - Verify all 22 tools are listed
    - Send tools/call for `build_clean`
    - Verify successful response
    - _Requirements: 1.1, 10.2, 10.3, 10.4_

- [x] 10. Final checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- All tasks are required for comprehensive coverage
- Each task references specific requirements for traceability
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases
- The `mark3labs/mcp-go` framework handles JSON-RPC protocol details
- Mage targets are executed via `os/exec` calling the `mage` binary
