package opencode

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestNewProcessManager(t *testing.T) {
	t.Parallel()

	pm := NewProcessManager()
	if pm == nil {
		t.Error("NewProcessManager() returned nil")
	}
}

func TestValidateStartOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		opts    StartOptions
		wantErr bool
	}{
		{
			name:    "missing binary path",
			opts:    StartOptions{},
			wantErr: true,
		},
		{
			name:    "non-existent binary",
			opts:    StartOptions{BinaryPath: "/nonexistent/path/to/binary"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateStartOptions(tt.opts)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateStartOptions() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateStartOptions_WithRealBinary(t *testing.T) {
	// Create a temporary executable file
	tmpDir := t.TempDir()
	tmpBinary := tmpDir + "/test-binary"

	// Create the file
	if err := os.WriteFile(tmpBinary, []byte("#!/bin/sh\necho test"), 0o755); err != nil {
		t.Fatalf("Failed to create test binary: %v", err)
	}

	opts := StartOptions{BinaryPath: tmpBinary}
	err := validateStartOptions(opts)
	if err != nil {
		t.Errorf("validateStartOptions() with real binary returned error: %v", err)
	}
}

func TestProcessManager_ResolveWorkDir(t *testing.T) {
	t.Parallel()

	pm := &processManager{}

	// Test with explicit work dir
	result := pm.resolveWorkDir("/custom/path")
	if result != "/custom/path" {
		t.Errorf("resolveWorkDir() = %s, want /custom/path", result)
	}

	// Test with empty work dir (should use current directory)
	result = pm.resolveWorkDir("")
	cwd, _ := os.Getwd()
	if result != cwd && result != "." {
		t.Errorf("resolveWorkDir() = %s, want %s or .", result, cwd)
	}
}

func TestProcessManager_BuildEnvironment(t *testing.T) {
	t.Parallel()

	pm := &processManager{}

	opts := StartOptions{
		ConfigDir: "/home/user/.kdo",
		Environment: map[string]string{
			"CUSTOM_VAR": "custom_value",
		},
	}

	env := pm.buildEnvironment(opts)

	// Check that config dir is included
	foundConfigDir := false
	foundCustomVar := false
	for _, e := range env {
		if e == "OPENCODE_CONFIG_DIR=/home/user/.kdo" {
			foundConfigDir = true
		}
		if e == "CUSTOM_VAR=custom_value" {
			foundCustomVar = true
		}
	}

	if !foundConfigDir {
		t.Error("buildEnvironment() missing OPENCODE_CONFIG_DIR")
	}
	if !foundCustomVar {
		t.Error("buildEnvironment() missing CUSTOM_VAR")
	}
}

func TestExitCodeError(t *testing.T) {
	t.Parallel()

	err := &ExitCodeError{Code: 42}

	if err.ExitCode() != 42 {
		t.Errorf("ExitCode() = %d, want 42", err.ExitCode())
	}

	if err.Error() != "process exited with code 42" {
		t.Errorf("Error() = %s, want 'process exited with code 42'", err.Error())
	}
}

func TestGetExitCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want int
	}{
		{"nil error", nil, 0},
		{"exit code error", &ExitCodeError{Code: 5}, 5},
		{"other error", ErrProcessFailed, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := GetExitCode(tt.err)
			if result != tt.want {
				t.Errorf("GetExitCode() = %d, want %d", result, tt.want)
			}
		})
	}
}

func TestProcessManager_Start_InvalidOptions(t *testing.T) {
	t.Parallel()

	pm := NewProcessManager()

	err := pm.Start(context.Background(), StartOptions{})
	if err == nil {
		t.Error("Start() with invalid options should return error")
	}
}

func TestProcessManager_Start_BinaryNotFound(t *testing.T) {
	t.Parallel()

	pm := NewProcessManager()

	err := pm.Start(context.Background(), StartOptions{
		BinaryPath: "/nonexistent/path/to/binary",
	})
	if err == nil {
		t.Error("Start() with non-existent binary should return error")
	}
}

func TestForwardSignals_NilProcess(t *testing.T) {
	t.Parallel()

	pm := &processManager{}

	// Create channels
	processChan := make(chan *os.Process, 1)
	sigChan := make(chan os.Signal, 1)

	// Send nil process (simulates start failure)
	processChan <- nil
	close(processChan)

	// Send a signal - should not panic with nil process
	sigChan <- os.Interrupt

	// Close signal channel to end goroutine
	close(sigChan)

	// Run forwardSignals - should handle nil process gracefully
	done := make(chan struct{})
	go func() {
		pm.forwardSignals(processChan, sigChan)
		close(done)
	}()

	// Wait for completion with timeout
	select {
	case <-done:
		// Success - goroutine completed without panic
	case <-time.After(time.Second):
		t.Error("forwardSignals did not complete in time")
	}
}

func TestForwardSignals_ChannelClosed(t *testing.T) {
	t.Parallel()

	pm := &processManager{}

	// Create channels
	processChan := make(chan *os.Process, 1)
	sigChan := make(chan os.Signal, 1)

	// Close process channel immediately (simulates start failure)
	close(processChan)
	close(sigChan)

	// Run forwardSignals - should handle closed channels gracefully
	done := make(chan struct{})
	go func() {
		pm.forwardSignals(processChan, sigChan)
		close(done)
	}()

	// Wait for completion with timeout
	select {
	case <-done:
		// Success - goroutine completed without panic
	case <-time.After(time.Second):
		t.Error("forwardSignals did not complete in time")
	}
}
