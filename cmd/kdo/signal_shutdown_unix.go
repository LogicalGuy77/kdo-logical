//go:build !windows

package main

import (
	"os"
	"syscall"
)

// getShutdownSignals returns the signals that trigger graceful shutdown on Unix.
// SIGTERM is the standard signal for graceful termination (used by Docker, Kubernetes).
// SIGINT is sent when the user presses Ctrl+C.
func getShutdownSignals() []os.Signal {
	return []os.Signal{syscall.SIGTERM, syscall.SIGINT}
}
