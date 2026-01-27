package opencode

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	"github.com/actualyze-ai/kdo/internal/ui"
)

// DefaultContainerImage is the default KDO container image.
const DefaultContainerImage = "ghcr.io/actualyze-ai/kdo:latest"

// sessionIDPatterns defines regex patterns to extract session IDs from OpenCode output.
// OpenCode may output session information in various formats.
var sessionIDPatterns = []*regexp.Regexp{
	// Pattern: "Session: abc123" or "Session ID: abc123"
	regexp.MustCompile(`(?i)session(?:\s+id)?:\s*([a-zA-Z0-9-]{8,36})`),
	// Pattern: "session_id: abc123" or "session_id=abc123"
	regexp.MustCompile(`(?i)session_id[=:]\s*([a-zA-Z0-9-]{8,36})`),
	// Pattern: "Resuming session abc123" or "Continuing session abc123"
	regexp.MustCompile(`(?i)(?:resuming|continuing)\s+session\s+([a-zA-Z0-9-]{8,36})`),
	// Pattern: "Started session abc123" or "New session abc123"
	regexp.MustCompile(`(?i)(?:started|new)\s+session\s+([a-zA-Z0-9-]{8,36})`),
}

// capturingWriter wraps an io.Writer to capture output while streaming it.
// This allows parsing the session ID from the output without buffering everything.
type capturingWriter struct {
	writer io.Writer
	buffer *bytes.Buffer
}

// newCapturingWriter creates a new capturing writer that writes to the given writer
// while also capturing the output in a buffer.
func newCapturingWriter(w io.Writer) *capturingWriter {
	return &capturingWriter{
		writer: w,
		buffer: &bytes.Buffer{},
	}
}

// Write implements io.Writer, writing to both the underlying writer and the buffer.
func (c *capturingWriter) Write(p []byte) (n int, err error) {
	// Write to the buffer for later parsing
	c.buffer.Write(p)

	// Write to the underlying writer for streaming output
	return c.writer.Write(p)
}

// String returns the captured output as a string.
func (c *capturingWriter) String() string {
	return c.buffer.String()
}

// parseSessionID extracts a session ID from the captured output.
// It tries multiple patterns and returns the first match found.
func parseSessionID(output string) string {
	for _, pattern := range sessionIDPatterns {
		matches := pattern.FindStringSubmatch(output)
		if len(matches) >= 2 {
			return matches[1]
		}
	}
	return ""
}

// ExecuteOptions configures command execution behavior.
type ExecuteOptions struct {
	Command    string            // Slash command (e.g., "/sdlc/prfaq")
	Args       []string          // Command arguments
	WorkDir    string            // Workspace directory
	OutputFile string            // Optional file to write output
	Format     string            // Output format: "default" or "json"
	Quiet      bool              // Suppress progress messages
	Continue   bool              // Continue last session
	SessionID  string            // Specific session to continue
	NoStop     bool              // Leave container running after execution
	Container  string            // Specific container name to use
	Image      string            // Container image to use (defaults to DefaultContainerImage)
	EnvVars    map[string]string // Environment variables to pass to container
}

// Executor handles OpenCode command execution.
type Executor interface {
	// Execute runs an OpenCode slash command and returns the result.
	Execute(ctx context.Context, opts ExecuteOptions) error

	// GetSessionID returns the session ID from the last execution.
	GetSessionID() string
}

// executor implements the Executor interface.
type executor struct {
	dockerClient *dockeradapter.Client
	output       io.Writer
	errOutput    io.Writer
	lastSession  string
}

// NewExecutor creates a new command executor.
func NewExecutor(dockerClient *dockeradapter.Client, output io.Writer) Executor {
	return &executor{
		dockerClient: dockerClient,
		output:       output,
		errOutput:    os.Stderr,
	}
}

// Execute runs an OpenCode slash command and returns the result.
func (e *executor) Execute(ctx context.Context, opts ExecuteOptions) error {
	if err := e.validateOptions(opts); err != nil {
		return fmt.Errorf("validating options: %w", err)
	}

	// If no Docker client is provided, we can't execute commands
	// This allows validation-only testing with nil client
	if e.dockerClient == nil {
		return fmt.Errorf("docker client is required for command execution")
	}

	// Get or start container
	containerID, isNew, err := e.ensureContainer(ctx, opts)
	if err != nil {
		return fmt.Errorf("ensuring container: %w", err)
	}

	// Display container status message (unless in quiet mode)
	e.displayContainerStatus(isNew, opts.Quiet)

	// Track whether we need to stop the container after execution
	// One-shot mode: stop if newly started AND NoStop is false
	shouldStop := isNew && !opts.NoStop

	// Execute the command
	execErr := e.executeCommand(ctx, containerID, opts)

	// Handle one-shot mode cleanup
	if shouldStop {
		if stopErr := e.stopContainer(ctx, containerID); stopErr != nil {
			// If we also had an execution error, wrap both
			if execErr != nil {
				return fmt.Errorf("command failed: %w (also failed to stop container: %v)", execErr, stopErr)
			}
			return fmt.Errorf("stopping container: %w", stopErr)
		}
	}

	return execErr
}

// GetSessionID returns the session ID from the last execution.
func (e *executor) GetSessionID() string {
	return e.lastSession
}

// ensureContainer gets an existing container or starts a new one.
// Returns the container ID, whether it was newly started, and any error.
func (e *executor) ensureContainer(ctx context.Context, opts ExecuteOptions) (containerID string, isNew bool, err error) {
	// If a specific container is requested, use it
	if opts.Container != "" {
		return e.useSpecificContainer(ctx, opts.Container)
	}

	// Build container configuration
	cfg := e.buildContainerConfig(opts)

	// Use EnsureContainer to get or start a container
	containerID, isNew, err = e.dockerClient.EnsureContainer(ctx, cfg)
	if err != nil {
		return "", false, err
	}

	return containerID, isNew, nil
}

// useSpecificContainer validates and returns the specified container.
func (e *executor) useSpecificContainer(ctx context.Context, containerName string) (containerID string, isNew bool, err error) {
	// Get the running KDO container
	existing, err := e.dockerClient.GetRunningKDOContainer(ctx)
	if err != nil {
		return "", false, fmt.Errorf("checking for container: %w", err)
	}

	// Check if the specified container matches
	if existing == nil {
		return "", false, fmt.Errorf("container %q not found or not running", containerName)
	}

	// Match by name or ID
	if existing.Name != containerName && existing.ID != containerName && !strings.HasPrefix(existing.ID, containerName) {
		return "", false, fmt.Errorf("container %q not found, running container is %q", containerName, existing.Name)
	}

	// Using existing container, not newly started
	return existing.ID, false, nil
}

// buildContainerConfig creates a ContainerConfig from ExecuteOptions.
func (e *executor) buildContainerConfig(opts ExecuteOptions) dockeradapter.ContainerConfig {
	image := opts.Image
	if image == "" {
		image = DefaultContainerImage
	}

	workDir := opts.WorkDir
	if workDir == "" {
		// Default to current working directory
		if cwd, err := os.Getwd(); err == nil {
			workDir = cwd
		}
	}

	cfg := dockeradapter.ContainerConfig{
		Image:       image,
		Interactive: false, // Non-interactive for command execution
		EnvVars:     opts.EnvVars,
	}

	// Add workspace mount if workDir is specified
	if workDir != "" {
		cfg.Mounts = []dockeradapter.MountConfig{
			{
				Source: workDir,
				Target: "/workspace",
			},
		}
	}

	return cfg
}

// executeCommand runs the OpenCode command in the container.
func (e *executor) executeCommand(ctx context.Context, containerID string, opts ExecuteOptions) error {
	cmd := e.buildOpenCodeCommand(opts)

	// Create a capturing writer to capture output for session ID parsing
	capturer := newCapturingWriter(e.output)

	runOpts := dockeradapter.RunOptions{
		TTY:     false,
		WorkDir: "/workspace",
		Stdout:  capturer,
		Stderr:  e.errOutput,
	}

	err := e.dockerClient.RunCommand(ctx, containerID, cmd, runOpts)

	// Parse and store the session ID from the captured output
	if sessionID := parseSessionID(capturer.String()); sessionID != "" {
		e.SetSessionID(sessionID)
	}

	return err
}

// stopContainer stops the container with a default timeout.
func (e *executor) stopContainer(ctx context.Context, containerID string) error {
	const stopTimeout = 10 // seconds
	return e.dockerClient.StopContainer(ctx, containerID, stopTimeout)
}

// validateOptions validates the execution options.
func (e *executor) validateOptions(opts ExecuteOptions) error {
	if opts.Command == "" {
		return fmt.Errorf("command is required")
	}

	// Command format: "group/name" (e.g., "sdlc/concept")
	// Leading slash is not required for OpenCode's run --command flag
	if !strings.Contains(opts.Command, "/") {
		return fmt.Errorf("command must be in format 'group/name' (e.g., 'sdlc/concept')")
	}

	if opts.Format != "" && opts.Format != "default" && opts.Format != "json" {
		return fmt.Errorf("format must be 'default' or 'json'")
	}

	return nil
}

// buildOpenCodeCommand constructs the OpenCode run command arguments.
func (e *executor) buildOpenCodeCommand(opts ExecuteOptions) []string {
	cmd := []string{"opencode", "run", "--command", opts.Command}

	// Add command arguments
	cmd = append(cmd, opts.Args...)

	// Add session flags
	if opts.Continue {
		cmd = append(cmd, "--continue")
	}

	if opts.SessionID != "" {
		cmd = append(cmd, "--session", opts.SessionID)
	}

	return cmd
}

// SetSessionID stores the session ID from execution output.
// This is called internally when parsing OpenCode output.
func (e *executor) SetSessionID(sessionID string) {
	e.lastSession = sessionID
}

// displayContainerStatus displays a message indicating whether using
// an existing container or starting a new one.
func (e *executor) displayContainerStatus(isNew, quiet bool) {
	// Skip status message in quiet mode
	if quiet {
		return
	}

	var message string
	if isNew {
		message = ui.StyleInfo.Render(ui.IconInfo + " Starting new container...")
	} else {
		message = ui.StyleInfo.Render(ui.IconInfo + " Using existing container...")
	}

	_, _ = fmt.Fprintln(e.output, message)
}
