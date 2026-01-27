// Package docker provides Docker adapter implementations for the container repository port.
package docker

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

// ExecAdapter provides command execution operations in containers.
type ExecAdapter struct {
	client *client.Client
}

// NewExecAdapter creates a new ExecAdapter.
func NewExecAdapter(cli *client.Client) *ExecAdapter {
	return &ExecAdapter{client: cli}
}

// Exec executes a command in a running container with interactive I/O.
func (a *ExecAdapter) Exec(ctx context.Context, containerID string, cmd []string, opts ExecOptions) error {
	execID, err := a.createExec(ctx, containerID, cmd, opts)
	if err != nil {
		return err
	}

	resp, err := a.attachExec(ctx, execID, opts.TTY)
	if err != nil {
		return err
	}
	defer resp.Close()

	if opts.Interactive {
		go func() { _, _ = io.Copy(resp.Conn, os.Stdin) }()
	}

	return a.streamExecOutput(resp, opts.TTY)
}

// createExec creates an exec instance.
func (a *ExecAdapter) createExec(ctx context.Context, containerID string, cmd []string, opts ExecOptions) (string, error) {
	execCfg := container.ExecOptions{
		Cmd:          cmd,
		AttachStdin:  opts.Interactive,
		AttachStdout: true,
		AttachStderr: true,
		Tty:          opts.TTY,
		WorkingDir:   opts.WorkDir,
		User:         opts.User,
	}

	execID, err := a.client.ContainerExecCreate(ctx, containerID, execCfg)
	if err != nil {
		return "", fmt.Errorf("creating exec: %w", err)
	}
	return execID.ID, nil
}

// attachExec attaches to an exec instance.
func (a *ExecAdapter) attachExec(ctx context.Context, execID string, tty bool) (types.HijackedResponse, error) {
	resp, err := a.client.ContainerExecAttach(ctx, execID, container.ExecAttachOptions{Tty: tty})
	if err != nil {
		return types.HijackedResponse{}, fmt.Errorf("attaching to exec: %w", err)
	}
	return resp, nil
}

// streamExecOutput streams exec output to stdout/stderr.
func (a *ExecAdapter) streamExecOutput(resp types.HijackedResponse, tty bool) error {
	if tty {
		_, err := io.Copy(os.Stdout, resp.Reader)
		return err
	}
	_, err := stdcopy.StdCopy(os.Stdout, os.Stderr, resp.Reader)
	return err
}

// Run executes a command with configurable I/O streams.
func (a *ExecAdapter) Run(ctx context.Context, containerID string, cmd []string, opts RunOptions) error {
	execID, err := a.createRunExec(ctx, containerID, cmd, opts)
	if err != nil {
		return err
	}

	resp, err := a.attachExec(ctx, execID, opts.TTY)
	if err != nil {
		return err
	}
	defer resp.Close()

	a.handleStdin(resp, opts.Stdin)

	if err := a.streamRunOutput(resp, opts); err != nil {
		return err
	}

	return a.checkExitCode(ctx, execID)
}

// createRunExec creates an exec instance for Run.
func (a *ExecAdapter) createRunExec(ctx context.Context, containerID string, cmd []string, opts RunOptions) (string, error) {
	execCfg := container.ExecOptions{
		Cmd:          cmd,
		AttachStdin:  opts.Stdin != nil,
		AttachStdout: true,
		AttachStderr: true,
		Tty:          opts.TTY,
		WorkingDir:   opts.WorkDir,
		User:         opts.User,
		Env:          opts.Env,
	}

	execID, err := a.client.ContainerExecCreate(ctx, containerID, execCfg)
	if err != nil {
		return "", fmt.Errorf("creating exec: %w", err)
	}
	return execID.ID, nil
}

// handleStdin handles stdin in a goroutine.
func (a *ExecAdapter) handleStdin(resp types.HijackedResponse, stdin io.Reader) {
	if stdin == nil {
		return
	}
	go func() {
		_, _ = io.Copy(resp.Conn, stdin)
		if closer, ok := resp.Conn.(interface{ CloseWrite() error }); ok {
			_ = closer.CloseWrite()
		}
	}()
}

// streamRunOutput streams output to provided writers.
func (a *ExecAdapter) streamRunOutput(resp types.HijackedResponse, opts RunOptions) error {
	stdout := opts.Stdout
	stderr := opts.Stderr
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}

	var err error
	if opts.TTY {
		_, err = io.Copy(stdout, resp.Reader)
	} else {
		_, err = stdcopy.StdCopy(stdout, stderr, resp.Reader)
	}
	if err != nil {
		return fmt.Errorf("streaming output: %w", err)
	}
	return nil
}

// checkExitCode checks the exit code of an exec instance.
func (a *ExecAdapter) checkExitCode(ctx context.Context, execID string) error {
	inspectResp, err := a.client.ContainerExecInspect(ctx, execID)
	if err != nil {
		return fmt.Errorf("inspecting exec result: %w", err)
	}
	if inspectResp.ExitCode != 0 {
		return &ExecError{ExitCode: inspectResp.ExitCode}
	}
	return nil
}
