//go:build property

package opencode

import (
	"bytes"
	"encoding/json"
	"testing"
	"unicode/utf8"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: direct-cli-commands, Property 7: JSON Format Validity
// **Validates: Requirements 5.3**
//
// For any CLI command executed with the `--format json` flag, the output
// SHALL be valid JSON.

// TestProperty_JSONFormatProducesValidJSON verifies that when format is "json",
// the output after Finalize is always valid JSON regardless of input content.
func TestProperty_JSONFormatProducesValidJSON(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("JSON format produces valid JSON for any output content", prop.ForAll(
		func(content string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			// Stream the content
			if err := h.Stream([]byte(content)); err != nil {
				return false
			}

			// Finalize to produce JSON output
			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify the output is valid JSON
			return json.Valid(buf.Bytes())
		},
		genOutputContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_JSONFormatWithSessionIDProducesValidJSON verifies that JSON output
// with session ID is always valid JSON.
func TestProperty_JSONFormatWithSessionIDProducesValidJSON(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("JSON format with session ID produces valid JSON", prop.ForAll(
		func(content, sessionID string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			h.SetSessionID(sessionID)
			if err := h.Stream([]byte(content)); err != nil {
				return false
			}
			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			// Verify session ID is in the output
			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			return result.SessionID == sessionID
		},
		genOutputContent(),
		genSessionID(),
	))

	properties.TestingRun(t)
}

// TestProperty_JSONFormatWithErrorProducesValidJSON verifies that JSON output
// with error message is always valid JSON.
func TestProperty_JSONFormatWithErrorProducesValidJSON(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("JSON format with error produces valid JSON", prop.ForAll(
		func(content, errorMsg string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			h.SetError(errorMsg)
			if err := h.Stream([]byte(content)); err != nil {
				return false
			}
			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			// Verify error is in the output
			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			return result.Error == errorMsg
		},
		genOutputContent(),
		genErrorMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_JSONFormatWithAllFieldsProducesValidJSON verifies that JSON output
// with all fields populated is always valid JSON.
func TestProperty_JSONFormatWithAllFieldsProducesValidJSON(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("JSON format with all fields produces valid JSON", prop.ForAll(
		func(content, sessionID, errorMsg string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			h.SetSessionID(sessionID)
			h.SetError(errorMsg)
			if err := h.Stream([]byte(content)); err != nil {
				return false
			}
			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			// Verify all fields are correctly set
			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			return result.Output == content &&
				result.SessionID == sessionID &&
				result.Error == errorMsg
		},
		genOutputContent(),
		genSessionID(),
		genErrorMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_JSONFormatMultipleStreamsProducesValidJSON verifies that multiple
// Stream calls result in valid JSON with concatenated content.
func TestProperty_JSONFormatMultipleStreamsProducesValidJSON(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("JSON format with multiple streams produces valid JSON", prop.ForAll(
		func(contents []string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			// Stream multiple content pieces
			var expectedContent string
			for _, content := range contents {
				if err := h.Stream([]byte(content)); err != nil {
					return false
				}
				expectedContent += content
			}

			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			// Verify content is concatenated correctly
			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			return result.Output == expectedContent
		},
		gen.SliceOfN(10, genOutputContent()),
	))

	properties.TestingRun(t)
}

// TestProperty_JSONFormatSpecialCharactersProducesValidJSON verifies that
// special characters (quotes, backslashes, newlines, etc.) are properly escaped.
func TestProperty_JSONFormatSpecialCharactersProducesValidJSON(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("JSON format escapes special characters correctly", prop.ForAll(
		func(content string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			if err := h.Stream([]byte(content)); err != nil {
				return false
			}
			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			// Verify content is preserved after round-trip
			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			return result.Output == content
		},
		genContentWithSpecialChars(),
	))

	properties.TestingRun(t)
}

// TestProperty_JSONFormatEmptyContentProducesValidJSON verifies that empty
// content produces valid JSON.
func TestProperty_JSONFormatEmptyContentProducesValidJSON(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("JSON format with empty content produces valid JSON", prop.ForAll(
		func(_ int) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			// Don't stream anything, just finalize
			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			// Verify empty output
			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			return result.Output == ""
		},
		gen.Int(), // Dummy generator to run the property
	))

	properties.TestingRun(t)
}

// TestProperty_JSONFormatUnicodeProducesValidJSON verifies that Unicode content
// is properly handled and produces valid JSON.
func TestProperty_JSONFormatUnicodeProducesValidJSON(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("JSON format handles Unicode correctly", prop.ForAll(
		func(content string) bool {
			// Skip invalid UTF-8 sequences
			if !utf8.ValidString(content) {
				return true
			}

			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			if err := h.Stream([]byte(content)); err != nil {
				return false
			}
			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			// Verify content is preserved
			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			return result.Output == content
		},
		genUnicodeContent(),
	))

	properties.TestingRun(t)
}

// TestProperty_JSONOutputStructureIsConsistent verifies that the JSON output
// always has the expected structure with output, session_id, and error fields.
func TestProperty_JSONOutputStructureIsConsistent(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("JSON output has consistent structure", prop.ForAll(
		func(content, sessionID, errorMsg string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			h.SetSessionID(sessionID)
			h.SetError(errorMsg)
			if err := h.Stream([]byte(content)); err != nil {
				return false
			}
			if err := h.Finalize(); err != nil {
				return false
			}

			// Parse as generic map to verify structure
			var rawResult map[string]interface{}
			if err := json.Unmarshal(buf.Bytes(), &rawResult); err != nil {
				return false
			}

			// Verify "output" field always exists
			if _, ok := rawResult["output"]; !ok {
				return false
			}

			// Verify no unexpected fields
			allowedFields := map[string]bool{
				"output":     true,
				"session_id": true,
				"error":      true,
			}
			for key := range rawResult {
				if !allowedFields[key] {
					return false
				}
			}

			return true
		},
		genOutputContent(),
		genSessionID(),
		genErrorMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_DefaultFormatDoesNotProduceJSON verifies that when format is
// "default", the output is NOT wrapped in JSON.
func TestProperty_DefaultFormatDoesNotProduceJSON(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Default format outputs raw content, not JSON", prop.ForAll(
		func(content string) bool {
			// Skip content that happens to be valid JSON
			if json.Valid([]byte(content)) {
				return true
			}

			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "default"})

			if err := h.Stream([]byte(content)); err != nil {
				return false
			}
			if err := h.Finalize(); err != nil {
				return false
			}

			// Output should be raw content, not JSON-wrapped
			return buf.String() == content
		},
		genNonJSONContent(),
	))

	properties.TestingRun(t)
}

// genOutputContent generates random output content for testing.
func genOutputContent() gopter.Gen {
	return gen.AnyString()
}

// genSessionID generates valid session IDs.
func genSessionID() gopter.Gen {
	return gen.OneGenOf(
		gen.Const(""),
		gen.RegexMatch("^[a-zA-Z0-9-]{8,36}$"),
	)
}

// genErrorMessage generates error messages.
func genErrorMessage() gopter.Gen {
	return gen.OneGenOf(
		gen.Const(""),
		gen.AnyString(),
	)
}

// genContentWithSpecialChars generates content with special JSON characters.
func genContentWithSpecialChars() gopter.Gen {
	specialChars := []string{
		"\"", "\\", "\n", "\r", "\t",
		"\\n", "\\t", "\\\"",
		"hello\"world", "path\\to\\file",
		"line1\nline2\nline3",
		"tab\there", "carriage\rreturn",
		"{\"nested\": \"json\"}",
		"[1, 2, 3]",
		"null", "true", "false",
	}

	return gen.OneGenOf(
		gen.OneConstOf(specialChars[0], specialChars[1], specialChars[2]),
		gen.OneConstOf(specialChars[3], specialChars[4], specialChars[5]),
		gen.OneConstOf(specialChars[6], specialChars[7], specialChars[8]),
		gen.OneConstOf(specialChars[9], specialChars[10], specialChars[11]),
		gen.OneConstOf(specialChars[12], specialChars[13], specialChars[14]),
		gen.AnyString().Map(func(s string) string {
			// Mix in special characters
			return s + "\n" + "\"quoted\"" + "\\" + s
		}),
	)
}

// genUnicodeContent generates content with Unicode characters.
func genUnicodeContent() gopter.Gen {
	unicodeExamples := []string{
		"Hello, 世界",
		"Привет мир",
		"مرحبا بالعالم",
		"🎉🚀💻",
		"日本語テスト",
		"한국어 테스트",
		"Ελληνικά",
		"עברית",
		"ไทย",
		"emoji: 😀😁😂🤣😃",
	}

	return gen.OneGenOf(
		gen.OneConstOf(unicodeExamples[0], unicodeExamples[1], unicodeExamples[2]),
		gen.OneConstOf(unicodeExamples[3], unicodeExamples[4], unicodeExamples[5]),
		gen.OneConstOf(unicodeExamples[6], unicodeExamples[7], unicodeExamples[8]),
		gen.Const(unicodeExamples[9]),
		gen.AnyString(),
	)
}

// genNonJSONContent generates content that is not valid JSON.
func genNonJSONContent() gopter.Gen {
	return gen.AnyString().SuchThat(func(s string) bool {
		return !json.Valid([]byte(s)) && s != ""
	})
}

// Feature: direct-cli-commands, Property 8: Quiet Mode Suppression
// **Validates: Requirements 5.4**
//
// For any CLI command executed with the `--quiet` flag, progress messages
// SHALL NOT appear in stdout. Non-progress messages should still appear.

// TestProperty_QuietModeSuppressesProgressMessages verifies that when quiet mode
// is enabled, progress messages (containing progress indicators) are suppressed.
func TestProperty_QuietModeSuppressesProgressMessages(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Quiet mode suppresses progress messages", prop.ForAll(
		func(progressContent string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "default", Quiet: true})

			// Stream the progress content
			if err := h.Stream([]byte(progressContent)); err != nil {
				return false
			}

			if err := h.Finalize(); err != nil {
				return false
			}

			// Progress messages should be suppressed - buffer should be empty
			return buf.Len() == 0
		},
		genProgressMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_QuietModeAllowsNonProgressMessages verifies that when quiet mode
// is enabled, non-progress messages still appear in output.
func TestProperty_QuietModeAllowsNonProgressMessages(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Quiet mode allows non-progress messages", prop.ForAll(
		func(content string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "default", Quiet: true})

			// Stream the non-progress content
			if err := h.Stream([]byte(content)); err != nil {
				return false
			}

			if err := h.Finalize(); err != nil {
				return false
			}

			// Non-progress messages should appear in output
			return buf.String() == content
		},
		genNonProgressMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_QuietModeProgressVsNonProgressDichotomy verifies that for any
// content, it is either suppressed (progress) or passed through (non-progress).
func TestProperty_QuietModeProgressVsNonProgressDichotomy(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Content is either suppressed or passed through in quiet mode", prop.ForAll(
		func(content string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "default", Quiet: true})

			// Stream the content
			if err := h.Stream([]byte(content)); err != nil {
				return false
			}

			if err := h.Finalize(); err != nil {
				return false
			}

			// Content should either be fully suppressed or fully passed through
			output := buf.String()
			return output == "" || output == content
		},
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// TestProperty_NonQuietModePassesAllMessages verifies that when quiet mode
// is disabled, all messages (including progress) appear in output.
func TestProperty_NonQuietModePassesAllMessages(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Non-quiet mode passes all messages including progress", prop.ForAll(
		func(content string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "default", Quiet: false})

			// Stream the content
			if err := h.Stream([]byte(content)); err != nil {
				return false
			}

			if err := h.Finalize(); err != nil {
				return false
			}

			// All content should appear in output
			return buf.String() == content
		},
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// TestProperty_QuietModeWithMultipleStreams verifies that quiet mode correctly
// handles multiple stream calls, suppressing only progress messages.
func TestProperty_QuietModeWithMultipleStreams(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Quiet mode handles multiple streams correctly", prop.ForAll(
		func(progressMsgs []string, nonProgressMsgs []string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "default", Quiet: true})

			// Stream progress messages (should be suppressed)
			for _, msg := range progressMsgs {
				if err := h.Stream([]byte(msg)); err != nil {
					return false
				}
			}

			// Stream non-progress messages (should appear)
			var expectedOutput string
			for _, msg := range nonProgressMsgs {
				if err := h.Stream([]byte(msg)); err != nil {
					return false
				}
				expectedOutput += msg
			}

			if err := h.Finalize(); err != nil {
				return false
			}

			// Only non-progress messages should appear
			return buf.String() == expectedOutput
		},
		gen.SliceOfN(5, genProgressMessage()),
		gen.SliceOfN(5, genNonProgressMessage()),
	))

	properties.TestingRun(t)
}

// TestProperty_QuietModeWithJSONFormat verifies that quiet mode works correctly
// with JSON format, suppressing progress messages from the buffered output.
func TestProperty_QuietModeWithJSONFormat(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Quiet mode with JSON format suppresses progress in output field", prop.ForAll(
		func(progressMsg, nonProgressMsg string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json", Quiet: true})

			// Stream progress message (should be suppressed)
			if err := h.Stream([]byte(progressMsg)); err != nil {
				return false
			}

			// Stream non-progress message (should appear)
			if err := h.Stream([]byte(nonProgressMsg)); err != nil {
				return false
			}

			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			// Verify only non-progress content in output
			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			// Output should only contain non-progress message
			return result.Output == nonProgressMsg
		},
		genProgressMessage(),
		genNonProgressMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_QuietModePreservesFinalResult verifies that quiet mode still
// produces a final result (the output is not completely empty for non-progress content).
func TestProperty_QuietModePreservesFinalResult(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Quiet mode preserves final result for non-progress content", prop.ForAll(
		func(content string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "default", Quiet: true})

			// Stream non-progress content
			if err := h.Stream([]byte(content)); err != nil {
				return false
			}

			if err := h.Finalize(); err != nil {
				return false
			}

			// Non-progress content should be preserved exactly
			return buf.String() == content
		},
		genNonProgressMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_QuietModeIsQuietAccessor verifies that IsQuiet() correctly
// reflects the quiet mode setting.
func TestProperty_QuietModeIsQuietAccessor(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("IsQuiet accessor reflects quiet mode setting", prop.ForAll(
		func(quiet bool) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Quiet: quiet})

			return h.IsQuiet() == quiet
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// genProgressMessage generates messages that contain progress indicators.
// These should be suppressed in quiet mode.
func genProgressMessage() gopter.Gen {
	progressIndicators := []string{
		"Loading...",
		"Processing...",
		"Waiting...",
		"[1/5] Installing dependencies",
		"[INFO] Building project",
		"⠋ Spinning up",
		"⠙ Loading resources",
		"⠹ Processing data",
		"⠸ Almost done",
		"⠼ Finalizing",
		"⠴ Cleaning up",
		"⠦ Wrapping up",
		"⠧ Nearly there",
		"⠇ Just a moment",
		"⠏ Starting up",
		"Executing: npm install",
		"Starting container...",
		"Loading configuration...",
		"Processing request...",
		"Waiting for response...",
	}

	return gen.OneConstOf(
		progressIndicators[0], progressIndicators[1], progressIndicators[2],
		progressIndicators[3], progressIndicators[4], progressIndicators[5],
		progressIndicators[6], progressIndicators[7], progressIndicators[8],
		progressIndicators[9], progressIndicators[10], progressIndicators[11],
		progressIndicators[12], progressIndicators[13], progressIndicators[14],
		progressIndicators[15], progressIndicators[16], progressIndicators[17],
		progressIndicators[18], progressIndicators[19],
	)
}

// genNonProgressMessage generates messages that do NOT contain progress indicators.
// These should NOT be suppressed in quiet mode.
func genNonProgressMessage() gopter.Gen {
	// Generate content that doesn't contain any progress indicators
	nonProgressExamples := []string{
		"Hello, World!",
		"Result: success",
		"Error: file not found",
		"Output: 42",
		"Done",
		"Complete",
		"Finished",
		"The answer is 42",
		"User created successfully",
		"File saved to /tmp/output.txt",
		"Connection established",
		"Authentication successful",
		"Data retrieved",
		"Operation completed",
		"Task finished",
	}

	return gen.OneConstOf(
		nonProgressExamples[0], nonProgressExamples[1], nonProgressExamples[2],
		nonProgressExamples[3], nonProgressExamples[4], nonProgressExamples[5],
		nonProgressExamples[6], nonProgressExamples[7], nonProgressExamples[8],
		nonProgressExamples[9], nonProgressExamples[10], nonProgressExamples[11],
		nonProgressExamples[12], nonProgressExamples[13], nonProgressExamples[14],
	)
}

// Feature: direct-cli-commands, Property 9: Error Output Routing
// **Validates: Requirements 5.5**
//
// For any CLI command that produces an error, the error message SHALL be
// written to stderr, not stdout. In the OutputHandler implementation, this
// means error messages set via SetError() should be stored separately from
// regular output and appear in the "error" field of JSON output.

// TestProperty_ErrorMessageStoredSeparately verifies that error messages set
// via SetError() are stored separately from regular output content.
func TestProperty_ErrorMessageStoredSeparately(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Error messages are stored separately from output content", prop.ForAll(
		func(output, errorMsg string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			// Stream regular output
			if err := h.Stream([]byte(output)); err != nil {
				return false
			}

			// Set error message
			h.SetError(errorMsg)

			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			// Parse and verify separation
			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			// Output and error should be stored in separate fields
			return result.Output == output && result.Error == errorMsg
		},
		genOutputContent(),
		genErrorMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_ErrorMessageInJSONErrorField verifies that error messages
// appear in the "error" field of JSON output, not mixed with regular output.
func TestProperty_ErrorMessageInJSONErrorField(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Error messages appear in JSON error field", prop.ForAll(
		func(errorMsg string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			// Set error message without any regular output
			h.SetError(errorMsg)

			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			// Parse as raw map to verify field structure
			var rawResult map[string]interface{}
			if err := json.Unmarshal(buf.Bytes(), &rawResult); err != nil {
				return false
			}

			// If error message is non-empty, it should be in the "error" field
			if errorMsg != "" {
				errorField, ok := rawResult["error"]
				if !ok {
					return false
				}
				errorStr, ok := errorField.(string)
				if !ok {
					return false
				}
				return errorStr == errorMsg
			}

			// Empty error message should result in empty or missing error field
			return true
		},
		genNonEmptyErrorMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_ErrorMessageNotInOutputField verifies that error messages
// do not appear in the "output" field of JSON output.
func TestProperty_ErrorMessageNotInOutputField(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Error messages do not appear in output field", prop.ForAll(
		func(output, errorMsg string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			// Stream regular output
			if err := h.Stream([]byte(output)); err != nil {
				return false
			}

			// Set error message
			h.SetError(errorMsg)

			if err := h.Finalize(); err != nil {
				return false
			}

			// Parse result
			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			// Output field should only contain streamed content, not error
			// The key property: output equals exactly what was streamed
			return result.Output == output
		},
		genOutputContent(),
		genNonEmptyErrorMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_ErrorMessagePreservedExactly verifies that error messages
// are preserved exactly as set, without modification.
func TestProperty_ErrorMessagePreservedExactly(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Error messages are preserved exactly", prop.ForAll(
		func(errorMsg string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			h.SetError(errorMsg)

			if err := h.Finalize(); err != nil {
				return false
			}

			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			// Error message should be exactly as set
			return result.Error == errorMsg
		},
		genErrorMessageWithSpecialChars(),
	))

	properties.TestingRun(t)
}

// TestProperty_ErrorMessageWithUnicode verifies that error messages
// containing Unicode characters are handled correctly.
func TestProperty_ErrorMessageWithUnicode(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Error messages with Unicode are handled correctly", prop.ForAll(
		func(errorMsg string) bool {
			// Skip invalid UTF-8 sequences
			if !utf8.ValidString(errorMsg) {
				return true
			}

			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			h.SetError(errorMsg)

			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			return result.Error == errorMsg
		},
		genUnicodeErrorMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_MultipleSetErrorOverwrites verifies that calling SetError
// multiple times overwrites the previous error message.
func TestProperty_MultipleSetErrorOverwrites(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Multiple SetError calls overwrite previous error", prop.ForAll(
		func(errors []string) bool {
			if len(errors) == 0 {
				return true
			}

			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			// Set multiple error messages
			for _, errMsg := range errors {
				h.SetError(errMsg)
			}

			if err := h.Finalize(); err != nil {
				return false
			}

			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			// Only the last error message should be present
			lastError := errors[len(errors)-1]
			return result.Error == lastError
		},
		gen.SliceOfN(5, genErrorMessage()).SuchThat(func(s []string) bool {
			return len(s) > 0
		}),
	))

	properties.TestingRun(t)
}

// TestProperty_ErrorMessageIndependentOfOutput verifies that setting an
// error message does not affect the output content.
func TestProperty_ErrorMessageIndependentOfOutput(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Error message does not affect output content", prop.ForAll(
		func(output, errorMsg string) bool {
			// Test with error
			var bufWithError bytes.Buffer
			hWithError := NewOutputHandler(OutputOptions{Writer: &bufWithError, Format: "json"})
			if err := hWithError.Stream([]byte(output)); err != nil {
				return false
			}
			hWithError.SetError(errorMsg)
			if err := hWithError.Finalize(); err != nil {
				return false
			}

			// Test without error
			var bufWithoutError bytes.Buffer
			hWithoutError := NewOutputHandler(OutputOptions{Writer: &bufWithoutError, Format: "json"})
			if err := hWithoutError.Stream([]byte(output)); err != nil {
				return false
			}
			if err := hWithoutError.Finalize(); err != nil {
				return false
			}

			// Parse both results
			var resultWithError, resultWithoutError OutputResult
			if err := json.Unmarshal(bufWithError.Bytes(), &resultWithError); err != nil {
				return false
			}
			if err := json.Unmarshal(bufWithoutError.Bytes(), &resultWithoutError); err != nil {
				return false
			}

			// Output content should be identical regardless of error
			return resultWithError.Output == resultWithoutError.Output
		},
		genOutputContent(),
		genErrorMessage(),
	))

	properties.TestingRun(t)
}

// TestProperty_ErrorMessageWithEmptyOutput verifies that error messages
// work correctly even when there is no regular output.
func TestProperty_ErrorMessageWithEmptyOutput(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("Error messages work with empty output", prop.ForAll(
		func(errorMsg string) bool {
			var buf bytes.Buffer
			h := NewOutputHandler(OutputOptions{Writer: &buf, Format: "json"})

			// Don't stream any output, just set error
			h.SetError(errorMsg)

			if err := h.Finalize(); err != nil {
				return false
			}

			// Verify valid JSON
			if !json.Valid(buf.Bytes()) {
				return false
			}

			var result OutputResult
			if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
				return false
			}

			// Output should be empty, error should be set
			return result.Output == "" && result.Error == errorMsg
		},
		genNonEmptyErrorMessage(),
	))

	properties.TestingRun(t)
}

// genNonEmptyErrorMessage generates non-empty error messages.
func genNonEmptyErrorMessage() gopter.Gen {
	errorExamples := []string{
		"file not found",
		"permission denied",
		"connection refused",
		"timeout exceeded",
		"invalid argument",
		"operation failed",
		"Docker is not running",
		"OPENROUTER_API_KEY is required",
		"container not found",
		"command execution failed",
		"Error: unable to connect to server",
		"Failed to start container: image not found",
		"Authentication failed: invalid credentials",
		"Network error: connection reset by peer",
		"Validation error: missing required field 'name'",
	}

	return gen.OneConstOf(
		errorExamples[0], errorExamples[1], errorExamples[2],
		errorExamples[3], errorExamples[4], errorExamples[5],
		errorExamples[6], errorExamples[7], errorExamples[8],
		errorExamples[9], errorExamples[10], errorExamples[11],
		errorExamples[12], errorExamples[13], errorExamples[14],
	)
}

// genErrorMessageWithSpecialChars generates error messages with special characters.
func genErrorMessageWithSpecialChars() gopter.Gen {
	specialErrorExamples := []string{
		"Error: file \"config.json\" not found",
		"Path: C:\\Users\\test\\file.txt",
		"Message with\nnewline",
		"Tab\there",
		"Quotes: 'single' and \"double\"",
		"Backslash: \\n is not a newline",
		"Mixed: \"path\\to\\file\" failed",
		"JSON-like: {\"error\": \"nested\"}",
		"Array-like: [1, 2, 3]",
		"Unicode: 错误消息",
	}

	return gen.OneGenOf(
		gen.OneConstOf(specialErrorExamples[0], specialErrorExamples[1], specialErrorExamples[2]),
		gen.OneConstOf(specialErrorExamples[3], specialErrorExamples[4], specialErrorExamples[5]),
		gen.OneConstOf(specialErrorExamples[6], specialErrorExamples[7], specialErrorExamples[8]),
		gen.Const(specialErrorExamples[9]),
		gen.AnyString(),
	)
}

// genUnicodeErrorMessage generates error messages with Unicode characters.
func genUnicodeErrorMessage() gopter.Gen {
	unicodeErrorExamples := []string{
		"错误：文件未找到",
		"Ошибка: файл не найден",
		"خطأ: الملف غير موجود",
		"エラー：ファイルが見つかりません",
		"오류: 파일을 찾을 수 없습니다",
		"Σφάλμα: το αρχείο δεν βρέθηκε",
		"שגיאה: הקובץ לא נמצא",
		"ข้อผิดพลาด: ไม่พบไฟล์",
		"Error with emoji: ❌ Failed 🚫",
		"Mixed: Error 错误 Ошибка",
	}

	return gen.OneGenOf(
		gen.OneConstOf(unicodeErrorExamples[0], unicodeErrorExamples[1], unicodeErrorExamples[2]),
		gen.OneConstOf(unicodeErrorExamples[3], unicodeErrorExamples[4], unicodeErrorExamples[5]),
		gen.OneConstOf(unicodeErrorExamples[6], unicodeErrorExamples[7], unicodeErrorExamples[8]),
		gen.Const(unicodeErrorExamples[9]),
		gen.AnyString(),
	)
}
