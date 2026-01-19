// Package mcp provides the Model Context Protocol server implementation.
package mcp

import (
	"context"
	"fmt"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// ToolDefinition describes an MCP tool mapped to a Mage target.
type ToolDefinition struct {
	// Name is the MCP tool name (e.g., "build_binary").
	Name string

	// Description explains what the tool does.
	Description string

	// MageTarget is the Mage target to execute (e.g., "Build.Binary").
	MageTarget string

	// Parameters defines the tool's input parameters.
	Parameters []ParameterDef
}

// ParameterDef describes a tool parameter.
type ParameterDef struct {
	// Name is the parameter name.
	Name string

	// Type is the parameter type (e.g., "string", "number", "boolean").
	Type string

	// Description explains the parameter.
	Description string

	// Required indicates if the parameter is mandatory.
	Required bool
}

// GetToolDefinitions returns all tool definitions for Mage targets.
// This function returns 22 tool definitions covering all Mage namespaces.
//
//nolint:funlen // This is a data definition function listing all 23 tools
func GetToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		// Build namespace tools
		{
			Name:        "build_binary",
			Description: "Build kdo binary for the current OS/architecture",
			MageTarget:  "build:binary",
		},
		{
			Name:        "build_all",
			Description: "Build kdo for all supported platforms (linux/darwin/windows, amd64/arm64)",
			MageTarget:  "build:all",
		},
		{
			Name:        "build_clean",
			Description: "Remove build artifacts (bin/, coverage files)",
			MageTarget:  "build:clean",
		},

		// Test namespace tools
		{
			Name:        "test_unit",
			Description: "Run unit tests with race detection (includes magefiles tests)",
			MageTarget:  "test:unit",
		},
		{
			Name:        "test_integration",
			Description: "Run integration tests (requires KDO_INTEGRATION=1)",
			MageTarget:  "test:integration",
		},
		{
			Name:        "test_property",
			Description: "Run property-based tests using gopter",
			MageTarget:  "test:property",
		},
		{
			Name:        "test_coverage",
			Description: "Run tests and generate HTML coverage report",
			MageTarget:  "test:coverage",
		},
		{
			Name:        "test_all",
			Description: "Run all test types: unit, integration, and property-based tests",
			MageTarget:  "test:all",
		},

		// Lint namespace tools
		{
			Name:        "lint_check",
			Description: "Run golangci-lint on all Go files",
			MageTarget:  "lint:check",
		},
		{
			Name:        "lint_fmt",
			Description: "Format all Go source files",
			MageTarget:  "lint:fmt",
		},
		{
			Name:        "lint_sanity",
			Description: "Run fmt, lint, and unit tests for quick validation",
			MageTarget:  "lint:sanity",
		},

		// Docker namespace tools
		{
			Name:        "docker_build_prod",
			Description: "Build the production Docker image",
			MageTarget:  "docker:buildProd",
		},
		{
			Name:        "docker_build_dev",
			Description: "Build the development Docker image",
			MageTarget:  "docker:buildDev",
		},
		{
			Name:        "docker_build",
			Description: "Build both production and development Docker images",
			MageTarget:  "docker:build",
		},
		{
			Name:        "docker_push",
			Description: "Push the production image to GitHub Container Registry",
			MageTarget:  "docker:push",
		},
		{
			Name:        "docker_multiarch",
			Description: "Build and push multi-arch production images",
			MageTarget:  "docker:multiarch",
		},

		// Release namespace tools
		{
			Name:        "release_check",
			Description: "Validate the goreleaser configuration",
			MageTarget:  "release:check",
		},
		{
			Name:        "release_dry",
			Description: "Perform a dry-run release build locally without publishing",
			MageTarget:  "release:dry",
		},
		{
			Name:        "release_local",
			Description: "Build release artifacts locally without publishing",
			MageTarget:  "release:local",
		},
		{
			Name:        "release_full",
			Description: "Build all release artifacts locally (binaries + containers)",
			MageTarget:  "release:full",
		},
		{
			Name:        "release_publish",
			Description: "Create a git tag and push to trigger GitHub Actions release workflow",
			MageTarget:  "release:publish",
			Parameters: []ParameterDef{
				{
					Name:        "version",
					Type:        "string",
					Description: "The version to release (e.g., '1.0.0' or 'v1.0.0')",
					Required:    true,
				},
			},
		},

		// Setup and CI tools
		{
			Name:        "setup",
			Description: "Install development dependencies (golangci-lint, goreleaser)",
			MageTarget:  "setup",
		},
		{
			Name:        "ci",
			Description: "Run the full CI pipeline: lint, test, build",
			MageTarget:  "ci",
		},
	}
}

// RegisterTools adds all Mage target tools to the MCP server.
func RegisterTools(srv *server.MCPServer, executor *Executor) {
	definitions := GetToolDefinitions()

	for _, def := range definitions {
		tool := createTool(def)
		handler := createHandler(def, executor)
		srv.AddTool(tool, handler)
	}
}

// createTool creates an MCP tool from a tool definition.
func createTool(def ToolDefinition) mcplib.Tool {
	opts := []mcplib.ToolOption{
		mcplib.WithDescription(def.Description),
	}

	for _, param := range def.Parameters {
		opts = append(opts, createParameterOption(param))
	}

	return mcplib.NewTool(def.Name, opts...)
}

// createParameterOption creates an MCP parameter option from a parameter definition.
func createParameterOption(param ParameterDef) mcplib.ToolOption {
	var opts []mcplib.PropertyOption

	opts = append(opts, mcplib.Description(param.Description))

	if param.Required {
		opts = append(opts, mcplib.Required())
	}

	switch param.Type {
	case "string":
		return mcplib.WithString(param.Name, opts...)
	case "number":
		return mcplib.WithNumber(param.Name, opts...)
	case "boolean":
		return mcplib.WithBoolean(param.Name, opts...)
	default:
		return mcplib.WithString(param.Name, opts...)
	}
}

// ToolHandler is the function signature for MCP tool handlers.
// This is an alias for server.ToolHandlerFunc.
type ToolHandler = server.ToolHandlerFunc

// StringRequester is an interface for extracting string parameters.
// This allows for testing without the full MCP request.
type StringRequester interface {
	RequireString(name string) (string, error)
}

// createHandler creates a tool handler that executes the Mage target.
func createHandler(def ToolDefinition, executor *Executor) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		args, err := ValidateAndExtractArgs(def, &request)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		result := executor.Execute(ctx, def.MageTarget, args...)

		if result.Error != nil {
			return mcplib.NewToolResultError(formatErrorOutput(result)), nil
		}

		return mcplib.NewToolResultText(result.Output), nil
	}
}

// ValidateAndExtractArgs validates required parameters and extracts arguments.
// This function is exported for testing purposes.
func ValidateAndExtractArgs(def ToolDefinition, request StringRequester) ([]string, error) {
	var args []string

	for _, param := range def.Parameters {
		if param.Required {
			value, err := request.RequireString(param.Name)
			if err != nil {
				return nil, fmt.Errorf("missing required parameter: %s", param.Name)
			}

			if value == "" {
				return nil, fmt.Errorf("parameter %q cannot be empty", param.Name)
			}

			args = append(args, value)
		} else {
			if value, err := request.RequireString(param.Name); err == nil {
				args = append(args, value)
			}
		}
	}

	return args, nil
}

// formatErrorOutput formats the error result for display.
func formatErrorOutput(result ExecuteResult) string {
	if result.Output != "" {
		return fmt.Sprintf("%s\n\nOutput:\n%s", result.Error.Error(), result.Output)
	}

	return result.Error.Error()
}
