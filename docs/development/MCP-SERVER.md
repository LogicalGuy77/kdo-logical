# Isolated MCP Server Documentation

## Overview

KodeOps includes an **isolated MCP (Model Context Protocol) server** built directly into the Mage build system. This server exposes all build targets as MCP tools, enabling AI assistants to interact with the build system while maintaining complete independence from the main codebase.

## Architecture

### Design Principles

1. **Build System Independence**: The MCP server remains functional even when the main codebase has compilation errors
2. **Complete Isolation**: Uses `//go:build mage` build tags and imports only standard library, Mage framework, and MCP protocol libraries
3. **CLI-Based Execution**: Executes Mage targets via subprocess calls rather than Go function calls
4. **No Circular Dependencies**: MCP server has zero dependencies on main application code

### Component Structure

```
magefiles/
├── magefile.go       # Main build targets (existing)
├── mcp-server.go     # MCP server entry point
├── mcp-isolated.go   # Server core logic and registration
├── mcp-tools.go      # Tool definitions for all 26 Mage targets
├── mcp-executor.go   # Subprocess execution engine
└── mcp-handlers.go   # MCP tool handlers and parameter validation
```

### Benefits of Isolation

- **Development Continuity**: Fix broken builds using AI assistance when main code won't compile
- **Reliability**: Build tools always available regardless of codebase state
- **Reduced Friction**: No complex dependency management between build system and application
- **Maintainability**: Clear separation of concerns with well-defined interfaces

## Usage

### Starting the MCP Server

```bash
# Start MCP server (blocks, waiting for STDIO communication)
mage mcpServer
```

The server uses STDIO for communication following the MCP specification, making it compatible with any MCP client.

### AI Assistant Integration

Configure your AI assistant to use the KodeOps MCP server:

```json
{
  "mcpServers": {
    "kdo-mage": {
      "command": "mage",
      "args": ["mcpServer"],
      "cwd": "/path/to/kdo"
    }
  }
}
```

### OpenCode Integration

For OpenCode-based assistants, add the server to your OpenCode configuration:

```json
{
  "mcpServers": {
    "kdo-build": {
      "command": "mage",
      "args": ["mcpServer"],
      "cwd": ".",
      "description": "KodeOps build system integration"
    }
  }
}
```

## Available Tools

The MCP server exposes 26 tools covering all build operations:

### Build Namespace
- **`build_binary`**: Build kdo binary for current OS/architecture
- **`build_all`**: Build kdo for all supported platforms
- **`build_clean`**: Remove build artifacts (bin/, coverage files)

### Test Namespace
- **`test_unit`**: Run unit tests with race detection (includes magefiles tests)
- **`test_integration`**: Run integration tests (requires KDO_INTEGRATION=1)
- **`test_property`**: Run property-based tests using gopter
- **`test_coverage`**: Run tests and generate HTML coverage report
- **`test_all`**: Run all test types: unit, integration, and property-based tests
- **`test_container`**: Run container command tests (requires OPENROUTER_API_KEY)

### Lint Namespace
- **`lint_check`**: Run golangci-lint on all Go files
- **`lint_fmt`**: Format all Go source files
- **`lint_sanity`**: Run fmt, lint, and unit tests for quick validation

### Docker Namespace
- **`docker_buildprod`**: Build the production Docker image
- **`docker_builddev`**: Build the development Docker image
- **`docker_build`**: Build both production and development Docker images
- **`docker_push`**: Push the production image to GitHub Container Registry
- **`docker_multiarch`**: Build and push multi-arch production images

### Dev Namespace
- **`dev_start`**: Launch an interactive development container
- **`dev_rebuild`**: Remove the dev image and rebuild from scratch

### Release Namespace
- **`release_check`**: Validate the goreleaser configuration
- **`release_dry`**: Perform a dry-run release build locally without publishing
- **`release_local`**: Build release artifacts locally without publishing
- **`release_full`**: Build all release artifacts locally (binaries + containers)
- **`release_publish`**: Create git tag and trigger GitHub Actions release (requires `version` parameter)
- **`release_e2e`**: Perform end-to-end release validation

### Other Tools
- **`setup`**: Install development dependencies (golangci-lint, goreleaser)
- **`ci`**: Run the full CI pipeline: lint, test, build

## Tool Parameters

Most tools require no parameters and execute directly. The following tools accept parameters:

### `release_publish`
- **`version`** (string, required): Version to release (e.g., '1.0.0')

## Implementation Details

### Execution Model

All tools execute via subprocess calls to maintain isolation:

```go
func (e *IsolatedExecutor) ExecuteMageTarget(ctx context.Context, target string, args ...string) (string, error) {
    execCtx, cancel := context.WithTimeout(ctx, e.timeout)
    defer cancel()
    
    cmdArgs := append([]string{target}, args...)
    cmd := exec.CommandContext(execCtx, "mage", cmdArgs...)
    
    var output bytes.Buffer
    cmd.Stdout = &output
    cmd.Stderr = &output
    
    err := cmd.Run()
    outputStr := output.String()
    
    if err != nil {
        return outputStr, fmt.Errorf("mage target failed: %w", err)
    }
    
    return outputStr, nil
}
```

### Parameter Validation

The server uses MCP-Go's built-in parameter validation:

```go
func extractArgs(def IsolatedToolDef, request *mcplib.CallToolRequest) ([]string, error) {
    var args []string
    
    for _, param := range def.Parameters {
        switch param.Type {
        case "string":
            if param.Required {
                value, err := request.RequireString(param.Name)
                if err != nil {
                    return nil, err
                }
                args = append(args, value)
            } else {
                value := request.GetString(param.Name, "")
                if value != "" {
                    args = append(args, value)
                }
            }
        // ... other types
        }
    }
    
    return args, nil
}
```

### Error Handling

The server provides comprehensive error handling:

1. **Validation Errors**: Missing required parameters, type mismatches
2. **Execution Errors**: Mage target failures, timeouts
3. **System Errors**: Process execution issues, context cancellation

Errors are returned as MCP error responses with detailed messages including command output when available.

### Timeout Configuration

All tool executions have a 30-minute timeout to prevent hanging:

```go
type IsolatedExecutor struct {
    timeout time.Duration  // 30 * time.Minute
}
```

## Troubleshooting

### Server Won't Start

1. **Check Mage Installation**:
   ```bash
   which mage
   mage -l
   ```

2. **Verify Go Version**:
   ```bash
   go version  # Should be 1.24+
   ```

3. **Check Dependencies**:
   ```bash
   cd /path/to/kdo
   go mod tidy
   mage -l  # Should list mcpServer target
   ```

### Tool Execution Fails

1. **Check Command Output**: The MCP error response includes the full command output
2. **Test Manually**: Try running the Mage target directly: `mage <target>`
3. **Verify Environment**: Ensure all required environment variables are set
4. **Check Permissions**: Verify file system permissions for build artifacts

### AI Assistant Integration Issues

1. **Verify MCP Configuration**: Check that the command and args are correct in your AI assistant's MCP configuration
2. **Test Connection**: Manually start the server and check it responds to STDIO
3. **Check Working Directory**: Ensure the `cwd` is set correctly in the MCP configuration

## Example AI Interactions

### Build and Test Workflow

```
AI: I'll help you build and test your project. Let me start by building the binary.

[Uses build_binary tool]

AI: Build completed successfully! Now let me run the unit tests to make sure everything works.

[Uses test_unit tool]

AI: All tests passed! The build is ready.
```

### Release Workflow

```
User: Please create a release version 1.2.0

AI: I'll help you create a release. Let me first validate the release configuration.

[Uses release_check tool]

AI: Release configuration is valid. Now I'll create the release tag and trigger the workflow.

[Uses release_publish tool with version="1.2.0"]

AI: Release 1.2.0 has been created and the GitHub Actions workflow is now running.
```

### Development Container Workflow

```
User: I need to update the development environment

AI: I'll rebuild the development container to ensure you have the latest dependencies.

[Uses dev_rebuild tool]

AI: Development container has been rebuilt successfully. You can now start it with clean dependencies.
```

## Contributing

When adding new Mage targets, remember to update the MCP tool definitions:

1. Add the new target to `magefiles/mcp-tools.go` in the appropriate namespace
2. Include proper parameter definitions if the target accepts arguments
3. Update this documentation to list the new tool
4. Test the integration by starting the MCP server and verifying the tool appears in the tool list

## Security Considerations

- The MCP server has the same access level as the Mage build system
- All tools execute with the permissions of the user running the server
- Environment variables are inherited from the server process
- No authentication is built into the MCP protocol - ensure secure communication channels

## Performance

- Tool execution time depends on the underlying Mage target
- Most build operations complete within seconds to minutes
- Release operations may take longer due to multi-platform builds
- The 30-minute timeout prevents indefinite hangs while allowing for long-running operations