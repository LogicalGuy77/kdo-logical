//go:build !windows

package main

import (
	"os"
	"os/signal"
	"syscall"
)

// setupResizeSignal registers the SIGWINCH signal handler for terminal resize events.
// This is only available on Unix-like systems (Linux, macOS, BSD).
func setupResizeSignal(sigChan chan os.Signal) {
	signal.Notify(sigChan, syscall.SIGWINCH)
}
