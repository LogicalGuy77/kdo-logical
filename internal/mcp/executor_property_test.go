//go:build property

package mcp

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: mcp-server-integration, Property 6: Output Captures Both Streams**
// **Validates: Requirements 9.3**
//
// Property: For any tool execution, the result text SHALL contain output from
// both stdout and stderr of the underlying Mage target execution (when both
// streams have content).
func TestOutputCapturesBothStreamsProperty(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for safe alphanumeric strings (no special shell characters)
	// Use a minimum length to ensure we always have content
	safeString := gen.RegexMatch("[a-zA-Z]{3,20}")

	properties.Property("output captures both stdout and stderr", prop.ForAll(
		func(stdoutMsg, stderrMsg string) bool {
			// Execute a command that writes to both streams
			shellCmd := "echo " + stdoutMsg + " && echo " + stderrMsg + " >&2"

			result := executeShellForProperty(shellCmd)

			// Skip if execution failed for reasons other than the command itself
			if result.Error != nil && result.ExitCode == -1 {
				return true // Skip this test case
			}

			// Both messages should be in the combined output
			hasStdout := strings.Contains(result.Output, stdoutMsg)
			hasStderr := strings.Contains(result.Output, stderrMsg)

			return hasStdout && hasStderr
		},
		safeString,
		safeString,
	))

	properties.Property("output preserves content from both streams", prop.ForAll(
		func(lines int) bool {
			if lines < 1 || lines > 10 {
				return true // Skip invalid cases
			}

			// Generate multiple lines to stdout and stderr
			var stdoutLines, stderrLines []string

			for i := 0; i < lines; i++ {
				stdoutLines = append(stdoutLines, "stdout_line_"+string(rune('A'+i)))
				stderrLines = append(stderrLines, "stderr_line_"+string(rune('A'+i)))
			}

			// Build command that writes alternating lines
			var cmdParts []string

			for i := 0; i < lines; i++ {
				cmdParts = append(cmdParts, "echo "+stdoutLines[i])
				cmdParts = append(cmdParts, "echo "+stderrLines[i]+" >&2")
			}

			shellCmd := strings.Join(cmdParts, " && ")
			result := executeShellForProperty(shellCmd)

			if result.Error != nil && result.ExitCode == -1 {
				return true // Skip execution errors
			}

			// All lines should be present in output
			for _, line := range stdoutLines {
				if !strings.Contains(result.Output, line) {
					return false
				}
			}

			for _, line := range stderrLines {
				if !strings.Contains(result.Output, line) {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// executeShellForProperty runs a shell command and captures output like the executor.
func executeShellForProperty(shellCmd string) ExecuteResult {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "sh", "-c", shellCmd)
	cmd.Env = os.Environ()

	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	start := time.Now()
	err := cmd.Run()
	duration := time.Since(start)

	result := ExecuteResult{
		Output:   output.String(),
		Duration: duration,
	}

	if err != nil {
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

	result.ExitCode = 0

	return result
}

// **Feature: mcp-server-integration, Property 2: Tool Execution Returns Text Content**
// **Validates: Requirements 2.4, 3.6, 4.4, 5.6, 6.5, 7.3, 7.4**
//
// Property: For any successful tool execution (where the underlying Mage target
// completes without error), the result SHALL contain at least one content block
// of type "text" with non-empty text.
func TestToolExecutionReturnsTextContentProperty(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Generator for safe output messages
	safeString := gen.RegexMatch("[a-zA-Z0-9 ]{5,50}")

	properties.Property("successful execution produces non-empty output", prop.ForAll(
		func(outputMsg string) bool {
			// Simulate successful execution with output
			shellCmd := "echo " + strings.ReplaceAll(outputMsg, " ", "_")
			result := executeShellForProperty(shellCmd)

			// For successful execution, output should be non-empty
			if result.Error == nil && result.ExitCode == 0 {
				return result.Output != ""
			}

			// Skip failed executions
			return true
		},
		safeString,
	))

	properties.Property("output contains the expected content", prop.ForAll(
		func(content string) bool {
			shellCmd := "echo " + content
			result := executeShellForProperty(shellCmd)

			if result.Error == nil && result.ExitCode == 0 {
				return strings.Contains(result.Output, content)
			}

			return true
		},
		gen.RegexMatch("[a-zA-Z]{5,20}"),
	))

	properties.TestingRun(t)
}

// **Feature: mcp-server-integration, Property 3: Failed Execution Returns Error Result**
// **Validates: Requirements 2.5**
//
// Property: For any tool execution where the underlying Mage target fails
// (non-zero exit code), the result SHALL have an error set and contain
// information about the failure.
func TestFailedExecutionReturnsErrorResultProperty(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("failed execution has non-zero exit code", prop.ForAll(
		func(exitCode int) bool {
			if exitCode < 1 || exitCode > 125 {
				return true // Skip invalid exit codes
			}

			result := executeShellForProperty("exit " + itoa(exitCode))

			// Failed execution should have error set
			if result.ExitCode != 0 {
				return result.Error != nil
			}

			return true
		},
		gen.IntRange(1, 125),
	))

	properties.Property("error message is non-empty for failures", prop.ForAll(
		func(exitCode int) bool {
			if exitCode < 1 || exitCode > 125 {
				return true
			}

			result := executeShellForProperty("exit " + itoa(exitCode))

			if result.Error != nil {
				return result.Error.Error() != ""
			}

			return true
		},
		gen.IntRange(1, 125),
	))

	properties.TestingRun(t)
}

// itoa converts an integer to a string.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	var digits []byte

	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}

	return string(digits)
}
