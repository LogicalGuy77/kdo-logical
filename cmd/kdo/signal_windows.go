//go:build windows

package main

import (
	"os"
)

// setupResizeSignal is a no-op on Windows since SIGWINCH is not available.
// Windows terminals handle resize differently through the console API.
func setupResizeSignal(sigChan chan os.Signal) {
	// SIGWINCH is not available on Windows.
	// Terminal resize events are handled differently on Windows through
	// the Windows Console API, but Docker Desktop for Windows typically
	// handles this automatically.
}
