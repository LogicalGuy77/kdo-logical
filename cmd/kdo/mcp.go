package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/actualyze-ai/kdo/internal/mcp"
	"github.com/actualyze-ai/kdo/internal/version"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

// mcpWorktree is the worktree path override for memory tools.
var mcpWorktree string

// mcpSessionID is the session ID override for memory tools.
var mcpSessionID string

const (
	// shutdownTimeout is the maximum time to wait for graceful shutdown.
	shutdownTimeout = 5 * time.Second
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Model Context Protocol server commands",
	Long: `Commands for the Model Context Protocol (MCP) server.

The MCP server exposes all Mage build targets as MCP tools,
enabling AI assistants to interact with the KodeOps build system.

Examples:
  kdo mcp serve              # Start the MCP server
  kdo mcp serve --verbose    # Start with verbose logging`,
}

var mcpServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the MCP server",
	Long: `Start an MCP server that exposes Mage build targets and memory tools.

The server communicates via stdio using the JSON-RPC protocol.
AI assistants can connect to this server to invoke build, test,
lint, release, and memory operations.

Memory tools require a worktree path (auto-detected from current directory)
and session ID (auto-generated or provided via --session-id).

Examples:
  kdo mcp serve
  kdo mcp serve --verbose
  kdo mcp serve --session-id my-session
  kdo mcp serve --worktree /path/to/repo`,
	RunE: runMCPServe,
}

func init() {
	mcpCmd.AddCommand(mcpServeCmd)
	mcpServeCmd.Flags().StringVar(&mcpWorktree, "worktree", "",
		"worktree path for memory tools (default: current directory)")
	mcpServeCmd.Flags().StringVar(&mcpSessionID, "session-id", "",
		"session ID for memory tools (default: auto-generated UUID)")
}

// runMCPServe creates and starts the MCP server.
func runMCPServe(cmd *cobra.Command, args []string) error {
	// Get worktree path (auto-detect or from flag)
	worktreePath, err := getWorktreePath(mcpWorktree)
	if err != nil {
		return fmt.Errorf("getting worktree path: %w", err)
	}

	// Get session ID (auto-generate or from flag)
	mcpCurrentSessionID := getOrGenerateSessionID(mcpSessionID)

	if verbose {
		fmt.Fprintf(os.Stderr, "Starting MCP server with session ID: %s\n", mcpCurrentSessionID)
		fmt.Fprintf(os.Stderr, "Worktree path: %s\n", worktreePath)
	}

	srv := mcp.NewServer(mcp.ServerConfig{
		Name:         "kdo",
		Version:      version.Get().Version,
		Verbose:      verbose,
		WorktreePath: worktreePath,
		SessionID:    mcpCurrentSessionID,
	})

	ctx, cancel := context.WithCancel(cmd.Context())
	defer cancel()

	sigChan := setupSignalHandler()
	errChan := startServer(ctx, srv)

	return waitForShutdown(ctx, cancel, sigChan, errChan)
}

// setupSignalHandler creates a channel for SIGTERM and SIGINT signals.
func setupSignalHandler() chan os.Signal {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)
	return sigChan
}

// startServer runs the MCP server in a goroutine and returns an error channel.
func startServer(ctx context.Context, srv *mcp.Server) chan error {
	errChan := make(chan error, 1)
	go func() {
		errChan <- srv.Serve(ctx)
	}()
	return errChan
}

// waitForShutdown handles signal-based or error-based shutdown.
func waitForShutdown(
	_ context.Context,
	cancel context.CancelFunc,
	sigChan chan os.Signal,
	errChan chan error,
) error {
	select {
	case sig := <-sigChan:
		return handleSignalShutdown(sig, cancel, errChan)
	case err := <-errChan:
		return handleServerError(err)
	}
}

// handleSignalShutdown processes graceful shutdown on signal receipt.
func handleSignalShutdown(sig os.Signal, cancel context.CancelFunc, errChan chan error) error {
	if verbose {
		fmt.Fprintf(os.Stderr, "Received signal %v, shutting down...\n", sig)
	}
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shutdownCancel()

	select {
	case err := <-errChan:
		return err
	case <-shutdownCtx.Done():
		fmt.Fprintln(os.Stderr, "Shutdown timed out")
		return nil
	}
}

// handleServerError logs and returns server errors.
func handleServerError(err error) error {
	if err != nil {
		fmt.Fprintf(os.Stderr, "MCP server error: %v\n", err)
	}
	return err
}

// getWorktreePath returns the provided worktree path or the current directory.
// The returned path is always absolute.
func getWorktreePath(provided string) (string, error) {
	if provided != "" {
		return filepath.Abs(provided)
	}
	return os.Getwd()
}

// getOrGenerateSessionID returns the provided session ID or generates a new UUID.
func getOrGenerateSessionID(provided string) string {
	if provided != "" {
		return provided
	}
	return uuid.New().String()
}
