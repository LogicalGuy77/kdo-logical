# Technical Design Document: Mage Build System MCP Server Exposure

## Overview

This document provides the technical design for exposing the Mage build system targets through a dedicated Model Context Protocol (MCP) server implemented entirely within the `magefiles/` directory. The design prioritizes build system isolation to ensure that broken builds in the main codebase do not prevent access to build tools, while providing comprehensive access to all 22 Mage targets across 6 namespaces through standardized MCP tools.

## Design Principles

### 1. Build System Isolation
- Implement MCP server entirely within `magefiles/` directory using `//go:build mage` tag
- Maintain zero dependencies on main codebase packages
- Execute Mage targets via CLI subprocess calls rather than direct Go imports
- Ensure functionality during main codebase build failures

### 2. Complete Coverage
- Map all 22 Mage targets to corresponding MCP tools
- Support all 6 namespaces: Build, Test, Lint, Docker, Release, Dev/Setup
- Handle parameterized targets (e.g., `release_publish` with version parameter)
- Provide accurate tool schemas with proper parameter validation

### 3. Robust Execution
- Implement proper timeout management (30min default, 60min for `release_e2e`)
- Capture both stdout and stderr from Mage execution
- Preserve exit codes and provide meaningful error messages
- Handle execution environment correctly (working directory, environment variables)

### 4. Standalone Operation
- Self-contained MCP server with minimal external dependencies
- Independent tool registration and schema generation
- Direct MCP protocol implementation without existing infrastructure
- Configurable execution environment and timeout management

## Architecture

### Isolated Architecture

```
┌─────────────────────────────────────────────────────────────┐
│              magefiles/mcp-server.go                        │
│                  (//go:build mage)                         │
└─────────────────────────────────────────────────────────────┘
                                │
┌─────────────────────────────────────────────────────────────┐
│                    MCP Protocol Layer                       │
│  • Standalone MCP server implementation                    │
│  • Stdio transport for client communication                │
│  • Zero dependencies on main codebase                      │
└─────────────────────────────────────────────────────────────┘
                                │
┌─────────────────────────────────────────────────────────────┐
│                   Tool Registry Layer                       │
│  • Self-contained tool definitions                         │
│  • Independent schema validation                           │
│  • Direct tool-to-target mapping                          │
└─────────────────────────────────────────────────────────────┘
                                │
┌─────────────────────────────────────────────────────────────┐
│                  CLI Execution Layer                       │
│  • Subprocess-based Mage execution                        │
│  • Independent timeout management                          │
│  • Direct output capture and formatting                    │
└─────────────────────────────────────────────────────────────┘
                                │
┌─────────────────────────────────────────────────────────────┐
│                   Mage CLI Layer                           │
│  • `mage <target>` command invocation                     │
│  • Working directory: repository root                      │
│  • Environment variable inheritance                        │
└─────────────────────────────────────────────────────────────┘
```

### Isolation Benefits

This architecture provides critical isolation:

- **Build Independence**: MCP server remains functional during main codebase build failures
- **Zero Coupling**: No imports from `internal/`, `cmd/`, or other main codebase packages
- **Self-Contained**: All MCP functionality implemented within `magefiles/mcp-server.go`
- **Reliable Access**: Build tools always available regardless of main codebase state

## Component Definitions

### 1. Standalone Tool Definition Structure

The isolated MCP server will implement its own tool definition structure:

```go
// MageTool represents a single Mage target exposed as an MCP tool
type MageTool struct {
    Name        string                 // MCP tool name (e.g., "build_binary")
    Description string                 // Tool purpose and behavior
    MageTarget  string                 // Mage target (e.g., "Build.Binary")
    Schema      *jsonschema.Schema     // JSON schema for parameters
    Timeout     time.Duration          // Tool-specific timeout
}

// MageParameter represents a tool parameter
type MageParameter struct {
    Name        string `json:"name"`
    Type        string `json:"type"`        // "string", "number", "boolean"
    Description string `json:"description"`
    Required    bool   `json:"required"`
}

// MageToolRegistry manages all available Mage tools
type MageToolRegistry struct {
    tools map[string]*MageTool
}
```

### 2. Standalone MCP Server Structure

The isolated MCP server implements the complete MCP protocol:

```go
// MageMCPServer implements a standalone MCP server for Mage targets
type MageMCPServer struct {
    registry *MageToolRegistry
    stdin    io.Reader
    stdout   io.Writer
    verbose  bool
}

// MCPRequest represents an incoming MCP protocol message
type MCPRequest struct {
    JSONRPC string      `json:"jsonrpc"`
    ID      interface{} `json:"id"`
    Method  string      `json:"method"`
    Params  interface{} `json:"params,omitempty"`
}

// MCPResponse represents an outgoing MCP protocol message
type MCPResponse struct {
    JSONRPC string      `json:"jsonrpc"`
    ID      interface{} `json:"id"`
    Result  interface{} `json:"result,omitempty"`
    Error   *MCPError   `json:"error,omitempty"`
}
```

### 3. Enhanced Executor

The existing `Executor` component requires minimal changes to support tool-specific timeouts:

```go
func (e *Executor) ExecuteWithTimeout(ctx context.Context, toolName, target string, args ...string) ExecuteResult {
    timeout := e.getTimeoutForTool(toolName)
    execCtx, cancel := context.WithTimeout(ctx, timeout)
    defer cancel()
    
    // Existing execution logic
}

func (e *Executor) getTimeoutForTool(toolName string) time.Duration {
    if timeout, exists := e.config.ToolTimeouts[toolName]; exists {
        return timeout
    }
    return e.config.Timeout
}
```

## Data Models and Type Definitions

### 1. Tool Namespace Enumeration

```go
type ToolNamespace string

const (
    BuildNamespace   ToolNamespace = "build"
    TestNamespace    ToolNamespace = "test"
    LintNamespace    ToolNamespace = "lint"
    DockerNamespace  ToolNamespace = "docker"
    ReleaseNamespace ToolNamespace = "release"
    DevNamespace     ToolNamespace = "dev"
    SetupNamespace   ToolNamespace = "setup"
)
```

### 2. Complete Tool Registry

The tool registry maps all 22 Mage targets:

| Namespace | Tool Name | Mage Target | Parameters | Timeout |
|-----------|-----------|-------------|------------|---------|
| Build | `build_binary` | `build:binary` | None | 30m |
| Build | `build_all` | `build:all` | None | 30m |
| Build | `build_clean` | `build:clean` | None | 30m |
| Test | `test_unit` | `test:unit` | None | 30m |
| Test | `test_integration` | `test:integration` | None | 30m |
| Test | `test_property` | `test:property` | None | 30m |
| Test | `test_coverage` | `test:coverage` | None | 30m |
| Test | `test_all` | `test:all` | None | 30m |
| Test | `test_container` | `test:container` | None | 30m |
| Lint | `lint_check` | `lint:check` | None | 30m |
| Lint | `lint_fmt` | `lint:fmt` | None | 30m |
| Lint | `lint_sanity` | `lint:sanity` | None | 30m |
| Docker | `docker_build_prod` | `docker:buildProd` | None | 30m |
| Docker | `docker_build_dev` | `docker:buildDev` | None | 30m |
| Docker | `docker_build` | `docker:build` | None | 30m |
| Docker | `docker_push` | `docker:push` | None | 30m |
| Docker | `docker_multiarch` | `docker:multiarch` | None | 30m |
| Release | `release_check` | `release:check` | None | 30m |
| Release | `release_dry` | `release:dry` | None | 30m |
| Release | `release_local` | `release:local` | None | 30m |
| Release | `release_full` | `release:full` | None | 30m |
| Release | `release_publish` | `release:publish` | `version` (string, required) | 30m |
| Release | `release_e2e` | `release:e2e` | None | 60m |
| Dev | `dev_start` | `dev:start` | None | 30m |
| Dev | `dev_rebuild` | `dev:rebuild` | None | 30m |
| Setup | `setup` | `setup` | None | 30m |
| Setup | `ci` | `ci` | None | 30m |

### 3. Parameter Validation Schema

For the `release_publish` tool:

```json
{
  "type": "object",
  "properties": {
    "version": {
      "type": "string",
      "description": "The version to release (e.g., '1.0.0' or 'v1.0.0')",
      "pattern": "^v?\\d+\\.\\d+\\.\\d+(-[a-zA-Z0-9.-]+)?$"
    }
  },
  "required": ["version"]
}
```

## Interface Definitions

### 1. Tool Registration Interface

```go
// ToolRegistrar defines the interface for registering MCP tools
type ToolRegistrar interface {
    RegisterTools(srv *server.MCPServer, executor *Executor)
    GetToolDefinitions() []ToolDefinition
    ValidateToolDefinition(def ToolDefinition) error
}
```

### 2. Execution Interface

```go
// MageExecutor defines the interface for executing Mage targets
type MageExecutor interface {
    Execute(ctx context.Context, target string, args ...string) ExecuteResult
    ExecuteWithTimeout(ctx context.Context, toolName, target string, args ...string) ExecuteResult
    ValidateTarget(target string) error
}
```

### 3. Parameter Validation Interface

```go
// ParameterValidator defines the interface for validating tool parameters
type ParameterValidator interface {
    ValidateParameters(def ToolDefinition, params map[string]interface{}) error
    ExtractArguments(def ToolDefinition, params map[string]interface{}) ([]string, error)
}
```

## Correctness Properties

The following correctness properties ensure the system behaves correctly under all conditions:

### Property 1: Tool Registration Completeness
**For any** Mage target defined in `magefiles/magefile.go`, **there exists** a corresponding MCP tool in the tool registry with the correct mapping.

### Property 2: Parameter Validation Consistency
**For any** tool with required parameters, **if** the tool is invoked without those parameters, **then** the system returns a validation error before attempting execution.

### Property 3: Timeout Enforcement
**For any** tool execution, **if** the execution time exceeds the configured timeout, **then** the system terminates the process and returns a timeout error.

### Property 4: Output Capture Completeness
**For any** Mage target execution, **the system captures** both stdout and stderr output and includes it in the response, regardless of success or failure.

### Property 5: Exit Code Preservation
**For any** Mage target execution, **the system preserves** the original exit code from the Mage process and reflects it in the error handling.

### Property 6: Environment Inheritance
**For any** tool execution, **the system inherits** all environment variables from the parent process, ensuring build operations have access to necessary configuration.

### Property 7: Working Directory Consistency
**For any** tool execution, **the system executes** the Mage target in the current working directory where the MCP server was started.

### Property 8: Error Message Clarity
**For any** execution failure, **the system provides** a clear error message that includes both the error reason and any captured output.

### Property 9: Schema Accuracy
**For any** tool with parameters, **the tool schema** accurately reflects the parameter types, requirements, and descriptions as defined in the tool definition.

### Property 10: Namespace Organization
**For any** tool in the registry, **the tool name** follows the namespace convention (e.g., `build_*`, `test_*`) that clearly indicates its functional category.

### Property 11: Cancellation Handling
**For any** tool execution, **if** the execution context is canceled, **then** the system terminates the process gracefully and returns a cancellation error.

### Property 12: Resource Cleanup
**For any** tool execution, **the system ensures** that all resources (processes, file handles) are properly cleaned up regardless of execution outcome.

### Property 13: Concurrent Execution Safety
**For any** number of concurrent tool executions, **the system maintains** execution isolation and does not interfere with other running tools.

### Property 14: Version Parameter Validation
**For any** invocation of `release_publish`, **if** the version parameter is provided, **then** it is validated against semantic versioning patterns before execution.

### Property 15: Extended Timeout Handling
**For any** invocation of `release_e2e`, **the system applies** the extended 60-minute timeout instead of the default 30-minute timeout.

## Error Handling Strategy

### 1. Error Classification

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
    Type    ExecutionErrorType
    Message string
    Output  string
    ExitCode int
}
```

### 2. Error Response Patterns

| Error Type | Response Pattern | Include Output |
|------------|------------------|----------------|
| Validation | Parameter validation failed | No |
| Timeout | Execution timeout after Xm | Yes |
| Cancellation | Execution canceled | Yes |
| Process | Mage target failed with exit code X | Yes |
| Environment | Failed to execute mage: reason | No |

### 3. Error Recovery

- **Validation errors**: Return immediately without execution
- **Timeout errors**: Terminate process gracefully, capture partial output
- **Cancellation**: Clean up resources, return cancellation status
- **Process errors**: Capture full output, preserve exit code
- **Environment errors**: Provide diagnostic information

## Testing Approach

### 1. Unit Testing Strategy

**Test Categories:**
- Tool definition validation
- Parameter extraction and validation
- Mage command construction
- Error handling scenarios
- Timeout configuration

**Property-Based Testing:**
- Parameter validation with random inputs
- Tool name generation consistency
- Timeout value boundaries
- Error message formatting

### 2. Integration Testing Strategy

**Test Scenarios:**
- End-to-end tool execution with real Mage targets
- Timeout enforcement with long-running operations
- Error propagation from Mage to MCP response
- Environment variable inheritance
- Working directory preservation

**Test Infrastructure:**
- Mock Mage targets for controlled testing
- Timeout simulation with artificial delays
- Environment manipulation for error scenarios
- Concurrent execution stress testing

### 3. Test Data Generation

**Tool Definition Tests:**
```go
func TestToolDefinitionCompleteness(t *testing.T) {
    definitions := GetToolDefinitions()
    mageTargets := extractMageTargetsFromFile("magefiles/magefile.go")
    
    for _, target := range mageTargets {
        assert.Contains(t, definitions, target, "Missing tool for Mage target")
    }
}
```

**Parameter Validation Tests:**
```go
func TestParameterValidation(t *testing.T) {
    testCases := []struct {
        tool   string
        params map[string]interface{}
        valid  bool
    }{
        {"release_publish", map[string]interface{}{"version": "1.0.0"}, true},
        {"release_publish", map[string]interface{}{}, false},
        {"build_binary", map[string]interface{}{}, true},
    }
    
    for _, tc := range testCases {
        err := validateToolParameters(tc.tool, tc.params)
        if tc.valid {
            assert.NoError(t, err)
        } else {
            assert.Error(t, err)
        }
    }
}
```

### 4. Performance Testing

**Metrics to Measure:**
- Tool registration time
- Parameter validation latency
- Execution startup overhead
- Memory usage during concurrent executions
- Resource cleanup efficiency

**Performance Targets:**
- Tool registration: < 100ms for all 22 tools
- Parameter validation: < 10ms per tool
- Execution startup: < 500ms overhead
- Memory usage: < 50MB per concurrent execution

## Implementation Plan

### Phase 1: Core Infrastructure (Week 1)
1. Extend `ExecutorConfig` with tool-specific timeouts
2. Update `Executor` to support timeout configuration
3. Add tool definition validation functions
4. Implement enhanced error handling

### Phase 2: Tool Registry (Week 2)
1. Define all 22 tool definitions with complete schemas
2. Implement parameter validation for `release_publish`
3. Add namespace-based tool organization
4. Create tool discovery and listing functions

### Phase 3: Integration (Week 3)
1. Integrate enhanced tools with existing MCP server
2. Update server initialization to register all tools
3. Add configuration for tool-specific timeouts
4. Implement comprehensive error formatting

### Phase 4: Testing and Validation (Week 4)
1. Implement unit tests for all components
2. Add property-based tests for parameter validation
3. Create integration tests with real Mage targets
4. Performance testing and optimization

### Phase 5: Documentation and Deployment (Week 5)
1. Update tool documentation and schemas
2. Add usage examples and troubleshooting guides
3. Deploy to development environment
4. Conduct end-to-end validation

## Risk Mitigation

### 1. Mage Binary Availability
**Risk**: Mage binary not available in PATH
**Mitigation**: Add startup validation to check for Mage binary, provide clear error message with installation instructions

### 2. Timeout Configuration
**Risk**: Inappropriate timeout values causing premature termination
**Mitigation**: Extensive testing with real workloads, configurable timeouts per tool, monitoring and alerting

### 3. Parameter Validation
**Risk**: Invalid parameters causing Mage execution failures
**Mitigation**: Comprehensive parameter validation, schema-based validation, input sanitization

### 4. Resource Management
**Risk**: Resource leaks from long-running or failed executions
**Mitigation**: Proper context cancellation, resource cleanup in defer blocks, monitoring for resource usage

### 5. Concurrent Execution
**Risk**: Race conditions or resource conflicts during concurrent tool execution
**Mitigation**: Execution isolation, proper synchronization, stress testing with concurrent operations

## 📝 Suggested Memory Persistence

**Type**: Architecture Decision  
**Path**: `.basic-memory/decisions/adr-2026-01-17-mage-mcp-server-exposure.md`  
**Summary**: Designed comprehensive MCP tool exposure for all 22 Mage targets with timeout management, parameter validation, and robust error handling following existing patterns.