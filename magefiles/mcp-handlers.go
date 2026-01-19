//go:build mage

package main

import (
	"context"
	"fmt"
	"strconv"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func createMCPTool(def IsolatedToolDef) mcplib.Tool {
	opts := []mcplib.ToolOption{
		mcplib.WithDescription(def.Description),
	}

	for _, param := range def.Parameters {
		opts = append(opts, createParamOption(param))
	}

	return mcplib.NewTool(def.Name, opts...)
}

func createParamOption(param IsolatedParam) mcplib.ToolOption {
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

func createMageHandler(def IsolatedToolDef) server.ToolHandlerFunc {
	executor := NewIsolatedExecutor()

	return func(ctx context.Context, request mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		args, err := extractArgs(def, &request)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		output, err := executor.ExecuteMageTarget(ctx, def.MageTarget, args...)
		if err != nil {
			errorMsg := err.Error()
			if output != "" {
				errorMsg = fmt.Sprintf("%s\n\nOutput:\n%s", errorMsg, output)
			}
			return mcplib.NewToolResultError(errorMsg), nil
		}

		return mcplib.NewToolResultText(output), nil
	}
}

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
		case "number":
			if param.Required {
				value, err := request.RequireFloat(param.Name)
				if err != nil {
					return nil, err
				}
				args = append(args, strconv.FormatFloat(value, 'f', -1, 64))
			} else {
				value := request.GetFloat(param.Name, 0.0)
				if value != 0.0 {
					args = append(args, strconv.FormatFloat(value, 'f', -1, 64))
				}
			}
		case "boolean":
			if param.Required {
				value, err := request.RequireBool(param.Name)
				if err != nil {
					return nil, err
				}
				args = append(args, strconv.FormatBool(value))
			} else {
				value := request.GetBool(param.Name, false)
				args = append(args, strconv.FormatBool(value))
			}
		default:
			// Default to string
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
		}
	}

	return args, nil
}
