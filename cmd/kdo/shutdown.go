package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"
)

const (
	// DefaultShutdownTimeout is the maximum time to wait for graceful shutdown.
	// Per 12-Factor App principles (Factor IX: Disposability), processes should
	// shut down gracefully within a reasonable timeout.
	// Requirement 12.3: In-progress operations MUST complete within timeout.
	DefaultShutdownTimeout = 10 * time.Second

	// MaxShutdownTimeout is the absolute maximum time before forced exit.
	// This ensures the process never hangs indefinitely.
	// Requirement 12.5: Shutdown MUST complete within 30 seconds.
	MaxShutdownTimeout = 30 * time.Second
)

// ShutdownManager handles graceful shutdown for the CLI application.
// It implements 12-Factor App Factor IX: Disposability.
type ShutdownManager struct {
	ctx        context.Context
	cancel     context.CancelFunc
	cleanupFns []func()
	mu         sync.Mutex
	done       chan struct{}
}

// NewShutdownManager creates a new shutdown manager with signal handling.
func NewShutdownManager(parent context.Context) *ShutdownManager {
	ctx, cancel := context.WithCancel(parent)
	sm := &ShutdownManager{
		ctx:    ctx,
		cancel: cancel,
		done:   make(chan struct{}),
	}
	sm.setupSignalHandler()
	return sm
}

// Context returns the context that will be canceled on shutdown.
func (sm *ShutdownManager) Context() context.Context {
	return sm.ctx
}

// RegisterCleanup registers a cleanup function to be called during shutdown.
// Cleanup functions are called in reverse order of registration (LIFO).
func (sm *ShutdownManager) RegisterCleanup(fn func()) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.cleanupFns = append(sm.cleanupFns, fn)
}

// setupSignalHandler sets up handlers for shutdown signals.
// Uses platform-specific signals via getShutdownSignals.
func (sm *ShutdownManager) setupSignalHandler() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, getShutdownSignals()...)

	go func() {
		select {
		case sig := <-sigChan:
			sm.handleShutdown(sig)
		case <-sm.ctx.Done():
			// Context canceled by other means
		}
	}()
}

// handleShutdown processes the shutdown signal.
func (sm *ShutdownManager) handleShutdown(sig os.Signal) {
	if verbose {
		fmt.Fprintf(os.Stderr, "\nReceived signal %v, initiating graceful shutdown...\n", sig)
	}

	// Cancel context to signal all operations to stop
	sm.cancel()

	// Run cleanup with timeout
	cleanupDone := make(chan struct{})
	go func() {
		sm.runCleanup()
		close(cleanupDone)
	}()

	select {
	case <-cleanupDone:
		if verbose {
			fmt.Fprintln(os.Stderr, "Graceful shutdown completed")
		}
	case <-time.After(DefaultShutdownTimeout):
		fmt.Fprintln(os.Stderr, "Shutdown timeout exceeded, forcing exit")
	}

	close(sm.done)
}

// runCleanup executes all registered cleanup functions in reverse order.
func (sm *ShutdownManager) runCleanup() {
	sm.mu.Lock()
	fns := make([]func(), len(sm.cleanupFns))
	copy(fns, sm.cleanupFns)
	sm.mu.Unlock()

	// Execute in reverse order (LIFO)
	for i := len(fns) - 1; i >= 0; i-- {
		fns[i]()
	}
}

// Wait blocks until shutdown is complete or max timeout is reached.
func (sm *ShutdownManager) Wait() {
	select {
	case <-sm.done:
	case <-time.After(MaxShutdownTimeout):
		fmt.Fprintln(os.Stderr, "Maximum shutdown timeout exceeded")
	}
}

// globalShutdownManager is the singleton shutdown manager for the CLI.
var globalShutdownManager *ShutdownManager

// initShutdownManager initializes the global shutdown manager.
// This should be called once at application startup.
func initShutdownManager() {
	globalShutdownManager = NewShutdownManager(context.Background())
}

// getShutdownContext returns the shutdown-aware context.
// Commands should use this context for all operations.
func getShutdownContext() context.Context {
	if globalShutdownManager == nil {
		return context.Background()
	}
	return globalShutdownManager.Context()
}

// registerCleanup registers a cleanup function for graceful shutdown.
func registerCleanup(fn func()) {
	if globalShutdownManager != nil {
		globalShutdownManager.RegisterCleanup(fn)
	}
}
