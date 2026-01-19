package opencode

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newOutputHandlerTestCases returns test cases for NewOutputHandler.
func newOutputHandlerTestCases() []struct {
	name       string
	opts       OutputOptions
	wantFormat string
	wantQuiet  bool
} {
	return []struct {
		name       string
		opts       OutputOptions
		wantFormat string
		wantQuiet  bool
	}{
		{"default options", OutputOptions{}, "default", false},
		{"json format", OutputOptions{Format: "json"}, "json", false},
		{"quiet mode", OutputOptions{Quiet: true}, "default", true},
		{"all options", OutputOptions{Format: "json", Quiet: true}, "json", true},
	}
}

func TestNewOutputHandler(t *testing.T) {
	t.Parallel()

	for _, tt := range newOutputHandlerTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := NewOutputHandler(tt.opts)
			if h.GetFormat() != tt.wantFormat {
				t.Errorf("GetFormat() = %q, want %q", h.GetFormat(), tt.wantFormat)
			}
			if h.IsQuiet() != tt.wantQuiet {
				t.Errorf("IsQuiet() = %v, want %v", h.IsQuiet(), tt.wantQuiet)
			}
		})
	}
}

// streamTestCases returns test cases for Stream.
func streamTestCases() []struct {
	name     string
	data     []byte
	wantData string
} {
	return []struct {
		name     string
		data     []byte
		wantData string
	}{
		{"stream to stdout", []byte("Hello, World!"), "Hello, World!"},
		{"stream multiple lines", []byte("Line 1\nLine 2\n"), "Line 1\nLine 2\n"},
	}
}

func TestOutputHandler_Stream(t *testing.T) {
	t.Parallel()

	for _, tt := range streamTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf})
			if err := h.Stream(tt.data); err != nil {
				t.Fatalf("Stream() error = %v", err)
			}
			if buf.String() != tt.wantData {
				t.Errorf("Stream() output = %q, want %q", buf.String(), tt.wantData)
			}
		})
	}
}

func TestOutputHandler_StreamLine(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	h := NewOutputHandler(OutputOptions{Writer: &buf})
	if err := h.StreamLine("Hello"); err != nil {
		t.Fatalf("StreamLine() error = %v", err)
	}
	if buf.String() != "Hello\n" {
		t.Errorf("StreamLine() output = %q, want %q", buf.String(), "Hello\n")
	}
}

// quietModeTestCases returns test cases for quiet mode.
func quietModeTestCases() []struct {
	name       string
	data       string
	wantOutput bool
} {
	return []struct {
		name       string
		data       string
		wantOutput bool
	}{
		{"progress with dots suppressed", "Loading...", false},
		{"progress with brackets suppressed", "[1/5] Processing", false},
		{"executing message suppressed", "Executing: opencode run", false},
		{"starting message suppressed", "Starting container", false},
		{"regular output not suppressed", "Final result: success", true},
		{"error output not suppressed", "Error: something failed", true},
	}
}

func TestOutputHandler_QuietMode(t *testing.T) {
	t.Parallel()

	for _, tt := range quietModeTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Quiet: true})
			if err := h.Stream([]byte(tt.data)); err != nil {
				t.Fatalf("Stream() error = %v", err)
			}
			hasOutput := buf.Len() > 0
			if hasOutput != tt.wantOutput {
				t.Errorf("hasOutput = %v, want %v (data: %q)", hasOutput, tt.wantOutput, tt.data)
			}
		})
	}
}

func TestOutputHandler_JSONFormat(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

	if err := h.Stream([]byte("Line 1\n")); err != nil {
		t.Fatalf("Stream() error = %v", err)
	}
	if err := h.Stream([]byte("Line 2\n")); err != nil {
		t.Fatalf("Stream() error = %v", err)
	}
	if buf.Len() > 0 {
		t.Errorf("Buffer should be empty before Finalize, got %q", buf.String())
	}
	if err := h.Finalize(); err != nil {
		t.Fatalf("Finalize() error = %v", err)
	}

	var result OutputResult
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v (output: %q)", err, buf.String())
	}
	if result.Output != "Line 1\nLine 2\n" {
		t.Errorf("JSON output = %q, want %q", result.Output, "Line 1\nLine 2\n")
	}
}

func TestOutputHandler_FileOutput(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "output.txt")

	var buf bytes.Buffer
	h := NewOutputHandler(OutputOptions{Writer: &buf, OutputFile: outputFile})

	if err := h.Stream([]byte("Test output\n")); err != nil {
		t.Fatalf("Stream() error = %v", err)
	}
	if err := h.Finalize(); err != nil {
		t.Fatalf("Finalize() error = %v", err)
	}

	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	if string(content) != "Test output\n" {
		t.Errorf("File content = %q, want %q", string(content), "Test output\n")
	}
	if buf.String() != "Test output\n" {
		t.Errorf("Stdout content = %q, want %q", buf.String(), "Test output\n")
	}
}

func TestOutputHandler_JSONFileOutput(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "output.json")

	var buf bytes.Buffer
	h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json", OutputFile: outputFile})

	if err := h.Stream([]byte("Test output")); err != nil {
		t.Fatalf("Stream() error = %v", err)
	}
	if err := h.Finalize(); err != nil {
		t.Fatalf("Finalize() error = %v", err)
	}

	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	var result OutputResult
	if err := json.Unmarshal(content, &result); err != nil {
		t.Fatalf("Failed to unmarshal JSON from file: %v", err)
	}
	if result.Output != "Test output" {
		t.Errorf("JSON output = %q, want %q", result.Output, "Test output")
	}
}

func TestOutputHandler_Finalize_Idempotent(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	h := NewOutputHandler(OutputOptions{Writer: &buf})

	if err := h.Finalize(); err != nil {
		t.Fatalf("First Finalize() error = %v", err)
	}
	if err := h.Finalize(); err != nil {
		t.Fatalf("Second Finalize() error = %v", err)
	}
}

func TestOutputHandler_StreamAfterFinalize(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	h := NewOutputHandler(OutputOptions{Writer: &buf})

	if err := h.Finalize(); err != nil {
		t.Fatalf("Finalize() error = %v", err)
	}
	err := h.Stream([]byte("data"))
	if err == nil {
		t.Error("Stream() after Finalize() should return error")
	}
	if !strings.Contains(err.Error(), "closed") {
		t.Errorf("Error should mention 'closed', got: %v", err)
	}
}

func TestOutputHandler_InvalidOutputFile(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	h := NewOutputHandler(OutputOptions{Writer: &buf, OutputFile: "/nonexistent/directory/file.txt"})

	err := h.Stream([]byte("data"))
	if err == nil {
		t.Error("Stream() with invalid output file should return error")
	}
}

func TestOutputHandler_GetOutputFile(t *testing.T) {
	t.Parallel()

	h := NewOutputHandler(OutputOptions{OutputFile: "/path/to/output.txt"})
	if h.GetOutputFile() != "/path/to/output.txt" {
		t.Errorf("GetOutputFile() = %q, want %q", h.GetOutputFile(), "/path/to/output.txt")
	}
}

func TestOutputHandler_ConcurrentWrites(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	h := NewOutputHandler(OutputOptions{Writer: &buf})

	done := make(chan bool, 10)
	for range 10 {
		go func() {
			_ = h.StreamLine("Line from goroutine")
			done <- true
		}()
	}
	for range 10 {
		<-done
	}

	if err := h.Finalize(); err != nil {
		t.Fatalf("Finalize() error = %v", err)
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 10 {
		t.Errorf("Expected 10 lines, got %d", len(lines))
	}
}

func TestOutputHandler_SetSessionID(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

	h.SetSessionID("test-session-123")
	if err := h.Stream([]byte("output")); err != nil {
		t.Fatalf("Stream() error = %v", err)
	}
	if err := h.Finalize(); err != nil {
		t.Fatalf("Finalize() error = %v", err)
	}

	var result OutputResult
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}
	if result.SessionID != "test-session-123" {
		t.Errorf("SessionID = %q, want %q", result.SessionID, "test-session-123")
	}
}

func TestOutputHandler_SetError(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

	h.SetError("something went wrong")
	if err := h.Finalize(); err != nil {
		t.Fatalf("Finalize() error = %v", err)
	}

	var result OutputResult
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}
	if result.Error != "something went wrong" {
		t.Errorf("Error = %q, want %q", result.Error, "something went wrong")
	}
}
