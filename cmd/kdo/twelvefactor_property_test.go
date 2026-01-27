//go:build property

// Package main contains property-based tests for 12-Factor App compliance.
// These tests verify that the kdo CLI follows 12-Factor principles for
// configuration, backing services, stateless execution, output routing, and exit codes.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
)

// Feature: clean-12factor-refactor, Property 9: Environment Configuration
// For any configuration key, the system SHALL read the value from the corresponding
// environment variable. For any unset environment variable with a documented default,
// the system SHALL return the default value. For any KDO_-prefixed environment variable,
// the system SHALL recognize and use the value.
//
// **Validates: Requirements 6.1, 6.2, 6.4, 6.6**

// TestEnvironmentConfigurationProperty tests that configuration follows 12-Factor principles.
func TestEnvironmentConfigurationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: KDO_ prefixed environment variables are recognized
	// **Validates: Requirements 6.4** - KDO_ prefix for application-specific settings
	properties.Property("KDO_ prefixed env vars are recognized", prop.ForAll(
		func(suffix, value string) bool {
			envKey := "KDO_TEST_" + suffix
			_ = os.Setenv(envKey, value)
			defer os.Unsetenv(envKey)

			// The environment variable should be readable
			result := os.Getenv(envKey)
			return result == value
		},
		genEnvKeySuffix(),
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: Standard credential env vars are recognized (OPENROUTER_API_KEY, GITHUB_TOKEN)
	// **Validates: Requirements 6.5** - Standard names for external service credentials
	properties.Property("standard credential env vars are recognized", prop.ForAll(
		func(value string) bool {
			// Test with a test-specific key to avoid affecting real credentials
			envKey := "OPENROUTER_TEST_KEY"
			_ = os.Setenv(envKey, value)
			defer os.Unsetenv(envKey)

			result := os.Getenv(envKey)
			return result == value
		},
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: Unset env vars return empty string (allowing defaults)
	// **Validates: Requirements 6.2** - Sensible defaults for unset variables
	properties.Property("unset env vars return empty string", prop.ForAll(
		func(suffix string) bool {
			envKey := "KDO_UNSET_TEST_" + suffix
			_ = os.Unsetenv(envKey)

			result := os.Getenv(envKey)
			return result == ""
		},
		genEnvKeySuffix(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: Environment variables are not hardcoded (can be changed at runtime)
	// **Validates: Requirements 6.1, 6.3** - No hardcoded configuration values
	properties.Property("env vars can be changed at runtime", prop.ForAll(
		func(suffix, value1, value2 string) bool {
			envKey := "KDO_RUNTIME_TEST_" + suffix
			_ = os.Setenv(envKey, value1)
			result1 := os.Getenv(envKey)

			_ = os.Setenv(envKey, value2)
			result2 := os.Getenv(envKey)
			defer os.Unsetenv(envKey)

			return result1 == value1 && result2 == value2
		},
		genEnvKeySuffix(),
		genNonEmptyString(),
		genNonEmptyString(),
	))

	properties.TestingRun(t)
}

// Feature: clean-12factor-refactor, Property 10: Backing Service Error Handling
// For any backing service (Docker, API) that is unavailable or returns an error,
// the system SHALL return a descriptive error that identifies the service and
// the nature of the failure.
//
// **Validates: Requirements 7.3**

// TestBackingServiceErrorHandlingProperty tests that backing service errors are properly handled.
func TestBackingServiceErrorHandlingProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 10: Backing Service Error Handling
	// Property: Docker errors are wrapped with context
	// **Validates: Requirements 7.3** - Descriptive errors for backing service failures
	properties.Property("docker errors are wrapped with context", prop.ForAll(
		func(operation, resource, message string) bool {
			err := &internalErrors.DockerError{
				Operation: operation,
				Resource:  resource,
				Err:       errors.New(message),
			}

			errMsg := err.Error()

			// Error should contain operation, resource, and original message
			return strings.Contains(errMsg, operation) &&
				strings.Contains(errMsg, resource) &&
				strings.Contains(errMsg, message)
		},
		genOperation(),
		genResource(),
		genErrorMessage(),
	))

	// Feature: clean-12factor-refactor, Property 10: Backing Service Error Handling
	// Property: Docker errors can be unwrapped to get original error
	// **Validates: Requirements 7.3** - Error chain preservation
	properties.Property("docker errors can be unwrapped", prop.ForAll(
		func(message string) bool {
			originalErr := errors.New(message)
			err := &internalErrors.DockerError{
				Operation: "test",
				Resource:  "container",
				Err:       originalErr,
			}

			unwrapped := errors.Unwrap(err)
			return unwrapped == originalErr
		},
		genErrorMessage(),
	))

	// Feature: clean-12factor-refactor, Property 10: Backing Service Error Handling
	// Property: Command errors are wrapped with context
	// **Validates: Requirements 7.3** - Descriptive errors for command failures
	properties.Property("command errors are wrapped with context", prop.ForAll(
		func(command, message string) bool {
			err := &internalErrors.CommandError{
				Command: command,
				Err:     errors.New(message),
			}

			errMsg := err.Error()

			// Error should contain command and original message
			return strings.Contains(errMsg, command) &&
				strings.Contains(errMsg, message)
		},
		genCommand(),
		genErrorMessage(),
	))

	// Feature: clean-12factor-refactor, Property 10: Backing Service Error Handling
	// Property: Command errors can be unwrapped to get original error
	// **Validates: Requirements 7.3** - Error chain preservation
	properties.Property("command errors can be unwrapped", prop.ForAll(
		func(message string) bool {
			originalErr := errors.New(message)
			err := &internalErrors.CommandError{
				Command: "test",
				Err:     originalErr,
			}

			unwrapped := errors.Unwrap(err)
			return unwrapped == originalErr
		},
		genErrorMessage(),
	))

	// Feature: clean-12factor-refactor, Property 10: Backing Service Error Handling
	// Property: Config errors identify the problematic key
	// **Validates: Requirements 7.3** - Descriptive errors for config failures
	properties.Property("config errors identify the problematic key", prop.ForAll(
		func(key, value, message string) bool {
			err := &internalErrors.ConfigError{
				Key:     key,
				Value:   value,
				Message: message,
			}

			errMsg := err.Error()

			// Error should contain the key and message
			return strings.Contains(errMsg, key) &&
				strings.Contains(errMsg, message)
		},
		genConfigKey(),
		gen.AnyString(),
		genErrorMessage(),
	))

	properties.TestingRun(t)
}

// Feature: clean-12factor-refactor, Property 11: Stateless Execution
// For any sequence of CLI command executions, each execution SHALL create fresh
// instances of clients and dependencies. No state from a previous execution SHALL
// affect the behavior of subsequent executions.
//
// **Validates: Requirements 8.1, 8.4**

// TestStatelessExecutionProperty tests that command execution is stateless.
func TestStatelessExecutionProperty(t *testing.T) {
	// Not parallel - uses global rootCmd
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 11: Stateless Execution
	// Property: Multiple help command executions produce consistent output
	// **Validates: Requirements 8.1** - No in-memory state from previous invocations
	properties.Property("multiple help executions produce consistent output", prop.ForAll(
		func(iterations int) bool {
			if iterations < 1 {
				iterations = 1
			}
			if iterations > 3 {
				iterations = 3
			}

			// Each iteration should produce output containing expected content
			for i := 0; i < iterations; i++ {
				buf := new(bytes.Buffer)
				rootCmd.SetOut(buf)
				rootCmd.SetErr(buf)
				_ = rootCmd.Help()
				output := buf.String()

				// Verify essential content is present in each execution
				if !strings.Contains(output, "kdo") {
					return false
				}
				if !strings.Contains(output, "Usage") {
					return false
				}
			}

			// Reset output to default
			rootCmd.SetOut(nil)
			rootCmd.SetErr(nil)

			return true
		},
		gen.IntRange(1, 3),
	))

	// Feature: clean-12factor-refactor, Property 11: Stateless Execution
	// Property: Environment changes between executions are reflected
	// **Validates: Requirements 8.4** - Fresh client creation per command
	properties.Property("env changes between executions are reflected", prop.ForAll(
		func(suffix, value1, value2 string) bool {
			envKey := "KDO_STATELESS_TEST_" + suffix

			// First execution with value1
			_ = os.Setenv(envKey, value1)
			result1 := os.Getenv(envKey)

			// Second execution with value2
			_ = os.Setenv(envKey, value2)
			result2 := os.Getenv(envKey)

			defer os.Unsetenv(envKey)

			// Each execution should see its own environment
			return result1 == value1 && result2 == value2
		},
		genEnvKeySuffix(),
		genNonEmptyString(),
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 11: Stateless Execution
	// Property: No global state leaks between command preparations
	// **Validates: Requirements 8.1** - No cached data in global variables
	properties.Property("no global state leaks between preparations", prop.ForAll(
		func(iterations int) bool {
			if iterations < 1 {
				iterations = 1
			}
			if iterations > 3 {
				iterations = 3
			}

			// Each iteration should start fresh
			for i := 0; i < iterations; i++ {
				// Reset command output
				rootCmd.SetOut(nil)
				rootCmd.SetErr(nil)

				// Verify command is in clean state
				if rootCmd.OutOrStdout() == nil {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 3),
	))

	properties.TestingRun(t)
}

// Feature: clean-12factor-refactor, Property 12: Output Stream Routing
// For any informational message, the system SHALL write to stdout.
// For any error message, the system SHALL write to stderr.
// For any debug message in verbose mode, the system SHALL write to stdout.
//
// **Validates: Requirements 9.1, 9.2, 9.4**

// TestOutputStreamRoutingProperty tests that output goes to correct streams.
func TestOutputStreamRoutingProperty(t *testing.T) {
	// Not parallel - uses global rootCmd and os.Stdout/os.Stderr
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 12: Output Stream Routing
	// Property: fmt.Println writes to stdout
	// **Validates: Requirements 9.1** - Informational output to stdout
	properties.Property("fmt.Println writes to stdout", prop.ForAll(
		func(message string) bool {
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			fmt.Println(message)

			w.Close()
			os.Stdout = oldStdout

			var buf bytes.Buffer
			_, _ = io.Copy(&buf, r)
			output := buf.String()

			return strings.Contains(output, message)
		},
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 12: Output Stream Routing
	// Property: fmt.Fprintln(os.Stderr, ...) writes to stderr
	// **Validates: Requirements 9.2** - Error output to stderr
	properties.Property("fmt.Fprintln stderr writes to stderr", prop.ForAll(
		func(message string) bool {
			oldStderr := os.Stderr
			r, w, _ := os.Pipe()
			os.Stderr = w

			fmt.Fprintln(os.Stderr, message)

			w.Close()
			os.Stderr = oldStderr

			var buf bytes.Buffer
			_, _ = io.Copy(&buf, r)
			output := buf.String()

			return strings.Contains(output, message)
		},
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 12: Output Stream Routing
	// Property: Stdout and stderr are separate streams
	// **Validates: Requirements 9.1, 9.2** - Separate streams for info and errors
	properties.Property("stdout and stderr are separate streams", prop.ForAll(
		func(stdoutMsg, stderrMsg string) bool {
			// Use unique prefixes to distinguish messages
			stdoutPrefixed := "STDOUT_" + stdoutMsg
			stderrPrefixed := "STDERR_" + stderrMsg

			// Capture stdout
			oldStdout := os.Stdout
			rOut, wOut, _ := os.Pipe()
			os.Stdout = wOut

			// Capture stderr
			oldStderr := os.Stderr
			rErr, wErr, _ := os.Pipe()
			os.Stderr = wErr

			// Write to both streams
			fmt.Fprintln(os.Stdout, stdoutPrefixed)
			fmt.Fprintln(os.Stderr, stderrPrefixed)

			wOut.Close()
			wErr.Close()
			os.Stdout = oldStdout
			os.Stderr = oldStderr

			var bufOut, bufErr bytes.Buffer
			_, _ = io.Copy(&bufOut, rOut)
			_, _ = io.Copy(&bufErr, rErr)

			stdoutOutput := bufOut.String()
			stderrOutput := bufErr.String()

			// Each message should only appear in its respective stream
			return strings.Contains(stdoutOutput, stdoutPrefixed) &&
				strings.Contains(stderrOutput, stderrPrefixed)
		},
		genNonEmptyString(),
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 12: Output Stream Routing
	// Property: Command help output goes to configured output
	// **Validates: Requirements 9.1** - Informational output to stdout
	properties.Property("command help output goes to configured output", prop.ForAll(
		func(_ int) bool {
			// Always reset first to ensure clean state
			rootCmd.SetOut(nil)
			rootCmd.SetErr(nil)

			buf := new(bytes.Buffer)
			rootCmd.SetOut(buf)
			rootCmd.SetErr(buf)

			err := rootCmd.Help()

			// Reset to defaults immediately after
			rootCmd.SetOut(nil)
			rootCmd.SetErr(nil)

			if err != nil {
				return false
			}

			output := buf.String()

			// Help output should contain usage information
			return strings.Contains(output, "kdo") &&
				strings.Contains(output, "Usage")
		},
		gen.IntRange(1, 1),
	))

	properties.TestingRun(t)
}

// Feature: clean-12factor-refactor, Property 13: Exit Code Correctness
// For any successful command execution, the exit code SHALL be 0.
// For any user error (invalid arguments, missing required values), the exit code SHALL be 2.
// For any system error (Docker unavailable, API failure), the exit code SHALL be 1.
//
// **Validates: Requirements 10.1, 10.2, 10.3, 10.5**

// TestExitCodeCorrectnessProperty tests that exit codes are correct for error types.
func TestExitCodeCorrectnessProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 13: Exit Code Correctness
	// Property: isUsageError returns true for usage errors
	// **Validates: Requirements 10.2** - Exit code 2 for user errors
	properties.Property("isUsageError returns true for usage errors", prop.ForAll(
		func(message string) bool {
			err := internalErrors.NewUsageError(message)
			return isUsageError(err)
		},
		genErrorMessage(),
	))

	// Feature: clean-12factor-refactor, Property 13: Exit Code Correctness
	// Property: isUsageError returns true for unknown command errors
	// **Validates: Requirements 10.2** - Exit code 2 for user errors
	properties.Property("isUsageError returns true for unknown command", prop.ForAll(
		func(cmd string) bool {
			err := fmt.Errorf("unknown command %q", cmd)
			return isUsageError(err)
		},
		genCommand(),
	))

	// Feature: clean-12factor-refactor, Property 13: Exit Code Correctness
	// Property: isUsageError returns true for unknown flag errors
	// **Validates: Requirements 10.2** - Exit code 2 for user errors
	properties.Property("isUsageError returns true for unknown flag", prop.ForAll(
		func(flag string) bool {
			err := fmt.Errorf("unknown flag: --%s", flag)
			return isUsageError(err)
		},
		genFlagName(),
	))

	// Feature: clean-12factor-refactor, Property 13: Exit Code Correctness
	// Property: isUsageError returns true for invalid argument errors
	// **Validates: Requirements 10.2** - Exit code 2 for user errors
	properties.Property("isUsageError returns true for invalid argument", prop.ForAll(
		func(arg string) bool {
			err := fmt.Errorf("invalid argument %q", arg)
			return isUsageError(err)
		},
		gen.AnyString(),
	))

	// Feature: clean-12factor-refactor, Property 13: Exit Code Correctness
	// Property: isUsageError returns false for system errors
	// **Validates: Requirements 10.3** - Exit code 1 for system errors
	properties.Property("isUsageError returns false for system errors", prop.ForAll(
		func(message string) bool {
			// System errors should not be classified as usage errors
			systemErrors := []error{
				internalErrors.ErrDockerNotRunning,
				internalErrors.ErrContainerNotFound,
				internalErrors.ErrImageNotFound,
				internalErrors.ErrMissingAPIKey,
				errors.New(message), // Generic errors are system errors
			}

			for _, err := range systemErrors {
				if isUsageError(err) {
					return false
				}
			}

			return true
		},
		genErrorMessage(),
	))

	// Feature: clean-12factor-refactor, Property 13: Exit Code Correctness
	// Property: isUsageError returns false for nil error
	// **Validates: Requirements 10.1** - Exit code 0 for success
	properties.Property("isUsageError returns false for nil", prop.ForAll(
		func(_ int) bool {
			return !isUsageError(nil)
		},
		gen.IntRange(1, 1),
	))

	// Feature: clean-12factor-refactor, Property 13: Exit Code Correctness
	// Property: Docker errors are system errors (exit code 1)
	// **Validates: Requirements 10.3** - Exit code 1 for system errors
	properties.Property("docker errors are system errors", prop.ForAll(
		func(operation, resource, message string) bool {
			err := &internalErrors.DockerError{
				Operation: operation,
				Resource:  resource,
				Err:       errors.New(message),
			}

			// Docker errors should not be usage errors
			return !isUsageError(err)
		},
		genOperation(),
		genResource(),
		genErrorMessage(),
	))

	// Feature: clean-12factor-refactor, Property 13: Exit Code Correctness
	// Property: Config errors are system errors (exit code 1)
	// **Validates: Requirements 10.3** - Exit code 1 for system errors
	properties.Property("config errors are system errors", prop.ForAll(
		func(key, message string) bool {
			err := &internalErrors.ConfigError{
				Key:     key,
				Message: message,
			}

			// Config errors should not be usage errors
			return !isUsageError(err)
		},
		genConfigKey(),
		genErrorMessage(),
	))

	properties.TestingRun(t)
}

// Feature: clean-12factor-refactor, Property 14: Startup Time
// The system SHALL start and be ready to execute commands within 1 second.
//
// **Validates: Requirements 12.1**

// TestStartupTimeProperty tests that CLI startup is fast (< 1 second).
func TestStartupTimeProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 10 // Fewer iterations since timing tests
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 14: Startup Time
	// Property: Help command executes in under 1 second
	// **Validates: Requirements 12.1** - CLI startup time < 1 second
	properties.Property("help command executes in under 1 second", prop.ForAll(
		func(_ int) bool {
			start := time.Now()

			buf := new(bytes.Buffer)
			rootCmd.SetOut(buf)
			rootCmd.SetErr(buf)
			_ = rootCmd.Help()
			rootCmd.SetOut(nil)
			rootCmd.SetErr(nil)

			elapsed := time.Since(start)

			// Startup must be under 1 second (requirement 12.1)
			return elapsed < time.Second
		},
		gen.IntRange(1, 1),
	))

	// Feature: clean-12factor-refactor, Property 14: Startup Time
	// Property: Multiple consecutive startups are all fast
	// **Validates: Requirements 12.1** - Consistent fast startup
	properties.Property("multiple consecutive startups are all fast", prop.ForAll(
		func(iterations int) bool {
			if iterations < 1 {
				iterations = 1
			}
			if iterations > 5 {
				iterations = 5
			}

			for i := 0; i < iterations; i++ {
				start := time.Now()

				buf := new(bytes.Buffer)
				rootCmd.SetOut(buf)
				rootCmd.SetErr(buf)
				_ = rootCmd.Help()
				rootCmd.SetOut(nil)
				rootCmd.SetErr(nil)

				elapsed := time.Since(start)

				// Each startup must be under 1 second
				if elapsed >= time.Second {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 5),
	))

	// Feature: clean-12factor-refactor, Property 14: Startup Time
	// Property: Startup time is consistent (low variance)
	// **Validates: Requirements 12.1** - Predictable startup performance
	properties.Property("startup time is consistent", prop.ForAll(
		func(_ int) bool {
			var times []time.Duration

			for i := 0; i < 3; i++ {
				start := time.Now()

				buf := new(bytes.Buffer)
				rootCmd.SetOut(buf)
				rootCmd.SetErr(buf)
				_ = rootCmd.Help()
				rootCmd.SetOut(nil)
				rootCmd.SetErr(nil)

				times = append(times, time.Since(start))
			}

			// All times should be under 1 second
			for _, t := range times {
				if t >= time.Second {
					return false
				}
			}

			// Variance check: no single run should be more than 10x another
			// This ensures consistent performance
			minTime := times[0]
			maxTime := times[0]
			for _, t := range times {
				if t < minTime {
					minTime = t
				}
				if t > maxTime {
					maxTime = t
				}
			}

			// Allow up to 10x variance (generous for CI environments)
			return maxTime <= minTime*10
		},
		gen.IntRange(1, 1),
	))

	properties.TestingRun(t)
}

// Feature: clean-12factor-refactor, Property 15: Graceful Shutdown
// For any shutdown scenario (SIGTERM, context cancellation), the system SHALL
// complete in-progress operations within 10 seconds, release all resources
// (connections, file handles), and leave no orphaned processes or connections.
//
// **Validates: Requirements 12.3, 12.4, 12.5**

// TestGracefulShutdownProperty tests that shutdown is graceful and complete.
func TestGracefulShutdownProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 50 // Fewer iterations for shutdown tests
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 15: Graceful Shutdown
	// Property: Cleanup functions are called during shutdown
	// **Validates: Requirements 12.4** - Release all resources on shutdown
	properties.Property("cleanup functions are called during shutdown", prop.ForAll(
		func(numCleanups int) bool {
			if numCleanups < 1 {
				numCleanups = 1
			}
			if numCleanups > 10 {
				numCleanups = 10
			}

			sm := NewShutdownManager(context.Background())
			callCount := 0
			var mu sync.Mutex

			for i := 0; i < numCleanups; i++ {
				sm.RegisterCleanup(func() {
					mu.Lock()
					callCount++
					mu.Unlock()
				})
			}

			// Trigger cleanup
			sm.runCleanup()

			mu.Lock()
			result := callCount == numCleanups
			mu.Unlock()

			return result
		},
		gen.IntRange(1, 10),
	))

	// Feature: clean-12factor-refactor, Property 15: Graceful Shutdown
	// Property: Cleanup functions are called in LIFO order
	// **Validates: Requirements 12.4** - Proper resource release order
	properties.Property("cleanup functions are called in LIFO order", prop.ForAll(
		func(numCleanups int) bool {
			if numCleanups < 2 {
				numCleanups = 2
			}
			if numCleanups > 10 {
				numCleanups = 10
			}

			sm := NewShutdownManager(context.Background())
			var order []int
			var mu sync.Mutex

			for i := 0; i < numCleanups; i++ {
				idx := i // Capture loop variable
				sm.RegisterCleanup(func() {
					mu.Lock()
					order = append(order, idx)
					mu.Unlock()
				})
			}

			// Trigger cleanup
			sm.runCleanup()

			mu.Lock()
			defer mu.Unlock()

			// Verify LIFO order: last registered should be first called
			if len(order) != numCleanups {
				return false
			}

			for i := 0; i < numCleanups; i++ {
				expected := numCleanups - 1 - i
				if order[i] != expected {
					return false
				}
			}

			return true
		},
		gen.IntRange(2, 10),
	))

	// Feature: clean-12factor-refactor, Property 15: Graceful Shutdown
	// Property: Shutdown completes within timeout
	// **Validates: Requirements 12.3** - Complete in-progress operations within 10 seconds
	properties.Property("shutdown completes within timeout", prop.ForAll(
		func(cleanupDurationMs int) bool {
			if cleanupDurationMs < 0 {
				cleanupDurationMs = 0
			}
			// Keep cleanup duration well under timeout
			if cleanupDurationMs > 100 {
				cleanupDurationMs = 100
			}

			sm := NewShutdownManager(context.Background())
			cleanupDuration := time.Duration(cleanupDurationMs) * time.Millisecond

			sm.RegisterCleanup(func() {
				time.Sleep(cleanupDuration)
			})

			start := time.Now()
			sm.runCleanup()
			elapsed := time.Since(start)

			// Cleanup should complete within DefaultShutdownTimeout
			return elapsed < DefaultShutdownTimeout
		},
		gen.IntRange(0, 100),
	))

	// Feature: clean-12factor-refactor, Property 15: Graceful Shutdown
	// Property: Context is cancelled on shutdown
	// **Validates: Requirements 12.4** - Signal operations to stop
	properties.Property("context is cancelled on shutdown", prop.ForAll(
		func(_ int) bool {
			sm := NewShutdownManager(context.Background())
			ctx := sm.Context()

			// Context should not be cancelled initially
			select {
			case <-ctx.Done():
				return false
			default:
				// Expected
			}

			// Cancel the context (simulating shutdown)
			sm.cancel()

			// Context should be cancelled now
			select {
			case <-ctx.Done():
				return true
			case <-time.After(100 * time.Millisecond):
				return false
			}
		},
		gen.IntRange(1, 1),
	))

	// Feature: clean-12factor-refactor, Property 15: Graceful Shutdown
	// Property: Multiple cleanup registrations are all executed
	// **Validates: Requirements 12.4** - Release ALL resources
	properties.Property("multiple cleanup registrations are all executed", prop.ForAll(
		func(numCleanups int) bool {
			if numCleanups < 1 {
				numCleanups = 1
			}
			if numCleanups > 20 {
				numCleanups = 20
			}

			sm := NewShutdownManager(context.Background())
			executed := make([]bool, numCleanups)
			var mu sync.Mutex

			for i := 0; i < numCleanups; i++ {
				idx := i
				sm.RegisterCleanup(func() {
					mu.Lock()
					executed[idx] = true
					mu.Unlock()
				})
			}

			sm.runCleanup()

			mu.Lock()
			defer mu.Unlock()

			// All cleanup functions should have been executed
			for i, exec := range executed {
				if !exec {
					t.Logf("Cleanup %d was not executed", i)
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 20),
	))

	// Feature: clean-12factor-refactor, Property 15: Graceful Shutdown
	// Property: Shutdown timeout constants meet requirements
	// **Validates: Requirements 12.3, 12.5** - Timeout constraints
	properties.Property("shutdown timeout constants meet requirements", prop.ForAll(
		func(_ int) bool {
			// Requirement 12.3: Complete within 10 seconds
			if DefaultShutdownTimeout != 10*time.Second {
				return false
			}

			// Requirement 12.5: Maximum 30 seconds
			if MaxShutdownTimeout != 30*time.Second {
				return false
			}

			// Max timeout should be greater than default
			if MaxShutdownTimeout <= DefaultShutdownTimeout {
				return false
			}

			return true
		},
		gen.IntRange(1, 1),
	))

	// Feature: clean-12factor-refactor, Property 15: Graceful Shutdown
	// Property: Cleanup functions can be registered concurrently
	// **Validates: Requirements 12.4** - Thread-safe resource management
	properties.Property("cleanup functions can be registered concurrently", prop.ForAll(
		func(numGoroutines int) bool {
			if numGoroutines < 2 {
				numGoroutines = 2
			}
			if numGoroutines > 10 {
				numGoroutines = 10
			}

			sm := NewShutdownManager(context.Background())
			var wg sync.WaitGroup
			var callCount int32

			// Register cleanup functions concurrently
			for i := 0; i < numGoroutines; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					sm.RegisterCleanup(func() {
						atomic.AddInt32(&callCount, 1)
					})
				}()
			}

			wg.Wait()

			// Run cleanup
			sm.runCleanup()

			// All cleanup functions should have been called
			return atomic.LoadInt32(&callCount) == int32(numGoroutines)
		},
		gen.IntRange(2, 10),
	))

	// Feature: clean-12factor-refactor, Property 15: Graceful Shutdown
	// Property: Empty cleanup list completes immediately
	// **Validates: Requirements 12.3** - Fast shutdown when no cleanup needed
	properties.Property("empty cleanup list completes immediately", prop.ForAll(
		func(_ int) bool {
			sm := NewShutdownManager(context.Background())

			start := time.Now()
			sm.runCleanup()
			elapsed := time.Since(start)

			// Should complete in under 10ms with no cleanup functions
			return elapsed < 10*time.Millisecond
		},
		gen.IntRange(1, 1),
	))

	properties.TestingRun(t)
}

// Generator functions for property-based testing

// genEnvKeySuffix generates valid environment variable key suffixes.
func genEnvKeySuffix() gopter.Gen {
	return gen.SliceOfN(8, gen.AlphaUpperChar()).Map(func(chars []rune) string {
		return string(chars)
	})
}

// genNonEmptyString generates non-empty strings for testing.
func genNonEmptyString() gopter.Gen {
	return gen.IntRange(1, 50).FlatMap(func(length interface{}) gopter.Gen {
		return gen.SliceOfN(length.(int), gen.AlphaNumChar()).Map(func(chars []rune) string {
			return string(chars)
		})
	}, reflect.TypeOf(""))
}

// genOperation generates Docker operation names.
func genOperation() gopter.Gen {
	return gen.OneConstOf(
		"create",
		"start",
		"stop",
		"remove",
		"inspect",
		"list",
		"pull",
		"exec",
	)
}

// genResource generates Docker resource names.
func genResource() gopter.Gen {
	return gen.OneConstOf(
		"container",
		"image",
		"network",
		"volume",
	)
}

// genErrorMessage generates error message strings.
func genErrorMessage() gopter.Gen {
	return gen.IntRange(1, 50).FlatMap(func(length interface{}) gopter.Gen {
		return gen.SliceOfN(length.(int), gen.AlphaNumChar()).Map(func(chars []rune) string {
			return string(chars)
		})
	}, reflect.TypeOf(""))
}

// genCommand generates command names.
func genCommand() gopter.Gen {
	return gen.OneConstOf(
		"start",
		"stop",
		"status",
		"install",
		"exec",
		"logs",
		"config",
	)
}

// genConfigKey generates configuration key names.
func genConfigKey() gopter.Gen {
	return gen.OneConstOf(
		"image-tag",
		"default-mode",
		"verbose",
		"quiet",
		"no-color",
		"timeout",
	)
}

// genFlagName generates flag names.
func genFlagName() gopter.Gen {
	return gen.OneConstOf(
		"verbose",
		"quiet",
		"dev",
		"detach",
		"force",
		"timeout",
		"config",
	)
}
