# Design Document: MCP Server Integration

## Overview

This design describes the integration of a Model Context Protocol (MCP) server into the `kdo` binary. The MCP server exposes all Mage build targets as callable tools, enabling AI assistants to interact with the KodeOps build system through the standardized MCP protocol.

The implementation uses the `mark3labs/mcp-go` framework, which provides:
- Clean, idiomatic Go API for MCP servers
- Built-in stdio transport support
- Type-safe tool parameter handling
- JSON schema generation for tool inputs
- Support for MCP specification versions 2024-11-05 through 2025-06-18

## Architecture

```mermaid
graph TB
    subgraph "kdo Binary"
        CLI[Cobra CLI]
        MCP[MCP Command]
        Server[MCP Server]
        Registry[Tool Registry]
        Executor[Mage Executor]
    end
    
    subgraph "External"
        Client[MCP Client<br/>AI Assistant]
        Mage[Mage Targets]
    end
    
    Client -->|stdio JSON-RPC| Server
    CLI --> MCP
    MCP --> Server
    Server --> Registry
    Registry --> Executor
    Executor -->|exec| Mage
```

### Component Responsibilities

1. **MCP Command** (`cmd/kdo/mcp.go`): Cobra command that starts the MCP server
2. **MCP Server** (`internal/mcp/server.go`): Handles protocol communication using `mark3labs/mcp-go`
3. **Tool Registry** (`internal/mcp/tools.go`): Defines and registers all Mage target tools
4. **Mage Executor** (`internal/mcp/executor.go`): Executes Mage targets and captures output

## Components and Interfaces

### MCP Command

```go
// cmd/kdo/mcp.go
package main

var mcpCmd = &cobra.Command{
    Use:   "mcp",
    Short: "Model Context Protocol server commands",
}

var mcpServeCmd = &cobra.Command{
    Use:   "serve",
    Short: "Start the MCP server",
    Long:  "Start an MCP server that exposes Mage build targets as tools.",
    RunE:  runMCPServe,
}

func runMCPServe(cmd *cobra.Command, args []string) error {
    srv := mcp.NewServer(mcp.ServerConfig{
        Name:    "kdo",
        Version: version.Get().Version,
        Verbose: verbose,
    })
    return srv.Serve(cmd.Context())
}
```

### Server Interface

```go
// internal/mcp/server.go
package mcp

import (
    "context"
    "github.com/mark3labs/mcp-go/mcp"
    "github.com/mark3labs/mcp-go/server"
)

// ServerConfig holds configuration for the MCP server.
type ServerConfig struct {
    Name    string
    Version string
    Verbose bool
}

// Server wraps the mcp-go server with KodeOps-specific functionality.
type Server struct {
    config    ServerConfig
    mcpServer *server.MCPServer
    executor  *Executor
}

// NewServer creates a new MCP server with all tools registered.
func NewServer(cfg ServerConfig) *Server

// Serve starts the MCP server and blocks until shutdown.
func (s *Server) Serve(ctx context.Context) error
```

### Tool Registry Interface

```go
// internal/mcp/tools.go
package mcp

import (
    "context"
    mcplib "github.com/mark3labs/mcp-go/mcp"
)

// ToolDefinition describes an MCP tool mapped to a Mage target.
type ToolDefinition struct {
    Name        string
    Description string
    MageTarget  string
    Parameters  []ParameterDef
}

// ParameterDef describes a tool parameter.
type ParameterDef struct {
    Name        string
    Type        string
    Description string
    Required    bool
}

// RegisterTools adds all Mage target tools to the MCP server.
func RegisterTools(srv *server.MCPServer, executor *Executor)

// GetToolDefinitions returns all tool definitions for testing.
func GetToolDefinitions() []ToolDefinition
```

### Executor Interface

```go
// internal/mcp/executor.go
package mcp

import (
    "context"
    "time"
)

// ExecutorConfig holds configuration for the Mage executor.
type ExecutorConfig struct {
    WorkDir string
    Timeout time.Duration
    Verbose bool
}

// Executor runs Mage targets and captures output.
type Executor struct {
    config ExecutorConfig
}

// NewExecutor creates a new Mage executor.
func NewExecutor(cfg ExecutorConfig) *Executor

// ExecuteResult holds the result of a Mage target execution.
type ExecuteResult struct {
    Output   string
    ExitCode int
    Duration time.Duration
    Error    error
}

// Execute runs a Mage target with optional arguments.
func (e *Executor) Execute(ctx context.Context, target string, args ...string) ExecuteResult
```

## Data Models

### Tool Catalog

The tool catalog maps Mage namespaces to MCP tools:

| MCP Tool Name | Mage Target | Description | Parameters |
|---------------|-------------|-------------|------------|
| `build_binary` | `Build.Binary` | Build kdo for current OS/arch | None |
| `build_all` | `Build.All` | Build kdo for all platforms | None |
| `build_clean` | `Build.Clean` | Remove build artifacts | None |
| `test_unit` | `Test.Unit` | Run unit tests with race detection | None |
| `test_integration` | `Test.Integration` | Run integration tests | None |
| `test_property` | `Test.Property` | Run property-based tests | None |
| `test_coverage` | `Test.Coverage` | Generate coverage report | None |
| `test_all` | `Test.All` | Run all test types | None |
| `lint_check` | `Lint.Check` | Run golangci-lint | None |
| `lint_fmt` | `Lint.Fmt` | Format Go source files | None |
| `lint_sanity` | `Lint.Sanity` | Run fmt, lint, and unit tests | None |
| `docker_build_prod` | `Docker.BuildProd` | Build production Docker image | None |
| `docker_build_dev` | `Docker.BuildDev` | Build development Docker image | None |
| `docker_build` | `Docker.Build` | Build both Docker images | None |
| `docker_push` | `Docker.Push` | Push production image | None |
| `docker_multiarch` | `Docker.Multiarch` | Build multi-arch images | None |
| `release_check` | `Release.Check` | Validate goreleaser config | None |
| `release_dry` | `Release.Dry` | Dry-run release build | None |
| `release_local` | `Release.Local` | Build release artifacts locally | None |
| `release_full` | `Release.Full` | Build all release artifacts | None |
| `release_publish` | `Release.Publish` | Create and push release tag | `version` (string, required) |
| `setup` | `Setup` | Install dev dependencies | None |
| `ci` | `CI` | Run full CI pipeline | None |

### MCP Protocol Messages

```go
// Initialize request/response
type InitializeRequest struct {
    ProtocolVersion string `json:"protocolVersion"`
    Capabilities    struct{} `json:"capabilities"`
    ClientInfo      struct {
        Name    string `json:"name"`
        Version string `json:"version"`
    } `json:"clientInfo"`
}

type InitializeResponse struct {
    ProtocolVersion string `json:"protocolVersion"`
    Capabilities    struct {
        Tools struct{} `json:"tools"`
    } `json:"capabilities"`
    ServerInfo struct {
        Name    string `json:"name"`
        Version string `json:"version"`
    } `json:"serverInfo"`
}

// Tool call request/response
type CallToolRequest struct {
    Name      string         `json:"name"`
    Arguments map[string]any `json:"arguments"`
}

type CallToolResult struct {
    Content []ContentBlock `json:"content"`
    IsError bool           `json:"isError,omitempty"`
}

type ContentBlock struct {
    Type string `json:"type"`
    Text string `json:"text"`
}
```



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Server Version Announcement

*For any* server configuration with a version string, when the server responds to an initialize request, the response SHALL contain a `serverInfo` object with `name` equal to "kdo" and `version` equal to the configured version.

**Validates: Requirements 1.2**

### Property 2: Tool Execution Returns Text Content

*For any* successful tool execution (where the underlying Mage target completes without error), the result SHALL contain at least one content block of type "text" with non-empty text.

**Validates: Requirements 2.4, 3.6, 4.4, 5.6, 6.5, 7.3, 7.4**

### Property 3: Failed Execution Returns Error Result

*For any* tool execution where the underlying Mage target fails (non-zero exit code), the result SHALL have `isError` set to true and contain a content block with the error message.

**Validates: Requirements 2.5**

### Property 4: Tool Metadata Completeness

*For any* tool in the registry, the tool SHALL have a non-empty description. Additionally, *for any* tool with parameters, each parameter SHALL have a JSON schema definition including type and description.

**Validates: Requirements 8.2, 8.3**

### Property 5: Invalid Parameters Return Validation Error

*For any* tool with required parameters, invoking the tool without providing the required parameters SHALL return an error result indicating the validation failure.

**Validates: Requirements 8.5**

### Property 6: Output Captures Both Streams

*For any* tool execution, the result text SHALL contain output from both stdout and stderr of the underlying Mage target execution (when both streams have content).

**Validates: Requirements 9.3**

### Property 7: JSON-RPC Response ID Matching

*For any* JSON-RPC request with a non-null `id` field, the corresponding response SHALL have an `id` field with the exact same value.

**Validates: Requirements 10.6**

## Error Handling

### Startup Errors

| Error Condition | Behavior |
|-----------------|----------|
| Invalid configuration | Exit with code 1, log error to stderr |
| Failed to create server | Exit with code 1, log error to stderr |
| Transport initialization failure | Exit with code 1, log error to stderr |

### Runtime Errors

| Error Condition | MCP Response |
|-----------------|--------------|
| Unknown tool name | Error result: "unknown tool: {name}" |
| Missing required parameter | Error result: "missing required parameter: {name}" |
| Invalid parameter type | Error result: "invalid parameter type for {name}: expected {type}" |
| Mage target execution failure | Error result with captured stderr |
| Execution timeout (30 min) | Error result: "execution timeout after 30 minutes" |
| Context cancellation | Error result: "execution cancelled" |

### Protocol Errors

| Error Condition | JSON-RPC Error |
|-----------------|----------------|
| Unknown method | Code -32601: "method not found" |
| Invalid JSON | Code -32700: "parse error" |
| Invalid request | Code -32600: "invalid request" |
| Invalid params | Code -32602: "invalid params" |

## Testing Strategy

### Dual Testing Approach

This feature requires both unit tests and property-based tests:

- **Unit tests**: Verify specific examples, edge cases, and integration points
- **Property tests**: Verify universal properties across all valid inputs

### Property-Based Testing Configuration

- **Framework**: `github.com/leanovate/gopter` (already used in the project)
- **Minimum iterations**: 100 per property test
- **Tag format**: `**Feature: mcp-server-integration, Property {number}: {property_text}**`

### Test Categories

#### Unit Tests

1. **Server Lifecycle Tests** (`internal/mcp/server_test.go`)
   - Server creation with valid config
   - Server startup and shutdown
   - Signal handling (SIGTERM, SIGINT)
   - Verbose logging behavior

2. **Tool Registry Tests** (`internal/mcp/tools_test.go`)
   - All expected tools are registered
   - Tool schemas are valid JSON Schema
   - `release_publish` has required `version` parameter
   - Tool descriptions are non-empty

3. **Executor Tests** (`internal/mcp/executor_test.go`)
   - Working directory is respected
   - Environment variables are inherited
   - Timeout handling
   - Output capture (stdout + stderr)

4. **Protocol Tests** (`internal/mcp/protocol_test.go`)
   - Initialize request/response
   - Tools list request/response
   - Tool call request/response
   - Unknown method error
   - Invalid request error

#### Property Tests

1. **Property 1: Server Version** (`internal/mcp/server_property_test.go`)
   - Generate random version strings
   - Verify server reports correct version in initialize response

2. **Property 2: Tool Execution Output** (`internal/mcp/executor_property_test.go`)
   - Generate successful execution results
   - Verify all contain text content

3. **Property 3: Error Results** (`internal/mcp/executor_property_test.go`)
   - Generate failed execution results
   - Verify all have isError=true and error message

4. **Property 4: Tool Metadata** (`internal/mcp/tools_property_test.go`)
   - For all tools in registry
   - Verify description exists and parameters have schemas

5. **Property 5: Parameter Validation** (`internal/mcp/tools_property_test.go`)
   - For tools with required parameters
   - Verify missing parameters return validation error

6. **Property 6: Output Streams** (`internal/mcp/executor_property_test.go`)
   - Generate executions with both stdout and stderr
   - Verify both are captured in result

7. **Property 7: JSON-RPC ID** (`internal/mcp/protocol_property_test.go`)
   - Generate random request IDs (string, number, null)
   - Verify response ID matches request ID

#### Integration Tests

1. **End-to-End MCP Communication** (`test/integration/mcp_test.go`)
   - Start server as subprocess
   - Send initialize request
   - List tools
   - Call a simple tool (e.g., `build_clean`)
   - Verify response format

### Test File Structure

```
internal/mcp/
├── server.go
├── server_test.go
├── server_property_test.go
├── tools.go
├── tools_test.go
├── tools_property_test.go
├── executor.go
├── executor_test.go
├── executor_property_test.go
├── protocol_test.go
└── protocol_property_test.go

test/integration/
└── mcp_test.go
```
