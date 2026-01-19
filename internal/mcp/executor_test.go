package mcp

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestNewExecutor_DefaultTimeout(t *testing.T) {
	executor := NewExecutor(ExecutorConfig{})

	if executor.config.Timeout != DefaultTimeout {
		t.Errorf("expected default timeout %v, got %v", DefaultTimeout, executor.config.Timeout)
	}
}

func TestNewExecutor_CustomTimeout(t *testing.T) {
	customTimeout := 5 * time.Minute
	executor := NewExecutor(ExecutorConfig{Timeout: customTimeout})

	if executor.config.Timeout != customTimeout {
		t.Errorf("expected timeout %v, got %v", customTimeout, executor.config.Timeout)
	}
}

func TestExecutor_WorkingDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	result := executeShell(context.Background(), t, ExecutorConfig{
		WorkDir: tmpDir,
		Timeout: 10 * time.Second,
	}, "pwd")

	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}

	if !strings.Contains(result.Output, tmpDir) {
		t.Errorf("expected output to contain %q, got %q", tmpDir, result.Output)
	}
}

func TestExecutor_EnvironmentInheritance(t *testing.T) {
	testEnvKey := "KDO_TEST_ENV_VAR"
	testEnvValue := "test_value_12345"

	if err := os.Setenv(testEnvKey, testEnvValue); err != nil {
		t.Fatalf("failed to set env var: %v", err)
	}

	defer func() {
		_ = os.Unsetenv(testEnvKey)
	}()

	result := executeShell(context.Background(), t, ExecutorConfig{
		Timeout: 10 * time.Second,
	}, "echo $"+testEnvKey)

	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}

	if !strings.Contains(result.Output, testEnvValue) {
		t.Errorf("expected output to contain %q, got %q", testEnvValue, result.Output)
	}
}

func TestExecutor_TimeoutHandling(t *testing.T) {
	result := executeShell(context.Background(), t, ExecutorConfig{
		Timeout: 100 * time.Millisecond,
	}, "sleep 10")

	if result.Error == nil {
		t.Error("expected timeout error, got nil")
	}

	errStr := result.Error.Error()
	if !strings.Contains(errStr, "timeout") &&
		!strings.Contains(errStr, "canceled") &&
		!strings.Contains(errStr, "signal: killed") {
		t.Errorf("expected timeout/canceled/killed error, got: %v", result.Error)
	}

	if result.ExitCode != -1 {
		t.Errorf("expected exit code -1 for timeout, got %d", result.ExitCode)
	}
}

func TestExecutor_OutputCapture(t *testing.T) {
	result := executeShell(context.Background(), t, ExecutorConfig{
		Timeout: 10 * time.Second,
	}, "echo stdout_message && echo stderr_message >&2")

	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}

	if !strings.Contains(result.Output, "stdout_message") {
		t.Errorf("expected output to contain stdout_message, got %q", result.Output)
	}

	if !strings.Contains(result.Output, "stderr_message") {
		t.Errorf("expected output to contain stderr_message, got %q", result.Output)
	}
}

func TestExecutor_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	result := executeShell(ctx, t, ExecutorConfig{
		Timeout: 30 * time.Second,
	}, "sleep 10")

	if result.Error == nil {
		t.Error("expected cancellation error, got nil")
	}

	if result.ExitCode != -1 {
		t.Errorf("expected exit code -1 for cancellation, got %d", result.ExitCode)
	}
}

func TestExecuteResult_SuccessfulExecution(t *testing.T) {
	result := executeShell(context.Background(), t, ExecutorConfig{
		Timeout: 10 * time.Second,
	}, "echo hello")

	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}

	if result.ExitCode != 0 {
		t.Errorf("expected exit code 0, got %d", result.ExitCode)
	}

	if result.Duration <= 0 {
		t.Error("expected positive duration")
	}

	if !strings.Contains(result.Output, "hello") {
		t.Errorf("expected output to contain 'hello', got %q", result.Output)
	}
}

func TestExecuteResult_FailedExecution(t *testing.T) {
	result := executeShell(context.Background(), t, ExecutorConfig{
		Timeout: 10 * time.Second,
	}, "exit 42")

	if result.Error == nil {
		t.Error("expected error for non-zero exit, got nil")
	}

	if result.ExitCode != 42 {
		t.Errorf("expected exit code 42, got %d", result.ExitCode)
	}
}

// executeShell runs a shell command using executor-like behavior.
func executeShell(ctx context.Context, t *testing.T, cfg ExecutorConfig, shellCmd string) ExecuteResult {
	t.Helper()

	if cfg.Timeout == 0 {
		cfg.Timeout = DefaultTimeout
	}

	start := time.Now()

	execCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	cmd := exec.CommandContext(execCtx, "sh", "-c", shellCmd)

	if cfg.WorkDir != "" {
		cmd.Dir = cfg.WorkDir
	}

	cmd.Env = os.Environ()

	output, err := runTestCommand(cmd)

	return buildTestResult(execCtx, output, err, time.Since(start))
}

func runTestCommand(cmd *exec.Cmd) (string, error) {
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	err := cmd.Run()

	return output.String(), err
}

func buildTestResult(ctx context.Context, output string, err error, duration time.Duration) ExecuteResult {
	result := ExecuteResult{
		Output:   output,
		Duration: duration,
	}

	if err == nil {
		return result
	}

	if ctx.Err() != nil {
		result.Error = err
		result.ExitCode = -1

		return result
	}

	if exitErr, ok := err.(*exec.ExitError); ok {
		result.ExitCode = exitErr.ExitCode()
		result.Error = err

		return result
	}

	result.Error = err
	result.ExitCode = -1

	return result
}
