package opencode

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

// Error types for process management.
var (
	ErrProcessFailed = errors.New("process execution failed")
	ErrSignalFailed  = errors.New("signal forwarding failed")
)

// ProcessManager handles OpenCode process lifecycle.
type ProcessManager interface {
	Start(ctx context.Context, opts StartOptions) error
}

// StartOptions configures OpenCode startup.
type StartOptions struct {
	BinaryPath  string            // Path to OpenCode binary
	WorkDir     string            // Working directory
	ConfigDir   string            // Config directory (OPENCODE_CONFIG_DIR)
	Environment map[string]string // Additional environment variables
	Args        []string          // Additional command line arguments
}

// processManager implements ProcessManager.
type processManager struct{}

// NewProcessManager creates a new ProcessManager.
func NewProcessManager() ProcessManager {
	return &processManager{}
}

// Start launches OpenCode as an interactive TUI subprocess.
// Blocks until OpenCode exits.
func (p *processManager) Start(ctx context.Context, opts StartOptions) error {
	if err := validateStartOptions(opts); err != nil {
		return err
	}

	cmd := p.buildCommand(ctx, opts)
	return p.runWithSignalForwarding(cmd)
}

// validateStartOptions validates the start options.
// Verifies binary path is provided and the binary exists and is executable.
func validateStartOptions(opts StartOptions) error {
	if opts.BinaryPath == "" {
		return fmt.Errorf("%w: binary path is required", ErrProcessFailed)
	}

	if !IsBinaryInstalled(opts.BinaryPath) {
		return fmt.Errorf("%w: %s", ErrBinaryNotInstalled, opts.BinaryPath)
	}

	return nil
}

// buildCommand creates the exec.Cmd for OpenCode.
func (p *processManager) buildCommand(ctx context.Context, opts StartOptions) *exec.Cmd {
	cmd := exec.CommandContext(ctx, opts.BinaryPath, opts.Args...)

	cmd.Dir = p.resolveWorkDir(opts.WorkDir)
	cmd.Env = p.buildEnvironment(opts)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd
}

// resolveWorkDir returns the working directory to use.
func (p *processManager) resolveWorkDir(workDir string) string {
	if workDir != "" {
		return workDir
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return cwd
}

// buildEnvironment builds the environment for the subprocess.
func (p *processManager) buildEnvironment(opts StartOptions) []string {
	env := os.Environ()

	// Add config paths (OPENCODE_CONFIG for config file, OPENCODE_CONFIG_DIR for discovery)
	if opts.ConfigDir != "" {
		configFile := opts.ConfigDir + "/opencode.json"
		env = append(env,
			fmt.Sprintf("OPENCODE_CONFIG=%s", configFile),
			fmt.Sprintf("OPENCODE_CONFIG_DIR=%s", opts.ConfigDir),
		)
	}

	// Add additional environment variables
	for k, v := range opts.Environment {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	return env
}

// runWithSignalForwarding runs the command and forwards signals.
func (p *processManager) runWithSignalForwarding(cmd *exec.Cmd) error {
	// Set up signal forwarding channel before starting
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Channel to safely pass process to signal forwarder after start succeeds
	processChan := make(chan *os.Process, 1)

	// Start signal forwarding goroutine (waits for process via channel)
	go p.forwardSignals(processChan, sigChan)

	// Start the process
	if err := cmd.Start(); err != nil {
		signal.Stop(sigChan)
		close(sigChan)
		close(processChan)
		return fmt.Errorf("%w: %v", ErrProcessFailed, err)
	}

	// Send process to forwarder now that start succeeded
	processChan <- cmd.Process
	close(processChan)

	// Wait for the process to complete
	err := cmd.Wait()

	// Stop signal forwarding
	signal.Stop(sigChan)
	close(sigChan)

	return p.handleExitError(err)
}

// forwardSignals forwards signals to the subprocess.
// Receives the process via channel to avoid race condition with cmd.Start().
func (p *processManager) forwardSignals(processChan <-chan *os.Process, sigChan <-chan os.Signal) {
	// Wait for process to be sent (or channel closed on start failure)
	process := <-processChan

	for sig := range sigChan {
		if process != nil {
			_ = process.Signal(sig)
		}
	}
}

// handleExitError converts exit errors to appropriate return values.
func (p *processManager) handleExitError(err error) error {
	if err == nil {
		return nil
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		// Return the exit code as an error
		return &ExitCodeError{Code: exitErr.ExitCode()}
	}

	return fmt.Errorf("%w: %v", ErrProcessFailed, err)
}

// ExitCodeError represents a process exit with a specific code.
type ExitCodeError struct {
	Code int
}

// Error implements the error interface.
func (e *ExitCodeError) Error() string {
	return fmt.Sprintf("process exited with code %d", e.Code)
}

// ExitCode returns the exit code.
func (e *ExitCodeError) ExitCode() int {
	return e.Code
}

// GetExitCode extracts the exit code from an error.
// Returns 0 if the error is nil, or 1 if the error is not an ExitCodeError.
func GetExitCode(err error) int {
	if err == nil {
		return 0
	}

	var exitErr *ExitCodeError
	if errors.As(err, &exitErr) {
		return exitErr.Code
	}

	return 1
}
