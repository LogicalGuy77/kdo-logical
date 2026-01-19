package opencode

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

// OutputOptions configures the output handler behavior.
type OutputOptions struct {
	// Writer is the primary output destination (defaults to os.Stdout).
	Writer io.Writer

	// Format specifies the output format: "default" or "json".
	Format string

	// Quiet suppresses progress messages, only showing final results.
	Quiet bool

	// OutputFile is an optional file path to write output to.
	OutputFile string
}

// OutputHandler manages command output streaming and formatting.
type OutputHandler struct {
	writer     io.Writer
	format     string
	quiet      bool
	outputFile string

	// file is the opened output file (if OutputFile is set).
	file *os.File

	// buffer collects output for JSON formatting.
	buffer *bytes.Buffer

	// sessionID stores the session ID for JSON output.
	sessionID string

	// errorMsg stores the error message for JSON output.
	errorMsg string

	// mu protects concurrent writes.
	mu sync.Mutex

	// closed tracks whether Finalize has been called.
	closed bool
}

// NewOutputHandler creates a new output handler with the given options.
func NewOutputHandler(opts OutputOptions) *OutputHandler {
	writer := opts.Writer
	if writer == nil {
		writer = os.Stdout
	}

	format := opts.Format
	if format == "" {
		format = "default"
	}

	h := &OutputHandler{
		writer:     writer,
		format:     format,
		quiet:      opts.Quiet,
		outputFile: opts.OutputFile,
		buffer:     &bytes.Buffer{},
	}

	return h
}

// Stream writes output data in real-time.
// In quiet mode, progress messages are suppressed.
// In JSON mode, output is buffered for final formatting.
func (h *OutputHandler) Stream(data []byte) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return fmt.Errorf("output handler is closed")
	}

	// In quiet mode, skip progress messages.
	if h.quiet && h.isProgressMessage(data) {
		return nil
	}

	// Buffer data for JSON formatting.
	if h.format == "json" {
		_, err := h.buffer.Write(data)
		return err
	}

	// Stream to primary writer.
	if err := h.writeToWriter(data); err != nil {
		return err
	}

	// Also write to file if configured.
	if err := h.writeToFile(data); err != nil {
		return err
	}

	return nil
}

// StreamLine writes a line of output with a newline appended.
func (h *OutputHandler) StreamLine(line string) error {
	return h.Stream([]byte(line + "\n"))
}

// Finalize completes output handling.
// For JSON format, it outputs the formatted JSON.
// It closes any open file handles.
func (h *OutputHandler) Finalize() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return nil
	}
	h.closed = true

	var finalErr error

	// For JSON format, output the formatted result.
	if h.format == "json" {
		if err := h.outputJSON(); err != nil {
			finalErr = err
		}
	}

	// Close file if opened.
	if h.file != nil {
		if err := h.file.Close(); err != nil && finalErr == nil {
			finalErr = fmt.Errorf("closing output file: %w", err)
		}
		h.file = nil
	}

	return finalErr
}

// isProgressMessage determines if data is a progress message.
// Progress messages typically contain status indicators.
func (h *OutputHandler) isProgressMessage(data []byte) bool {
	line := string(data)

	// Common progress indicators.
	progressIndicators := []string{
		"...",
		"[",
		"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏", // Spinner chars
		"Executing:",
		"Starting",
		"Loading",
		"Processing",
		"Waiting",
	}

	for _, indicator := range progressIndicators {
		if strings.Contains(line, indicator) {
			return true
		}
	}

	return false
}

// writeToWriter writes data to the primary writer.
func (h *OutputHandler) writeToWriter(data []byte) error {
	_, err := h.writer.Write(data)
	if err != nil {
		return fmt.Errorf("writing to output: %w", err)
	}
	return nil
}

// writeToFile writes data to the output file if configured.
func (h *OutputHandler) writeToFile(data []byte) error {
	if h.outputFile == "" {
		return nil
	}

	// Open file lazily on first write.
	if h.file == nil {
		f, err := os.Create(h.outputFile)
		if err != nil {
			return fmt.Errorf("creating output file %s: %w", h.outputFile, err)
		}
		h.file = f
	}

	_, err := h.file.Write(data)
	if err != nil {
		return fmt.Errorf("writing to output file: %w", err)
	}

	return nil
}

// outputJSON formats and outputs the buffered content as JSON.
func (h *OutputHandler) outputJSON() error {
	output := OutputResult{
		Output:    h.buffer.String(),
		SessionID: h.sessionID,
		Error:     h.errorMsg,
	}

	jsonData, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling JSON output: %w", err)
	}

	if err := h.writeJSONToWriter(jsonData); err != nil {
		return err
	}

	return h.writeJSONToFile(jsonData)
}

// writeJSONToWriter writes JSON data to the primary writer.
func (h *OutputHandler) writeJSONToWriter(jsonData []byte) error {
	if _, err := h.writer.Write(jsonData); err != nil {
		return fmt.Errorf("writing JSON output: %w", err)
	}
	if _, err := h.writer.Write([]byte("\n")); err != nil {
		return fmt.Errorf("writing JSON newline: %w", err)
	}
	return nil
}

// writeJSONToFile writes JSON data to the output file if configured.
func (h *OutputHandler) writeJSONToFile(jsonData []byte) error {
	if h.outputFile == "" {
		return nil
	}

	if h.file == nil {
		f, err := os.Create(h.outputFile)
		if err != nil {
			return fmt.Errorf("creating output file %s: %w", h.outputFile, err)
		}
		h.file = f
	}

	if _, err := h.file.Write(jsonData); err != nil {
		return fmt.Errorf("writing JSON to file: %w", err)
	}
	if _, err := h.file.WriteString("\n"); err != nil {
		return fmt.Errorf("writing JSON newline to file: %w", err)
	}

	return nil
}

// OutputResult represents the JSON output structure.
type OutputResult struct {
	Output    string `json:"output"`
	SessionID string `json:"session_id,omitempty"`
	Error     string `json:"error,omitempty"`
}

// SetSessionID updates the session ID in the output result.
// This should be called before Finalize for JSON output.
func (h *OutputHandler) SetSessionID(sessionID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sessionID = sessionID
}

// SetError sets an error message for the output result.
// This should be called before Finalize for JSON output.
func (h *OutputHandler) SetError(errMsg string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.errorMsg = errMsg
}

// GetFormat returns the configured output format.
func (h *OutputHandler) GetFormat() string {
	return h.format
}

// IsQuiet returns whether quiet mode is enabled.
func (h *OutputHandler) IsQuiet() bool {
	return h.quiet
}

// GetOutputFile returns the configured output file path.
func (h *OutputHandler) GetOutputFile() string {
	return h.outputFile
}
