package main

import (
	"context"
	"io"
	"os"
	"os/signal"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"golang.org/x/term"
)

// streamWithResize streams I/O and handles terminal resizing for a container.
// This is the preferred method for interactive TUI applications.
func streamWithResize(ctx context.Context, containerID string, resp types.HijackedResponse, tty bool) error {
	defer resp.Close()

	if !tty || !term.IsTerminal(int(os.Stdin.Fd())) {
		return streamWithoutResize(resp, tty)
	}

	// Set terminal to raw mode
	state, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}
	defer func() {
		_ = term.Restore(int(os.Stdin.Fd()), state)
	}()

	// Create Docker client for resize operations
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return streamOutput(resp, tty)
	}
	defer func() { _ = cli.Close() }()

	// Set initial terminal size
	resizeContainer(ctx, cli, containerID)

	// Handle window resize signals (Unix only, no-op on Windows)
	sigChan := make(chan os.Signal, 1)
	setupResizeSignal(sigChan)
	defer signal.Stop(sigChan)

	go func() {
		for range sigChan {
			resizeContainer(ctx, cli, containerID)
		}
	}()

	return streamOutput(resp, tty)
}

// streamWithoutResize handles streaming without resize support.
func streamWithoutResize(resp types.HijackedResponse, tty bool) error {
	go func() {
		_, _ = io.Copy(resp.Conn, os.Stdin)
	}()

	if tty {
		_, err := io.Copy(os.Stdout, resp.Reader)
		return err
	}
	_, err := stdcopy.StdCopy(os.Stdout, os.Stderr, resp.Reader)
	return err
}

// streamOutput handles the output streaming with stdin copy.
func streamOutput(resp types.HijackedResponse, tty bool) error {
	go func() {
		_, _ = io.Copy(resp.Conn, os.Stdin)
	}()

	if tty {
		_, err := io.Copy(os.Stdout, resp.Reader)
		return err
	}
	_, err := stdcopy.StdCopy(os.Stdout, os.Stderr, resp.Reader)
	return err
}

// resizeContainer resizes the container's TTY to match the current terminal size.
func resizeContainer(ctx context.Context, cli *client.Client, containerID string) {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return
	}

	_ = cli.ContainerResize(ctx, containerID, container.ResizeOptions{
		Height: uint(height),
		Width:  uint(width),
	})
}
