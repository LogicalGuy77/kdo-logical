// Package mcp provides the Model Context Protocol server implementation.
package mcp

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// DefaultTimeout is the default execution timeout for Mage targets.
const DefaultTimeout = 30 * time.Minute

// ExecutorConfig holds configuration for the Mage executor.
type ExecutorConfig struct {
	// WorkDir is the working directory for Mage execution.
	WorkDir string

	// Timeout is the maximum duration for Mage execution.
	Timeout time.Duration

	// Verbose enables verbose logging.
	Verbose bool
}

// Executor runs Mage targets and captures output.
type Executor struct {
	config ExecutorConfig
}

// NewExecutor creates a new Mage executor with the given configuration.
func NewExecutor(cfg ExecutorConfig) *Executor {
	if cfg.Timeout == 0 {
		cfg.Timeout = DefaultTimeout
	}

	return &Executor{config: cfg}
}

// ExecuteResult holds the result of a Mage target execution.
type ExecuteResult struct {
	// Output contains combined stdout and stderr.
	Output string

	// ExitCode is the process exit code.
	ExitCode int

	// Duration is how long the execution took.
	Duration time.Duration

	// Error contains any execution error.
	Error error
}

// Execute runs a Mage target with optional arguments.
func (e *Executor) Execute(ctx context.Context, target string, args ...string) ExecuteResult {
	start := time.Now()

	execCtx, cancel := context.WithTimeout(ctx, e.config.Timeout)
	defer cancel()

	cmd := e.buildCommand(execCtx, target, args)
	output, err := e.runCommand(cmd)

	return e.buildResult(execCtx, target, output, err, time.Since(start))
}

func (e *Executor) buildCommand(ctx context.Context, target string, args []string) *exec.Cmd {
	cmdArgs := append([]string{target}, args...)
	cmd := exec.CommandContext(ctx, "mage", cmdArgs...)

	if e.config.WorkDir != "" {
		cmd.Dir = e.config.WorkDir
	}

	cmd.Env = os.Environ()

	return cmd
}

func (e *Executor) runCommand(cmd *exec.Cmd) (string, error) {
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	err := cmd.Run()

	return output.String(), err
}

func (e *Executor) buildResult(
	ctx context.Context,
	target, output string,
	err error,
	duration time.Duration,
) ExecuteResult {
	result := ExecuteResult{
		Output:   output,
		Duration: duration,
	}

	if err == nil {
		return result
	}

	return e.handleError(ctx, target, result, err)
}

func (e *Executor) handleError(
	ctx context.Context,
	target string,
	result ExecuteResult,
	err error,
) ExecuteResult {
	if ctx.Err() == context.DeadlineExceeded {
		result.Error = fmt.Errorf("execution timeout after %v", e.config.Timeout)
		result.ExitCode = -1

		return result
	}

	if ctx.Err() == context.Canceled {
		result.Error = fmt.Errorf("execution canceled")
		result.ExitCode = -1

		return result
	}

	if exitErr, ok := err.(*exec.ExitError); ok {
		result.ExitCode = exitErr.ExitCode()
		result.Error = fmt.Errorf("mage target %q failed with exit code %d", target, result.ExitCode)

		return result
	}

	result.Error = fmt.Errorf("failed to execute mage: %w", err)
	result.ExitCode = -1

	return result
}
