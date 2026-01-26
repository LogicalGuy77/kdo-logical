# Implementation Tasks: Mage Build System MCP Server Exposure

## Overview

This document provides a comprehensive task breakdown for implementing the Mage build system MCP server exposure. The implementation follows the **build system isolation** principle, with all code residing in `magefiles/mcp-server.go` using the `//go:build mage` tag to ensure availability during main codebase build failures.

## Task Organization

Tasks are organized into 7 phases with clear dependencies and validation checkpoints. Each task includes requirement traceability, acceptance criteria, and property test references.

---

## Phase 1: Foundation and Isolation Setup

### Task 1.1: Create Isolated MCP Server Foundation
**Priority**: Critical  
**Estimated Effort**: 4 hours  
**Requirements**: R12 (Build System Isolation), R13 (Standalone Implementation)

#### Description
Create the foundational structure for the isolated MCP server in `magefiles/mcp-server.go` with proper build tags and minimal dependencies.

#### Acceptance Criteria
- [ ] File `magefiles/mcp-server.go` created with `//go:build mage` tag
- [ ] Only imports standard library, Mage framework, and MCP protocol libraries
- [ ] No imports from main codebase (`internal/`, `cmd/`, etc.)
- [ ] Basic MCP server structure defined
- [ ] Buildable independently using `go build -tags=mage magefiles/mcp-server.go`

#### Implementation Details
```go
//go:build mage

package main

import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "os"
    "os/exec"
    "time"
)

// Core structures for isolated MCP server
type MageMCPServer struct {
    registry *MageToolRegistry
    stdin    io.Reader
    stdout   io.Writer
    verbose  bool
}
```

#### Property Tests
- **Property 1**: Tool Registration Completeness - Verify server can be built without main codebase
- **Property 12**: Resource Cleanup - Ensure proper initialization and cleanup

---

### Task 1.2: Define Core Data Structures
**Priority**: Critical  
**Estimated Effort**: 3 hours  
**Requirements**: R8 (Parameter Validation), R11 (Tool Discovery)

#### Description
Define the core data structures for tool definitions, parameter schemas, and execution results within the isolated server.

#### Acceptance Criteria
- [ ] `MageTool` struct defined with name, description, target, schema, timeout
- [ ] `MageParameter` struct defined for parameter validation
- [ ] `MageToolRegistry` struct defined for tool management
- [ ] `ExecutionResult` struct defined for execution outcomes
- [ ] JSON schema validation structures defined

#### Implementation Details
```go
type MageTool struct {
    Name        string            `json:"name"`
    Description string            `json:"description"`
    MageTarget  string            `json:"mage_target"`
    Parameters  []MageParameter   `json:"parameters"`
    Timeout     time.Duration     `json:"timeout"`
}

type MageParameter struct {
    Name        string `json:"name"`
    Type        string `json:"type"`
    Description string `json:"description"`
    Required    bool   `json:"required"`
    Pattern     string `json:"pattern,omitempty"`
}

type ExecutionResult struct {
    Success   bool   `json:"success"`
    Output    string `json:"output"`
    Error     string `json:"error,omitempty"`
    ExitCode  int    `json:"exit_code"`
    Duration  time.Duration `json:"duration"`
}
```

#### Property Tests
- **Property 9**: Schema Accuracy - Validate schema structure matches tool definitions
- **Property 2**: Parameter Validation Consistency - Test parameter structure validation

---

### Task 1.3: Implement Basic MCP Protocol Handler
**Priority**: Critical  
**Estimated Effort**: 6 hours  
**Requirements**: R13 (Standalone Implementation)

#### Description
Implement the basic MCP protocol message handling for the isolated server using stdio transport.

#### Acceptance Criteria
- [ ] MCP request/response structures defined
- [ ] JSON-RPC 2.0 protocol handling implemented
- [ ] Stdio transport for client communication
- [ ] Basic message routing for `tools/list` and `tools/call`
- [ ] Error response formatting according to MCP standards

#### Implementation Details
```go
type MCPRequest struct {
    JSONRPC string      `json:"jsonrpc"`
    ID      interface{} `json:"id"`
    Method  string      `json:"method"`
    Params  interface{} `json:"params,omitempty"`
}

type MCPResponse struct {
    JSONRPC string      `json:"jsonrpc"`
    ID      interface{} `json:"id"`
    Result  interface{} `json:"result,omitempty"`
    Error   *MCPError   `json:"error,omitempty"`
}

func (s *MageMCPServer) handleRequest(req MCPRequest) MCPResponse {
    switch req.Method {
    case "tools/list":
        return s.handleToolsList(req)
    case "tools/call":
        return s.handleToolsCall(req)
    default:
        return s.errorResponse(req.ID, "method_not_found", "Unknown method")
    }
}
```

#### Property Tests
- **Property 8**: Error Message Clarity - Test error response formatting
- **Property 12**: Resource Cleanup - Validate proper message handling cleanup

---

## Phase 2: Tool Registry Implementation

### Task 2.1: Define Complete Tool Registry
**Priority**: Critical  
**Estimated Effort**: 8 hours  
**Requirements**: R1-R7 (All namespace coverage), R11 (Tool Discovery)

#### Description
Define all 22 Mage tools across 6 namespaces with complete schemas and proper naming conventions.

#### Acceptance Criteria
- [ ] All 22 tools defined according to requirements table
- [ ] Proper namespace organization (build, test, lint, docker, release, dev, setup)
- [ ] Tool names follow underscore convention (e.g., `build_binary`)
- [ ] Complete descriptions for each tool
- [ ] Timeout configuration per tool (30m default, 60m for `release_e2e`)

#### Implementation Details
```go
func (r *MageToolRegistry) initializeTools() {
    r.tools = map[string]*MageTool{
        // Build Namespace
        "build_binary": {
            Name:        "build_binary",
            Description: "Build the main binary for the current platform",
            MageTarget:  "build:binary",
            Parameters:  []MageParameter{},
            Timeout:     30 * time.Minute,
        },
        "build_all": {
            Name:        "build_all",
            Description: "Build binaries for all supported platforms",
            MageTarget:  "build:all",
            Parameters:  []MageParameter{},
            Timeout:     30 * time.Minute,
        },
        // ... continue for all 22 tools
        "release_publish": {
            Name:        "release_publish",
            Description: "Publish a new release with the specified version",
            MageTarget:  "release:publish",
            Parameters: []MageParameter{
                {
                    Name:        "version",
                    Type:        "string",
                    Description: "The version to release (e.g., '1.0.0' or 'v1.0.0')",
                    Required:    true,
                    Pattern:     "^v?\\d+\\.\\d+\\.\\d+(-[a-zA-Z0-9.-]+)?$",
                },
            },
            Timeout: 30 * time.Minute,
        },
        "release_e2e": {
            Name:        "release_e2e",
            Description: "Run end-to-end release validation",
            MageTarget:  "release:e2e",
            Parameters:  []MageParameter{},
            Timeout:     60 * time.Minute, // Extended timeout
        },
    }
}
```

#### Property Tests
- **Property 1**: Tool Registration Completeness - Verify all Mage targets have corresponding tools
- **Property 10**: Namespace Organization - Validate tool naming conventions
- **Property 15**: Extended Timeout Handling - Test `release_e2e` timeout configuration

---

### Task 2.2: Implement Parameter Validation
**Priority**: High  
**Estimated Effort**: 5 hours  
**Requirements**: R8 (Parameter Validation), R5 (Release namespace with version parameter)

#### Description
Implement comprehensive parameter validation using JSON schema validation for tools with parameters.

#### Acceptance Criteria
- [ ] Parameter type validation (string, number, boolean)
- [ ] Required parameter checking
- [ ] Pattern validation for version parameter
- [ ] Clear validation error messages
- [ ] Parameter extraction for Mage command construction

#### Implementation Details
```go
func (r *MageToolRegistry) validateParameters(toolName string, params map[string]interface{}) error {
    tool, exists := r.tools[toolName]
    if !exists {
        return fmt.Errorf("unknown tool: %s", toolName)
    }
    
    for _, param := range tool.Parameters {
        value, provided := params[param.Name]
        
        if param.Required && !provided {
            return fmt.Errorf("required parameter '%s' is missing", param.Name)
        }
        
        if provided {
            if err := r.validateParameterType(param, value); err != nil {
                return fmt.Errorf("parameter '%s': %w", param.Name, err)
            }
            
            if param.Pattern != "" {
                if err := r.validateParameterPattern(param, value); err != nil {
                    return fmt.Errorf("parameter '%s': %w", param.Name, err)
                }
            }
        }
    }
    
    return nil
}
```

#### Property Tests
- **Property 2**: Parameter Validation Consistency - Test validation with missing/invalid parameters
- **Property 14**: Version Parameter Validation - Test semantic versioning pattern validation

---

### Task 2.3: Implement Tool Discovery and Listing
**Priority**: Medium  
**Estimated Effort**: 3 hours  
**Requirements**: R11 (Tool Discovery), R8 (Schema Generation)

#### Description
Implement the `tools/list` MCP method to return all available tools with their complete schemas.

#### Acceptance Criteria
- [ ] `tools/list` returns all 22 tools
- [ ] Each tool includes complete schema with parameters
- [ ] Tools organized by namespace for discoverability
- [ ] Schema format compatible with MCP protocol
- [ ] Tool descriptions match Mage target functionality

#### Implementation Details
```go
func (s *MageMCPServer) handleToolsList(req MCPRequest) MCPResponse {
    tools := make([]map[string]interface{}, 0, len(s.registry.tools))
    
    for _, tool := range s.registry.tools {
        toolSchema := map[string]interface{}{
            "name":        tool.Name,
            "description": tool.Description,
            "inputSchema": s.generateInputSchema(tool),
        }
        tools = append(tools, toolSchema)
    }
    
    return MCPResponse{
        JSONRPC: "2.0",
        ID:      req.ID,
        Result: map[string]interface{}{
            "tools": tools,
        },
    }
}

func (s *MageMCPServer) generateInputSchema(tool *MageTool) map[string]interface{} {
    schema := map[string]interface{}{
        "type": "object",
        "properties": make(map[string]interface{}),
    }
    
    if len(tool.Parameters) > 0 {
        required := make([]string, 0)
        properties := make(map[string]interface{})
        
        for _, param := range tool.Parameters {
            properties[param.Name] = map[string]interface{}{
                "type":        param.Type,
                "description": param.Description,
            }
            
            if param.Pattern != "" {
                properties[param.Name].(map[string]interface{})["pattern"] = param.Pattern
            }
            
            if param.Required {
                required = append(required, param.Name)
            }
        }
        
        schema["properties"] = properties
        if len(required) > 0 {
            schema["required"] = required
        }
    }
    
    return schema
}
```

#### Property Tests
- **Property 9**: Schema Accuracy - Validate generated schemas match tool definitions
- **Property 1**: Tool Registration Completeness - Verify all tools are listed

---

## Phase 3: CLI Execution Engine

### Task 3.1: Implement Mage CLI Executor
**Priority**: Critical  
**Estimated Effort**: 6 hours  
**Requirements**: R9 (Execution Environment), R10 (Error Handling), R12 (Isolation)

#### Description
Implement the CLI-based Mage target execution engine with proper environment management and output capture.

#### Acceptance Criteria
- [ ] Execute Mage targets via `mage <target>` subprocess calls
- [ ] Capture both stdout and stderr
- [ ] Preserve exit codes
- [ ] Inherit environment variables from parent process
- [ ] Execute in current working directory
- [ ] Proper timeout enforcement

#### Implementation Details
```go
type MageExecutor struct {
    workingDir string
    verbose    bool
}

func (e *MageExecutor) execute(ctx context.Context, target string, args ...string) ExecutionResult {
    start := time.Now()
    
    // Construct mage command
    cmdArgs := []string{target}
    cmdArgs = append(cmdArgs, args...)
    
    cmd := exec.CommandContext(ctx, "mage", cmdArgs...)
    cmd.Dir = e.workingDir
    cmd.Env = os.Environ() // Inherit environment variables
    
    // Capture output
    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr
    
    // Execute command
    err := cmd.Run()
    duration := time.Since(start)
    
    result := ExecutionResult{
        Success:  err == nil,
        Output:   stdout.String() + stderr.String(),
        Duration: duration,
    }
    
    if err != nil {
        result.Error = err.Error()
        if exitError, ok := err.(*exec.ExitError); ok {
            result.ExitCode = exitError.ExitCode()
        } else {
            result.ExitCode = -1
        }
    }
    
    return result
}
```

#### Property Tests
- **Property 4**: Output Capture Completeness - Test stdout/stderr capture
- **Property 5**: Exit Code Preservation - Validate exit code handling
- **Property 6**: Environment Inheritance - Test environment variable passing
- **Property 7**: Working Directory Consistency - Verify execution directory

---

### Task 3.2: Implement Timeout Management
**Priority**: High  
**Estimated Effort**: 4 hours  
**Requirements**: R9 (Execution Environment), R5 (Extended timeout for release_e2e)

#### Description
Implement tool-specific timeout management with proper process termination and cleanup.

#### Acceptance Criteria
- [ ] Default 30-minute timeout for most tools
- [ ] Extended 60-minute timeout for `release_e2e`
- [ ] Graceful process termination on timeout
- [ ] Timeout error messages include duration
- [ ] Partial output capture before timeout

#### Implementation Details
```go
func (e *MageExecutor) executeWithTimeout(toolName, target string, args ...string) ExecutionResult {
    timeout := e.getTimeoutForTool(toolName)
    ctx, cancel := context.WithTimeout(context.Background(), timeout)
    defer cancel()
    
    result := e.execute(ctx, target, args...)
    
    // Check for timeout
    if ctx.Err() == context.DeadlineExceeded {
        result.Success = false
        result.Error = fmt.Sprintf("execution timeout after %v", timeout)
        result.ExitCode = -1
    }
    
    return result
}

func (e *MageExecutor) getTimeoutForTool(toolName string) time.Duration {
    switch toolName {
    case "release_e2e":
        return 60 * time.Minute
    default:
        return 30 * time.Minute
    }
}
```

#### Property Tests
- **Property 3**: Timeout Enforcement - Test timeout behavior with long-running commands
- **Property 15**: Extended Timeout Handling - Verify `release_e2e` timeout
- **Property 11**: Cancellation Handling - Test context cancellation

---

### Task 3.3: Implement Error Handling and Classification
**Priority**: High  
**Estimated Effort**: 4 hours  
**Requirements**: R10 (Error Handling and Output Formatting)

#### Description
Implement comprehensive error handling with proper classification and output preservation.

#### Acceptance Criteria
- [ ] Error classification (validation, timeout, cancellation, process, environment)
- [ ] Preserve partial output for failed executions
- [ ] Clear error messages with diagnostic information
- [ ] Proper error response formatting for MCP protocol

#### Implementation Details
```go
type ExecutionErrorType int

const (
    ValidationError ExecutionErrorType = iota
    TimeoutError
    CancellationError
    ProcessError
    EnvironmentError
)

type ExecutionError struct {
    Type     ExecutionErrorType `json:"type"`
    Message  string            `json:"message"`
    Output   string            `json:"output"`
    ExitCode int               `json:"exit_code"`
}

func (e *MageExecutor) classifyError(result ExecutionResult, ctx context.Context) ExecutionError {
    if ctx.Err() == context.DeadlineExceeded {
        return ExecutionError{
            Type:     TimeoutError,
            Message:  result.Error,
            Output:   result.Output,
            ExitCode: result.ExitCode,
        }
    }
    
    if ctx.Err() == context.Canceled {
        return ExecutionError{
            Type:     CancellationError,
            Message:  "execution canceled",
            Output:   result.Output,
            ExitCode: result.ExitCode,
        }
    }
    
    if result.ExitCode == -1 {
        return ExecutionError{
            Type:     EnvironmentError,
            Message:  result.Error,
            Output:   result.Output,
            ExitCode: result.ExitCode,
        }
    }
    
    return ExecutionError{
        Type:     ProcessError,
        Message:  result.Error,
        Output:   result.Output,
        ExitCode: result.ExitCode,
    }
}
```

#### Property Tests
- **Property 8**: Error Message Clarity - Test error message formatting
- **Property 4**: Output Capture Completeness - Verify output preservation in errors
- **Property 12**: Resource Cleanup - Test cleanup on various error conditions

---

## Phase 4: Tool Execution Integration

### Task 4.1: Implement Tool Call Handler
**Priority**: Critical  
**Estimated Effort**: 5 hours  
**Requirements**: R1-R7 (All namespace coverage), R8 (Parameter Validation)

#### Description
Implement the `tools/call` MCP method that validates parameters and executes the corresponding Mage target.

#### Acceptance Criteria
- [ ] Handle `tools/call` requests for all 22 tools
- [ ] Parameter validation before execution
- [ ] Proper argument construction for parameterized tools
- [ ] Success/error response formatting
- [ ] Tool execution result formatting

#### Implementation Details
```go
func (s *MageMCPServer) handleToolsCall(req MCPRequest) MCPResponse {
    var callParams struct {
        Name      string                 `json:"name"`
        Arguments map[string]interface{} `json:"arguments"`
    }
    
    if err := json.Unmarshal(req.Params.(json.RawMessage), &callParams); err != nil {
        return s.errorResponse(req.ID, "invalid_params", "Invalid call parameters")
    }
    
    // Validate tool exists
    tool, exists := s.registry.tools[callParams.Name]
    if !exists {
        return s.errorResponse(req.ID, "tool_not_found", fmt.Sprintf("Tool '%s' not found", callParams.Name))
    }
    
    // Validate parameters
    if err := s.registry.validateParameters(callParams.Name, callParams.Arguments); err != nil {
        return s.errorResponse(req.ID, "invalid_params", err.Error())
    }
    
    // Extract arguments for Mage command
    args, err := s.extractMageArguments(tool, callParams.Arguments)
    if err != nil {
        return s.errorResponse(req.ID, "invalid_params", err.Error())
    }
    
    // Execute tool
    result := s.executor.executeWithTimeout(callParams.Name, tool.MageTarget, args...)
    
    if result.Success {
        return s.successResponse(req.ID, result)
    } else {
        return s.errorResponse(req.ID, "execution_failed", result.Error)
    }
}

func (s *MageMCPServer) extractMageArguments(tool *MageTool, params map[string]interface{}) ([]string, error) {
    var args []string
    
    for _, param := range tool.Parameters {
        if value, exists := params[param.Name]; exists {
            args = append(args, fmt.Sprintf("%v", value))
        }
    }
    
    return args, nil
}
```

#### Property Tests
- **Property 1**: Tool Registration Completeness - Test all tools are callable
- **Property 2**: Parameter Validation Consistency - Test parameter validation in call flow
- **Property 14**: Version Parameter Validation - Test `release_publish` parameter handling

---

### Task 4.2: Implement Response Formatting
**Priority**: Medium  
**Estimated Effort**: 3 hours  
**Requirements**: R10 (Output Formatting), R13 (MCP Protocol Standards)

#### Description
Implement proper MCP response formatting for both success and error cases with complete output preservation.

#### Acceptance Criteria
- [ ] Success responses include complete output as text content
- [ ] Error responses include error message and partial output
- [ ] Responses conform to MCP protocol standards
- [ ] Proper JSON-RPC 2.0 formatting
- [ ] Content type specification for text output

#### Implementation Details
```go
func (s *MageMCPServer) successResponse(id interface{}, result ExecutionResult) MCPResponse {
    return MCPResponse{
        JSONRPC: "2.0",
        ID:      id,
        Result: map[string]interface{}{
            "content": []map[string]interface{}{
                {
                    "type": "text",
                    "text": result.Output,
                },
            },
            "isError": false,
        },
    }
}

func (s *MageMCPServer) errorResponse(id interface{}, code, message string) MCPResponse {
    return MCPResponse{
        JSONRPC: "2.0",
        ID:      id,
        Error: &MCPError{
            Code:    code,
            Message: message,
        },
    }
}

func (s *MageMCPServer) executionErrorResponse(id interface{}, execError ExecutionError) MCPResponse {
    return MCPResponse{
        JSONRPC: "2.0",
        ID:      id,
        Result: map[string]interface{}{
            "content": []map[string]interface{}{
                {
                    "type": "text",
                    "text": fmt.Sprintf("Error: %s\n\nOutput:\n%s", execError.Message, execError.Output),
                },
            },
            "isError": true,
        },
    }
}
```

#### Property Tests
- **Property 8**: Error Message Clarity - Test error response formatting
- **Property 4**: Output Capture Completeness - Verify output in responses

---

## Phase 5: Testing Implementation

### Task 5.1: Implement Unit Tests
**Priority**: High  
**Estimated Effort**: 8 hours  
**Requirements**: All requirements (comprehensive testing)

#### Description
Implement comprehensive unit tests for all components with proper build tags for magefiles testing.

#### Acceptance Criteria
- [ ] Test file `magefiles/mcp-server_test.go` with `//go:build mage` tag
- [ ] Unit tests for tool registry initialization
- [ ] Unit tests for parameter validation
- [ ] Unit tests for MCP protocol handling
- [ ] Unit tests for error classification
- [ ] Mock executor for controlled testing

#### Implementation Details
```go
//go:build mage

package main

import (
    "context"
    "testing"
    "time"
)

func TestToolRegistryInitialization(t *testing.T) {
    registry := NewMageToolRegistry()
    registry.initializeTools()
    
    // Test all 22 tools are registered
    expectedTools := []string{
        "build_binary", "build_all", "build_clean",
        "test_unit", "test_integration", "test_property", "test_coverage", "test_all", "test_container",
        "lint_check", "lint_fmt", "lint_sanity",
        "docker_build_prod", "docker_build_dev", "docker_build", "docker_push", "docker_multiarch",
        "release_check", "release_dry", "release_local", "release_full", "release_publish", "release_e2e",
        "dev_start", "dev_rebuild",
        "setup", "ci",
    }
    
    for _, toolName := range expectedTools {
        if _, exists := registry.tools[toolName]; !exists {
            t.Errorf("Tool '%s' not registered", toolName)
        }
    }
    
    // Test tool count
    if len(registry.tools) != 22 {
        t.Errorf("Expected 22 tools, got %d", len(registry.tools))
    }
}

func TestParameterValidation(t *testing.T) {
    registry := NewMageToolRegistry()
    registry.initializeTools()
    
    testCases := []struct {
        tool     string
        params   map[string]interface{}
        expected bool
        desc     string
    }{
        {"release_publish", map[string]interface{}{"version": "1.0.0"}, true, "valid version"},
        {"release_publish", map[string]interface{}{"version": "v1.0.0"}, true, "valid version with v prefix"},
        {"release_publish", map[string]interface{}{}, false, "missing required version"},
        {"release_publish", map[string]interface{}{"version": "invalid"}, false, "invalid version format"},
        {"build_binary", map[string]interface{}{}, true, "no parameters required"},
    }
    
    for _, tc := range testCases {
        err := registry.validateParameters(tc.tool, tc.params)
        if tc.expected && err != nil {
            t.Errorf("Test '%s': expected success, got error: %v", tc.desc, err)
        }
        if !tc.expected && err == nil {
            t.Errorf("Test '%s': expected error, got success", tc.desc)
        }
    }
}

func TestTimeoutConfiguration(t *testing.T) {
    executor := &MageExecutor{}
    
    // Test default timeout
    timeout := executor.getTimeoutForTool("build_binary")
    if timeout != 30*time.Minute {
        t.Errorf("Expected 30m timeout for build_binary, got %v", timeout)
    }
    
    // Test extended timeout for release_e2e
    timeout = executor.getTimeoutForTool("release_e2e")
    if timeout != 60*time.Minute {
        t.Errorf("Expected 60m timeout for release_e2e, got %v", timeout)
    }
}
```

#### Property Tests
- **Property 1**: Tool Registration Completeness
- **Property 2**: Parameter Validation Consistency
- **Property 15**: Extended Timeout Handling

---

### Task 5.2: Implement Property-Based Tests
**Priority**: Medium  
**Estimated Effort**: 6 hours  
**Requirements**: Design correctness properties

#### Description
Implement property-based tests using gopter to validate correctness properties across random inputs.

#### Acceptance Criteria
- [ ] Test file `magefiles/mcp-server_property_test.go` with `//go:build mage && property` tags
- [ ] Property tests for parameter validation with random inputs
- [ ] Property tests for tool name generation consistency
- [ ] Property tests for timeout value boundaries
- [ ] Property tests for error message formatting

#### Implementation Details
```go
//go:build mage && property

package main

import (
    "testing"
    "github.com/leanovate/gopter"
    "github.com/leanovate/gopter/gen"
    "github.com/leanovate/gopter/prop"
)

func TestParameterValidationProperty(t *testing.T) {
    properties := gopter.NewProperties(nil)
    
    properties.Property("version parameter validation", prop.ForAll(
        func(version string) bool {
            registry := NewMageToolRegistry()
            registry.initializeTools()
            
            params := map[string]interface{}{"version": version}
            err := registry.validateParameters("release_publish", params)
            
            // Valid semantic version should pass
            if isValidSemanticVersion(version) {
                return err == nil
            }
            // Invalid version should fail
            return err != nil
        },
        gen.RegexMatch(`^v?\d+\.\d+\.\d+(-[a-zA-Z0-9.-]+)?$|invalid`),
    ))
    
    properties.TestingRun(t)
}

func TestToolNameConsistency(t *testing.T) {
    properties := gopter.NewProperties(nil)
    
    properties.Property("tool names follow namespace convention", prop.ForAll(
        func() bool {
            registry := NewMageToolRegistry()
            registry.initializeTools()
            
            for toolName := range registry.tools {
                if !hasValidNamespacePrefix(toolName) {
                    return false
                }
            }
            return true
        },
    ))
    
    properties.TestingRun(t)
}

func hasValidNamespacePrefix(toolName string) bool {
    validPrefixes := []string{"build_", "test_", "lint_", "docker_", "release_", "dev_", "setup", "ci"}
    for _, prefix := range validPrefixes {
        if strings.HasPrefix(toolName, prefix) || toolName == prefix {
            return true
        }
    }
    return false
}
```

#### Property Tests
- **Property 2**: Parameter Validation Consistency
- **Property 10**: Namespace Organization
- **Property 14**: Version Parameter Validation

---

### Task 5.3: Implement Integration Tests
**Priority**: Medium  
**Estimated Effort**: 6 hours  
**Requirements**: End-to-end validation

#### Description
Implement integration tests that validate end-to-end tool execution with real Mage targets.

#### Acceptance Criteria
- [ ] Test file `test/integration/mcp_server_integration_test.go` with `//go:build integration` tag
- [ ] End-to-end tests for successful tool execution
- [ ] Tests for timeout enforcement
- [ ] Tests for error propagation
- [ ] Tests for environment variable inheritance

#### Implementation Details
```go
//go:build integration

package integration

import (
    "context"
    "os"
    "testing"
    "time"
)

func TestMCPServerIntegration(t *testing.T) {
    // Test requires mage binary in PATH
    if _, err := exec.LookPath("mage"); err != nil {
        t.Skip("mage binary not found in PATH")
    }
    
    // Test successful tool execution
    t.Run("successful build execution", func(t *testing.T) {
        server := setupMCPServer(t)
        
        request := MCPRequest{
            JSONRPC: "2.0",
            ID:      1,
            Method:  "tools/call",
            Params: map[string]interface{}{
                "name":      "build_clean",
                "arguments": map[string]interface{}{},
            },
        }
        
        response := server.handleRequest(request)
        
        if response.Error != nil {
            t.Errorf("Expected success, got error: %v", response.Error)
        }
    })
    
    // Test parameter validation
    t.Run("parameter validation", func(t *testing.T) {
        server := setupMCPServer(t)
        
        request := MCPRequest{
            JSONRPC: "2.0",
            ID:      2,
            Method:  "tools/call",
            Params: map[string]interface{}{
                "name":      "release_publish",
                "arguments": map[string]interface{}{}, // Missing version
            },
        }
        
        response := server.handleRequest(request)
        
        if response.Error == nil {
            t.Error("Expected validation error for missing version parameter")
        }
    })
}

func setupMCPServer(t *testing.T) *MageMCPServer {
    registry := NewMageToolRegistry()
    registry.initializeTools()
    
    executor := &MageExecutor{
        workingDir: "../../", // Repository root
        verbose:    false,
    }
    
    return &MageMCPServer{
        registry: registry,
        executor: executor,
        stdin:    os.Stdin,
        stdout:   os.Stdout,
        verbose:  false,
    }
}
```

#### Property Tests
- **Property 6**: Environment Inheritance
- **Property 7**: Working Directory Consistency
- **Property 3**: Timeout Enforcement

---

## Phase 6: Server Integration and Startup

### Task 6.1: Implement Server Main Function
**Priority**: Critical  
**Estimated Effort**: 4 hours  
**Requirements**: R13 (Standalone Implementation), R12 (Isolation)

#### Description
Implement the main function for the standalone MCP server with proper initialization and stdio transport.

#### Acceptance Criteria
- [ ] Main function that starts the MCP server
- [ ] Proper server initialization with tool registry
- [ ] Stdio transport setup for MCP communication
- [ ] Graceful shutdown handling
- [ ] Command-line flag support for verbose mode

#### Implementation Details
```go
func main() {
    var verbose bool
    flag.BoolVar(&verbose, "verbose", false, "Enable verbose logging")
    flag.Parse()
    
    // Initialize tool registry
    registry := NewMageToolRegistry()
    registry.initializeTools()
    
    // Initialize executor
    workingDir, err := os.Getwd()
    if err != nil {
        log.Fatalf("Failed to get working directory: %v", err)
    }
    
    executor := &MageExecutor{
        workingDir: workingDir,
        verbose:    verbose,
    }
    
    // Create and start MCP server
    server := &MageMCPServer{
        registry: registry,
        executor: executor,
        stdin:    os.Stdin,
        stdout:   os.Stdout,
        verbose:  verbose,
    }
    
    if verbose {
        log.Printf("Starting Mage MCP server with %d tools", len(registry.tools))
    }
    
    // Handle shutdown gracefully
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    
    // Start server
    if err := server.serve(ctx); err != nil {
        log.Fatalf("Server error: %v", err)
    }
}

func (s *MageMCPServer) serve(ctx context.Context) error {
    scanner := bufio.NewScanner(s.stdin)
    encoder := json.NewEncoder(s.stdout)
    
    for scanner.Scan() {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
        }
        
        line := scanner.Text()
        if line == "" {
            continue
        }
        
        var request MCPRequest
        if err := json.Unmarshal([]byte(line), &request); err != nil {
            if s.verbose {
                log.Printf("Invalid request: %v", err)
            }
            continue
        }
        
        response := s.handleRequest(request)
        
        if err := encoder.Encode(response); err != nil {
            if s.verbose {
                log.Printf("Failed to encode response: %v", err)
            }
        }
    }
    
    return scanner.Err()
}
```

#### Property Tests
- **Property 12**: Resource Cleanup - Test graceful shutdown
- **Property 13**: Concurrent Execution Safety - Test server stability

---

### Task 6.2: Add Server Startup Validation
**Priority**: High  
**Estimated Effort**: 3 hours  
**Requirements**: R12 (Build System Isolation), Risk mitigation

#### Description
Implement startup validation to check for required dependencies and provide clear error messages.

#### Acceptance Criteria
- [ ] Check for `mage` binary availability in PATH
- [ ] Validate working directory contains `magefiles/magefile.go`
- [ ] Clear error messages for missing dependencies
- [ ] Startup health check for tool registry
- [ ] Version information display

#### Implementation Details
```go
func validateStartupEnvironment() error {
    // Check for mage binary
    if _, err := exec.LookPath("mage"); err != nil {
        return fmt.Errorf("mage binary not found in PATH. Please install mage: go install github.com/actualyze-ai/mage@latest")
    }
    
    // Check for magefile
    if _, err := os.Stat("magefiles/magefile.go"); err != nil {
        return fmt.Errorf("magefiles/magefile.go not found. Please run from repository root")
    }
    
    // Test mage execution
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    
    cmd := exec.CommandContext(ctx, "mage", "-l")
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("failed to execute mage -l: %v", err)
    }
    
    return nil
}

func main() {
    // ... flag parsing ...
    
    // Validate startup environment
    if err := validateStartupEnvironment(); err != nil {
        log.Fatalf("Startup validation failed: %v", err)
    }
    
    if verbose {
        log.Printf("Mage MCP Server v1.0.0")
        log.Printf("Working directory: %s", workingDir)
    }
    
    // ... rest of main function ...
}
```

#### Property Tests
- **Property 12**: Resource Cleanup - Test startup validation cleanup
- Risk mitigation for Mage binary availability

---

## Phase 7: Documentation and Validation

### Task 7.1: Create Usage Documentation
**Priority**: Medium  
**Estimated Effort**: 4 hours  
**Requirements**: R11 (Tool Discovery and Documentation)

#### Description
Create comprehensive documentation for the MCP server including usage examples and troubleshooting.

#### Acceptance Criteria
- [ ] Documentation file `docs/mcp-server-usage.md`
- [ ] Server startup instructions
- [ ] Tool usage examples for each namespace
- [ ] Troubleshooting guide for common issues
- [ ] Integration examples with MCP clients

#### Implementation Details
```markdown
# Mage MCP Server Usage Guide

## Starting the Server

```bash
# From repository root
go run -tags=mage magefiles/mcp-server.go

# With verbose logging
go run -tags=mage magefiles/mcp-server.go -verbose
```

## Tool Categories

### Build Tools
- `build_binary` - Build main binary
- `build_all` - Build for all platforms
- `build_clean` - Clean build artifacts

### Test Tools
- `test_unit` - Run unit tests
- `test_integration` - Run integration tests
- `test_coverage` - Generate coverage report

### Release Tools
- `release_publish` - Publish release (requires version parameter)
- `release_e2e` - End-to-end validation (60min timeout)

## Example Usage

### List Available Tools
```json
{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}
```

### Execute Build
```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "build_binary",
    "arguments": {}
  }
}
```

### Publish Release
```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "release_publish",
    "arguments": {
      "version": "1.0.0"
    }
  }
}
```
```

#### Property Tests
- **Property 11**: Tool Discovery and Documentation - Validate documentation completeness

---

### Task 7.2: End-to-End Validation
**Priority**: High  
**Estimated Effort**: 4 hours  
**Requirements**: All requirements (comprehensive validation)

#### Description
Perform comprehensive end-to-end validation of the complete MCP server implementation.

#### Acceptance Criteria
- [ ] All 22 tools successfully registered and callable
- [ ] Parameter validation working for `release_publish`
- [ ] Timeout enforcement working for all tools
- [ ] Error handling working for various failure scenarios
- [ ] Output capture working for both success and failure cases
- [ ] Server startup and shutdown working correctly

#### Implementation Details
```go
//go:build integration

package integration

func TestCompleteE2EValidation(t *testing.T) {
    server := setupMCPServer(t)
    
    // Test 1: Tool listing
    t.Run("tool listing", func(t *testing.T) {
        request := MCPRequest{
            JSONRPC: "2.0",
            ID:      1,
            Method:  "tools/list",
        }
        
        response := server.handleRequest(request)
        
        if response.Error != nil {
            t.Fatalf("Tool listing failed: %v", response.Error)
        }
        
        // Verify all 22 tools are listed
        result := response.Result.(map[string]interface{})
        tools := result["tools"].([]interface{})
        
        if len(tools) != 22 {
            t.Errorf("Expected 22 tools, got %d", len(tools))
        }
    })
    
    // Test 2: Successful execution
    t.Run("successful execution", func(t *testing.T) {
        testTools := []string{"build_clean", "lint_sanity", "test_unit"}
        
        for _, toolName := range testTools {
            request := MCPRequest{
                JSONRPC: "2.0",
                ID:      2,
                Method:  "tools/call",
                Params: map[string]interface{}{
                    "name":      toolName,
                    "arguments": map[string]interface{}{},
                },
            }
            
            response := server.handleRequest(request)
            
            if response.Error != nil {
                t.Errorf("Tool %s failed: %v", toolName, response.Error)
            }
        }
    })
    
    // Test 3: Parameter validation
    t.Run("parameter validation", func(t *testing.T) {
        // Valid version
        request := MCPRequest{
            JSONRPC: "2.0",
            ID:      3,
            Method:  "tools/call",
            Params: map[string]interface{}{
                "name": "release_publish",
                "arguments": map[string]interface{}{
                    "version": "1.0.0",
                },
            },
        }
        
        response := server.handleRequest(request)
        // Note: This will likely fail in test environment, but validation should pass
        
        // Invalid version
        request.Params = map[string]interface{}{
            "name": "release_publish",
            "arguments": map[string]interface{}{
                "version": "invalid-version",
            },
        }
        
        response = server.handleRequest(request)
        
        if response.Error == nil {
            t.Error("Expected validation error for invalid version")
        }
    })
}
```

#### Property Tests
- **Property 1**: Tool Registration Completeness
- **Property 2**: Parameter Validation Consistency
- **Property 4**: Output Capture Completeness

---

## Validation Checkpoints

### Checkpoint 1: Foundation Complete (After Phase 1)
**Validation Criteria:**
- [ ] `magefiles/mcp-server.go` builds independently with `//go:build mage` tag
- [ ] No imports from main codebase
- [ ] Basic MCP protocol handling functional
- [ ] Core data structures defined

**Validation Command:**
```bash
go build -tags=mage magefiles/mcp-server.go
```

### Checkpoint 2: Tool Registry Complete (After Phase 2)
**Validation Criteria:**
- [ ] All 22 tools registered with correct schemas
- [ ] Parameter validation working for `release_publish`
- [ ] Tool listing returns complete schemas
- [ ] Namespace organization correct

**Validation Command:**
```bash
go test -tags=mage magefiles/mcp-server_test.go -v
```

### Checkpoint 3: Execution Engine Complete (After Phase 3)
**Validation Criteria:**
- [ ] CLI execution working with output capture
- [ ] Timeout management functional
- [ ] Error classification working
- [ ] Environment inheritance verified

**Validation Command:**
```bash
go test -tags=mage magefiles/mcp-server_test.go -run TestExecution -v
```

### Checkpoint 4: Integration Complete (After Phase 4)
**Validation Criteria:**
- [ ] `tools/call` working for all tools
- [ ] Response formatting correct
- [ ] End-to-end tool execution functional
- [ ] Parameter passing working

**Validation Command:**
```bash
go test -tags=integration test/integration/mcp_server_integration_test.go -v
```

### Checkpoint 5: Testing Complete (After Phase 5)
**Validation Criteria:**
- [ ] Unit tests passing for all components
- [ ] Property tests validating correctness properties
- [ ] Integration tests covering end-to-end scenarios
- [ ] Test coverage > 80%

**Validation Command:**
```bash
mage test:unit
mage test:property
mage test:integration
```

### Checkpoint 6: Server Complete (After Phase 6)
**Validation Criteria:**
- [ ] Server starts and handles requests
- [ ] Startup validation working
- [ ] Graceful shutdown functional
- [ ] Stdio transport working

**Validation Command:**
```bash
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | go run -tags=mage magefiles/mcp-server.go
```

### Final Validation: Complete Implementation
**Validation Criteria:**
- [ ] All 22 tools functional
- [ ] All requirements satisfied
- [ ] All property tests passing
- [ ] Documentation complete
- [ ] End-to-end scenarios working

**Validation Command:**
```bash
mage test:all
go test -tags=integration test/integration/mcp_server_integration_test.go -run TestCompleteE2EValidation -v
```

## Risk Mitigation

### Risk 1: Mage Binary Availability
**Mitigation Tasks:**
- Task 6.2: Startup validation checks for mage binary
- Clear error messages with installation instructions
- Documentation includes setup requirements

### Risk 2: Build System Isolation
**Mitigation Tasks:**
- All tasks ensure `//go:build mage` tag usage
- No imports from main codebase in any task
- Independent build validation in checkpoints

### Risk 3: Parameter Validation Complexity
**Mitigation Tasks:**
- Task 2.2: Comprehensive parameter validation
- Task 5.2: Property-based testing for edge cases
- Clear error messages for validation failures

### Risk 4: Timeout Management
**Mitigation Tasks:**
- Task 3.2: Tool-specific timeout implementation
- Task 5.3: Integration tests for timeout enforcement
- Extended timeout for `release_e2e` tool

### Risk 5: Resource Management
**Mitigation Tasks:**
- Task 3.3: Proper error handling and cleanup
- Task 6.1: Graceful shutdown implementation
- Property tests for resource cleanup validation

## Success Metrics

### Functional Metrics
- [ ] All 22 Mage targets accessible via MCP tools
- [ ] 100% tool registration completeness
- [ ] Parameter validation accuracy for parameterized tools
- [ ] Timeout enforcement for all execution scenarios

### Quality Metrics
- [ ] Unit test coverage > 80%
- [ ] All property tests passing
- [ ] Integration test coverage for all tool categories
- [ ] Zero main codebase dependencies

### Performance Metrics
- [ ] Tool registration < 100ms for all tools
- [ ] Parameter validation < 10ms per tool
- [ ] Execution startup overhead < 500ms
- [ ] Memory usage < 50MB per concurrent execution

### Reliability Metrics
- [ ] Server remains functional during main codebase build failures
- [ ] Graceful handling of all error conditions
- [ ] Proper resource cleanup in all scenarios
- [ ] Stable operation under concurrent tool execution

## 📝 Suggested Memory Persistence

**Type**: Implementation Plan  
**Path**: `.basic-memory/plans/mage-mcp-server-implementation-2026-01-17.md`  
**Summary**: Created comprehensive 7-phase implementation plan for isolated Mage MCP server with 22 tools, parameter validation, timeout management, and complete build system isolation following design principles.