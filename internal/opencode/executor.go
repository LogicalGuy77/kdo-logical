package opencode

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// sessionIDPatterns defines regex patterns to extract session IDs from OpenCode output.
var sessionIDPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)session(?:\s+id)?:\s*([a-zA-Z0-9-]{8,36})`),
	regexp.MustCompile(`(?i)session_id[=:]\s*([a-zA-Z0-9-]{8,36})`),
	regexp.MustCompile(`(?i)(?:resuming|continuing)\s+session\s+([a-zA-Z0-9-]{8,36})`),
	regexp.MustCompile(`(?i)(?:started|new)\s+session\s+([a-zA-Z0-9-]{8,36})`),
}

// capturingWriter wraps an io.Writer to capture output while streaming it.
type capturingWriter struct {
	writer io.Writer
	buffer *bytes.Buffer
}

// newCapturingWriter creates a new capturing writer.
func newCapturingWriter(w io.Writer) *capturingWriter {
	return &capturingWriter{
		writer: w,
		buffer: &bytes.Buffer{},
	}
}

// Write implements io.Writer.
func (c *capturingWriter) Write(p []byte) (n int, err error) {
	c.buffer.Write(p)
	return c.writer.Write(p)
}

// String returns the captured output as a string.
func (c *capturingWriter) String() string {
	return c.buffer.String()
}

// parseSessionID extracts a session ID from the captured output.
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
	EnvVars    map[string]string // Environment variables to pass
}

// Executor handles OpenCode command execution.
type Executor interface {
	Execute(ctx context.Context, opts ExecuteOptions) error
	GetSessionID() string
}

// executor implements the Executor interface.
type executor struct {
	binaryPath  string
	output      io.Writer
	errOutput   io.Writer
	lastSession string
}

// NewExecutor creates a new command executor.
func NewExecutor(binaryPath string, output io.Writer) Executor {
	return &executor{
		binaryPath: binaryPath,
		output:     output,
		errOutput:  os.Stderr,
	}
}

// Execute runs an OpenCode slash command.
func (e *executor) Execute(ctx context.Context, opts ExecuteOptions) error {
	if err := e.validateOptions(opts); err != nil {
		return fmt.Errorf("validating options: %w", err)
	}

	return e.executeCommand(ctx, opts)
}

// GetSessionID returns the session ID from the last execution.
func (e *executor) GetSessionID() string {
	return e.lastSession
}

// executeCommand runs the OpenCode command as a subprocess.
func (e *executor) executeCommand(ctx context.Context, opts ExecuteOptions) error {
	args := e.buildOpenCodeCommand(opts)
	cmd := exec.CommandContext(ctx, e.binaryPath, args...)

	cmd.Dir = opts.WorkDir
	if cmd.Dir == "" {
		cmd.Dir, _ = os.Getwd()
	}

	cmd.Env = e.buildEnvironment(opts.EnvVars)

	capturer := newCapturingWriter(e.output)
	cmd.Stdout = capturer
	cmd.Stderr = e.errOutput

	err := cmd.Run()

	if sessionID := parseSessionID(capturer.String()); sessionID != "" {
		e.lastSession = sessionID
	}

	return err
}

// validateOptions validates the execution options.
func (e *executor) validateOptions(opts ExecuteOptions) error {
	if opts.Command == "" {
		return fmt.Errorf("command is required")
	}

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
	cmd := []string{"run", "--command", opts.Command}
	cmd = append(cmd, opts.Args...)

	if opts.Continue {
		cmd = append(cmd, "--continue")
	}

	if opts.SessionID != "" {
		cmd = append(cmd, "--session", opts.SessionID)
	}

	return cmd
}

// buildEnvironment builds the environment for the subprocess.
func (e *executor) buildEnvironment(envVars map[string]string) []string {
	env := os.Environ()

	for key, value := range envVars {
		env = append(env, fmt.Sprintf("%s=%s", key, value))
	}

	return env
}
