// Package mcp provides the Model Context Protocol server implementation.
//
// This package contains:
//   - MCP protocol handling using mark3labs/mcp-go
//   - Tool registration and dispatch for Mage targets
//   - Stdio transport for AI assistant integration
package mcp

import (
	"context"

	"github.com/mark3labs/mcp-go/server"
)

// ServerConfig holds configuration for the MCP server.
type ServerConfig struct {
	// Name is the server name announced to clients.
	Name string

	// Version is the server version announced to clients.
	Version string

	// Verbose enables verbose logging.
	Verbose bool

	// WorktreePath is the path to the repository root for memory tools.
	// If empty, memory tools will not be registered.
	WorktreePath string

	// SessionID is the unique identifier for the current session.
	// If empty, memory tools will not be registered.
	SessionID string
}

// Server wraps the mcp-go server with KodeOps-specific functionality.
type Server struct {
	config         ServerConfig
	mcpServer      *server.MCPServer
	executor       *Executor
	memoryHandlers *MemoryHandlers
}

// NewServer creates a new MCP server with all tools registered.
func NewServer(cfg ServerConfig) *Server {
	mcpServer := server.NewMCPServer(
		cfg.Name,
		cfg.Version,
		server.WithToolCapabilities(true),
		server.WithLogging(),
		server.WithRecovery(),
	)

	executor := NewExecutor(ExecutorConfig{
		Verbose: cfg.Verbose,
	})

	RegisterTools(mcpServer, executor)

	// Register memory tools if worktree path and session ID are provided
	var memoryHandlers *MemoryHandlers
	if cfg.WorktreePath != "" && cfg.SessionID != "" {
		memoryHandlers = NewMemoryHandlers(cfg.WorktreePath, cfg.SessionID)
		RegisterMemoryTools(mcpServer, memoryHandlers)
	}

	return &Server{
		config:         cfg,
		mcpServer:      mcpServer,
		executor:       executor,
		memoryHandlers: memoryHandlers,
	}
}

// Serve starts the MCP server and blocks until shutdown.
func (s *Server) Serve(ctx context.Context) error {
	return server.ServeStdio(s.mcpServer)
}

// GetServerInfo returns the server name and version for testing.
func (s *Server) GetServerInfo() (name, version string) {
	return s.config.Name, s.config.Version
}

// GetMCPServer returns the underlying MCP server for testing.
func (s *Server) GetMCPServer() *server.MCPServer {
	return s.mcpServer
}

// GetMemoryHandlers returns the memory handlers for testing.
// Returns nil if memory tools are not configured.
func (s *Server) GetMemoryHandlers() *MemoryHandlers {
	return s.memoryHandlers
}
