package opencode

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestNewExecutor(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	exec := NewExecutor(nil, &buf)

	if exec == nil {
		t.Fatal("NewExecutor returned nil")
	}
}

func TestExecutor_GetSessionID_Empty(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	exec := NewExecutor(nil, &buf)

	sessionID := exec.GetSessionID()
	if sessionID != "" {
		t.Errorf("expected empty session ID, got %q", sessionID)
	}
}

func TestExecutor_Execute_EmptyCommand(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	exec := NewExecutor(nil, &buf)

	err := exec.Execute(context.Background(), ExecuteOptions{})
	if err == nil {
		t.Error("expected error for empty command")
	}
	if !strings.Contains(err.Error(), "command is required") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExecutor_Execute_CommandWithoutSlash(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	exec := NewExecutor(nil, &buf)

	opts := ExecuteOptions{Command: "sdlc:prfaq"}
	err := exec.Execute(context.Background(), opts)

	if err == nil {
		t.Error("expected error for command without slash")
	}
	if !strings.Contains(err.Error(), "command must be in format 'group/name'") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExecutor_Execute_InvalidFormat(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	exec := NewExecutor(nil, &buf)

	opts := ExecuteOptions{Command: "sdlc/prfaq", Format: "xml"}
	err := exec.Execute(context.Background(), opts)

	if err == nil {
		t.Error("expected error for invalid format")
	}
	if !strings.Contains(err.Error(), "format must be 'default' or 'json'") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExecutor_Execute_NilDockerClient(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	exec := NewExecutor(nil, &buf)

	opts := ExecuteOptions{Command: "sdlc/prfaq"}
	err := exec.Execute(context.Background(), opts)

	if err == nil {
		t.Error("expected error for nil docker client")
	}
	if !strings.Contains(err.Error(), "docker client is required") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestExecuteOptions_Defaults(t *testing.T) {
	t.Parallel()

	opts := ExecuteOptions{}

	if opts.Command != "" {
		t.Errorf("expected empty Command, got %q", opts.Command)
	}
	if opts.Format != "" {
		t.Errorf("expected empty Format, got %q", opts.Format)
	}
	if opts.Quiet {
		t.Error("expected Quiet to be false")
	}
	if opts.Continue {
		t.Error("expected Continue to be false")
	}
	if opts.NoStop {
		t.Error("expected NoStop to be false")
	}
}

func TestExecuteOptions_NewFields(t *testing.T) {
	t.Parallel()

	opts := ExecuteOptions{
		Image:   "custom-image:latest",
		EnvVars: map[string]string{"KEY": "value"},
	}

	if opts.Image != "custom-image:latest" {
		t.Errorf("expected Image to be 'custom-image:latest', got %q", opts.Image)
	}
	if opts.EnvVars["KEY"] != "value" {
		t.Errorf("expected EnvVars[KEY] to be 'value', got %q", opts.EnvVars["KEY"])
	}
}

func TestBuildOpenCodeCommand_Basic(t *testing.T) {
	t.Parallel()

	exec := createTestExecutor()
	cmd := exec.buildOpenCodeCommand(ExecuteOptions{Command: "sdlc/prfaq"})
	expected := []string{"opencode", "run", "--command", "sdlc/prfaq"}
	assertCommandEquals(t, cmd, expected)
}

func TestBuildOpenCodeCommand_WithArgs(t *testing.T) {
	t.Parallel()

	exec := createTestExecutor()
	opts := ExecuteOptions{Command: "sdlc/prfaq", Args: []string{"my idea"}}
	cmd := exec.buildOpenCodeCommand(opts)
	expected := []string{"opencode", "run", "--command", "sdlc/prfaq", "my idea"}
	assertCommandEquals(t, cmd, expected)
}

func TestBuildOpenCodeCommand_WithContinue(t *testing.T) {
	t.Parallel()

	exec := createTestExecutor()
	opts := ExecuteOptions{Command: "dev/tasks", Continue: true}
	cmd := exec.buildOpenCodeCommand(opts)
	expected := []string{"opencode", "run", "--command", "dev/tasks", "--continue"}
	assertCommandEquals(t, cmd, expected)
}

func TestBuildOpenCodeCommand_WithSessionID(t *testing.T) {
	t.Parallel()

	exec := createTestExecutor()
	opts := ExecuteOptions{Command: "dev/tasks", SessionID: "abc123"}
	cmd := exec.buildOpenCodeCommand(opts)
	expected := []string{"opencode", "run", "--command", "dev/tasks", "--session", "abc123"}
	assertCommandEquals(t, cmd, expected)
}

func TestBuildContainerConfig_DefaultImage(t *testing.T) {
	t.Parallel()

	exec := createTestExecutor()
	cfg := exec.buildContainerConfig(ExecuteOptions{Command: "sdlc/prfaq"})

	if cfg.Image != DefaultContainerImage {
		t.Errorf("expected image %q, got %q", DefaultContainerImage, cfg.Image)
	}
	if cfg.Interactive {
		t.Error("expected Interactive to be false")
	}
}

func TestBuildContainerConfig_CustomImage(t *testing.T) {
	t.Parallel()

	exec := createTestExecutor()
	opts := ExecuteOptions{Command: "sdlc/prfaq", Image: "custom:v1"}
	cfg := exec.buildContainerConfig(opts)

	if cfg.Image != "custom:v1" {
		t.Errorf("expected image 'custom:v1', got %q", cfg.Image)
	}
}

func TestBuildContainerConfig_WithWorkDir(t *testing.T) {
	t.Parallel()

	exec := createTestExecutor()
	opts := ExecuteOptions{Command: "sdlc/prfaq", WorkDir: "/tmp/test"}
	cfg := exec.buildContainerConfig(opts)

	if len(cfg.Mounts) == 0 {
		t.Error("expected mounts to be configured")
	}
	if cfg.Mounts[0].Source != "/tmp/test" {
		t.Errorf("expected mount source '/tmp/test', got %q", cfg.Mounts[0].Source)
	}
}

func TestBuildContainerConfig_WithEnvVars(t *testing.T) {
	t.Parallel()

	exec := createTestExecutor()
	opts := ExecuteOptions{
		Command: "sdlc/prfaq",
		EnvVars: map[string]string{"API_KEY": "secret"},
	}
	cfg := exec.buildContainerConfig(opts)

	if cfg.EnvVars == nil {
		t.Error("expected EnvVars to be passed through")
	}
	if cfg.EnvVars["API_KEY"] != "secret" {
		t.Errorf("expected API_KEY='secret', got %q", cfg.EnvVars["API_KEY"])
	}
}

// Helper functions

func createTestExecutor() *executor {
	var buf bytes.Buffer
	return NewExecutor(nil, &buf).(*executor)
}

func createTestExecutorWithBuffer() (*executor, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	return NewExecutor(nil, buf).(*executor), buf
}

func assertCommandEquals(t *testing.T, got, expected []string) {
	t.Helper()

	if len(got) != len(expected) {
		t.Errorf("expected %d args, got %d: %v", len(expected), len(got), got)
		return
	}

	for i, arg := range got {
		if arg != expected[i] {
			t.Errorf("arg %d: expected %q, got %q", i, expected[i], arg)
		}
	}
}

func TestDisplayContainerStatus_NewContainer(t *testing.T) {
	t.Parallel()

	exec, buf := createTestExecutorWithBuffer()
	exec.displayContainerStatus(true, false)

	output := buf.String()
	if !strings.Contains(output, "Starting new container") {
		t.Errorf("expected 'Starting new container' message, got %q", output)
	}
}

func TestDisplayContainerStatus_ExistingContainer(t *testing.T) {
	t.Parallel()

	exec, buf := createTestExecutorWithBuffer()
	exec.displayContainerStatus(false, false)

	output := buf.String()
	if !strings.Contains(output, "Using existing container") {
		t.Errorf("expected 'Using existing container' message, got %q", output)
	}
}

func TestDisplayContainerStatus_QuietMode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		isNew bool
	}{
		{"new container quiet", true},
		{"existing container quiet", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			exec, buf := createTestExecutorWithBuffer()
			exec.displayContainerStatus(tt.isNew, true)

			output := buf.String()
			if output != "" {
				t.Errorf("expected no output in quiet mode, got %q", output)
			}
		})
	}
}

// =============================================================================
// Session ID Parsing Tests
// =============================================================================

func TestParseSessionID_SessionColon(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Session: format", "Session: abc12345", "abc12345"},
		{"Session ID: format", "Session ID: xyz98765432", "xyz98765432"},
		{"case insensitive", "SESSION: ABCD1234", "ABCD1234"},
		{"session id lowercase", "session id: test-session-123", "test-session-123"},
		{"with surrounding text", "Starting...\nSession: my-session-id\nDone.", "my-session-id"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertSessionID(t, tt.input, tt.expected)
		})
	}
}

func TestParseSessionID_SessionIDEquals(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"session_id= format", "session_id=abc12345", "abc12345"},
		{"session_id: format", "session_id: xyz98765", "xyz98765"},
		{"SESSION_ID uppercase", "SESSION_ID=TEST1234", "TEST1234"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertSessionID(t, tt.input, tt.expected)
		})
	}
}

func TestParseSessionID_ResumingContinuing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Resuming session", "Resuming session abc12345", "abc12345"},
		{"Continuing session", "Continuing session xyz98765", "xyz98765"},
		{"resuming lowercase", "resuming session test-id-123", "test-id-123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertSessionID(t, tt.input, tt.expected)
		})
	}
}

func TestParseSessionID_StartedNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Started session", "Started session abc12345", "abc12345"},
		{"New session", "New session xyz98765", "xyz98765"},
		{"new session lowercase", "new session test-id-123", "test-id-123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertSessionID(t, tt.input, tt.expected)
		})
	}
}

func TestParseSessionID_NoMatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{"empty string", ""},
		{"no session info", "Hello, World!"},
		{"session without ID", "Session:"},
		{"too short ID", "Session: abc"},
		{"invalid characters", "Session: abc@123!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertSessionID(t, tt.input, "")
		})
	}
}

func TestParseSessionID_UUIDFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"UUID format", "Session: 550e8400-e29b-41d4-a716-446655440000", "550e8400-e29b-41d4-a716-446655440000"},
		{"short UUID", "Session ID: a1b2c3d4-e5f6-7890", "a1b2c3d4-e5f6-7890"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertSessionID(t, tt.input, tt.expected)
		})
	}
}

// assertSessionID is a helper to verify session ID parsing.
func assertSessionID(t *testing.T, input, expected string) {
	t.Helper()
	result := parseSessionID(input)
	if result != expected {
		t.Errorf("parseSessionID(%q) = %q, want %q", input, result, expected)
	}
}

// =============================================================================
// Capturing Writer Tests
// =============================================================================

func TestCapturingWriter_Write(t *testing.T) {
	t.Parallel()

	var underlying bytes.Buffer
	capturer := newCapturingWriter(&underlying)

	testData := []byte("Hello, World!")
	n, err := capturer.Write(testData)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if n != len(testData) {
		t.Errorf("expected %d bytes written, got %d", len(testData), n)
	}

	// Check underlying writer received the data
	if underlying.String() != "Hello, World!" {
		t.Errorf("underlying writer got %q, want %q", underlying.String(), "Hello, World!")
	}

	// Check capturer captured the data
	if capturer.String() != "Hello, World!" {
		t.Errorf("capturer got %q, want %q", capturer.String(), "Hello, World!")
	}
}

func TestCapturingWriter_MultipleWrites(t *testing.T) {
	t.Parallel()

	var underlying bytes.Buffer
	capturer := newCapturingWriter(&underlying)

	_, _ = capturer.Write([]byte("Hello, "))
	_, _ = capturer.Write([]byte("World!"))

	expected := "Hello, World!"
	if underlying.String() != expected {
		t.Errorf("underlying writer got %q, want %q", underlying.String(), expected)
	}
	if capturer.String() != expected {
		t.Errorf("capturer got %q, want %q", capturer.String(), expected)
	}
}

func TestCapturingWriter_EmptyWrite(t *testing.T) {
	t.Parallel()

	var underlying bytes.Buffer
	capturer := newCapturingWriter(&underlying)

	n, err := capturer.Write([]byte{})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if n != 0 {
		t.Errorf("expected 0 bytes written, got %d", n)
	}
	if capturer.String() != "" {
		t.Errorf("expected empty string, got %q", capturer.String())
	}
}

func TestCapturingWriter_WithSessionID(t *testing.T) {
	t.Parallel()

	var underlying bytes.Buffer
	capturer := newCapturingWriter(&underlying)

	// Simulate OpenCode output with session ID
	output := "Starting execution...\nSession: test-session-12345\nCommand completed."
	_, _ = capturer.Write([]byte(output))

	// Verify the session ID can be parsed from captured output
	sessionID := parseSessionID(capturer.String())
	if sessionID != "test-session-12345" {
		t.Errorf("expected session ID 'test-session-12345', got %q", sessionID)
	}
}

// =============================================================================
// SetSessionID Tests
// =============================================================================

func TestExecutor_SetSessionID(t *testing.T) {
	t.Parallel()

	exec := createTestExecutor()

	// Initially empty
	if exec.GetSessionID() != "" {
		t.Errorf("expected empty session ID initially, got %q", exec.GetSessionID())
	}

	// Set session ID
	exec.SetSessionID("test-session-123")
	if exec.GetSessionID() != "test-session-123" {
		t.Errorf("expected 'test-session-123', got %q", exec.GetSessionID())
	}

	// Update session ID
	exec.SetSessionID("new-session-456")
	if exec.GetSessionID() != "new-session-456" {
		t.Errorf("expected 'new-session-456', got %q", exec.GetSessionID())
	}
}

func TestExecutor_SetSessionID_Empty(t *testing.T) {
	t.Parallel()

	exec := createTestExecutor()

	// Set a session ID
	exec.SetSessionID("test-session")

	// Clear it with empty string
	exec.SetSessionID("")
	if exec.GetSessionID() != "" {
		t.Errorf("expected empty session ID after clearing, got %q", exec.GetSessionID())
	}
}
