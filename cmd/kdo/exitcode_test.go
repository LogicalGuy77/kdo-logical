package main

import (
	"errors"
	"testing"

	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
)

// TestIsUsageError verifies that usage errors are correctly identified.
// This ensures exit code 2 is returned for user errors per 12-Factor principles.
func TestIsUsageError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		// Nil error
		{
			name:     "nil error returns false",
			err:      nil,
			expected: false,
		},

		// UsageError type
		{
			name:     "UsageError type returns true",
			err:      internalErrors.NewUsageError("invalid argument"),
			expected: true,
		},

		// Cobra usage error patterns
		{
			name:     "unknown command returns true",
			err:      errors.New("unknown command \"foo\" for \"kdo\""),
			expected: true,
		},
		{
			name:     "unknown flag returns true",
			err:      errors.New("unknown flag: --invalid"),
			expected: true,
		},
		{
			name:     "unknown shorthand returns true",
			err:      errors.New("unknown shorthand flag: 'x' in -x"),
			expected: true,
		},
		{
			name:     "accepts error returns true",
			err:      errors.New("accepts 1 arg(s), received 0"),
			expected: true,
		},
		{
			name:     "requires error returns true",
			err:      errors.New("requires at least 1 arg(s), only received 0"),
			expected: true,
		},
		{
			name:     "invalid argument returns true",
			err:      errors.New("invalid argument \"foo\" for \"--count\""),
			expected: true,
		},
		{
			name:     "flag needs returns true",
			err:      errors.New("flag needs an argument: --name"),
			expected: true,
		},

		// System errors (should return false)
		{
			name:     "docker not running returns false",
			err:      internalErrors.ErrDockerNotRunning,
			expected: false,
		},
		{
			name:     "container not found returns false",
			err:      internalErrors.ErrContainerNotFound,
			expected: false,
		},
		{
			name:     "image not found returns false",
			err:      internalErrors.ErrImageNotFound,
			expected: false,
		},
		{
			name:     "missing API key returns false",
			err:      internalErrors.ErrMissingAPIKey,
			expected: false,
		},
		{
			name:     "generic error returns false",
			err:      errors.New("something went wrong"),
			expected: false,
		},
		{
			name:     "wrapped system error returns false",
			err:      errors.New("failed to start container: connection refused"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isUsageError(tt.err)
			if result != tt.expected {
				t.Errorf("isUsageError(%v) = %v, want %v", tt.err, result, tt.expected)
			}
		})
	}
}

// TestExitCodeDocumentation verifies that exit codes are documented correctly.
// Exit codes:
//   - 0: Success
//   - 1: System error (Docker not running, API failure, I/O error)
//   - 2: User error (invalid arguments, unknown command, missing required flags)
func TestExitCodeDocumentation(t *testing.T) {
	// This test serves as documentation and ensures the exit code constants
	// are used consistently throughout the codebase.

	t.Run("exit code 0 means success", func(t *testing.T) {
		// When rootCmd.Execute() returns nil, the process exits with code 0
		// This is the implicit behavior of Go's main function
	})

	t.Run("exit code 1 means system error", func(t *testing.T) {
		// System errors include:
		// - Docker daemon not running
		// - Container not found
		// - Image not found
		// - API failures
		// - I/O errors
		systemErrors := []error{
			internalErrors.ErrDockerNotRunning,
			internalErrors.ErrContainerNotFound,
			internalErrors.ErrContainerNotRunning,
			internalErrors.ErrImageNotFound,
			internalErrors.ErrMissingAPIKey,
		}

		for _, err := range systemErrors {
			if isUsageError(err) {
				t.Errorf("system error %v should not be classified as usage error", err)
			}
		}
	})

	t.Run("exit code 2 means user error", func(t *testing.T) {
		// User errors include:
		// - Unknown command
		// - Unknown flag
		// - Invalid argument
		// - Missing required arguments
		userErrors := []error{
			errors.New("unknown command \"foo\""),
			errors.New("unknown flag: --invalid"),
			errors.New("invalid argument \"bar\""),
			errors.New("requires at least 1 arg(s)"),
			internalErrors.NewUsageError("custom usage error"),
		}

		for _, err := range userErrors {
			if !isUsageError(err) {
				t.Errorf("user error %v should be classified as usage error", err)
			}
		}
	})
}
