//go:build windows

package main

import (
	"os"
)

// getShutdownSignals returns the signals that trigger graceful shutdown on Windows.
// Windows does not support SIGTERM, so we only handle os.Interrupt (Ctrl+C).
func getShutdownSignals() []os.Signal {
	return []os.Signal{os.Interrupt}
}
