//go:build mage

package main

import (
	"github.com/mark3labs/mcp-go/server"
)

type IsolatedMCPServer struct {
	mcpServer *server.MCPServer
}

func NewIsolatedMCPServer() *server.MCPServer {
	srv := server.NewMCPServer(
		"kdo-mage",
		"1.0.0",
		server.WithToolCapabilities(true),
		server.WithLogging(),
		server.WithRecovery(),
	)

	registerMageTools(srv)
	return srv
}

func registerMageTools(srv *server.MCPServer) {
	tools := getIsolatedToolDefinitions()

	for _, tool := range tools {
		srv.AddTool(
			createMCPTool(tool),
			createMageHandler(tool),
		)
	}
}
