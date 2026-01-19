//go:build mage

package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/mark3labs/mcp-go/server"
)

// MCPServer starts an isolated MCP server that exposes Mage targets
func MCPServer() error {
	srv := NewIsolatedMCPServer()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-sigChan
		os.Exit(0)
	}()

	return server.ServeStdio(srv)
}
