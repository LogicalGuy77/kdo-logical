//go:build property

// Package config provides configuration adapter implementations for the ConfigProvider port.
// This file contains property-based tests for environment configuration helpers.
package config

import (
	"os"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: clean-12factor-refactor, Property 9: Environment Configuration
// For any configuration key, the system SHALL read the value from the corresponding
// environment variable. For any unset environment variable with a documented default,
// the system SHALL return the default value.
//
// **Validates: Requirements 6.1, 6.2, 6.4**

// TestGetEnvWithDefaultProperty tests that GetEnvWithDefault follows 12-Factor principles.
func TestGetEnvWithDefaultProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: GetEnvWithDefault returns default when env var is not set
	// **Validates: Requirements 6.2** - Sensible defaults provided for optional configuration
	properties.Property("returns default when env var is not set", prop.ForAll(
		func(key, defaultValue string) bool {
			// Ensure the variable is not set
			envKey := "KDO_PROP_TEST_" + key
			_ = os.Unsetenv(envKey)

			result := GetEnvWithDefault(envKey, defaultValue)
			return result == defaultValue
		},
		genEnvKeyPart(),
		gen.AnyString(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: GetEnvWithDefault returns env value when set
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("returns env value when set", prop.ForAll(
		func(key, envValue, defaultValue string) bool {
			envKey := "KDO_PROP_TEST_" + key
			_ = os.Setenv(envKey, envValue)
			defer os.Unsetenv(envKey)

			result := GetEnvWithDefault(envKey, defaultValue)
			return result == envValue
		},
		genEnvKeyPart(),
		genNonEmptyString(),
		gen.AnyString(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: GetEnvWithDefault returns default when env var is empty
	// **Validates: Requirements 6.2** - Sensible defaults provided for optional configuration
	properties.Property("returns default when env var is empty", prop.ForAll(
		func(key, defaultValue string) bool {
			envKey := "KDO_PROP_TEST_" + key
			_ = os.Setenv(envKey, "")
			defer os.Unsetenv(envKey)

			result := GetEnvWithDefault(envKey, defaultValue)
			return result == defaultValue
		},
		genEnvKeyPart(),
		gen.AnyString(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: GetEnvWithDefault is idempotent - same input produces same output
	// **Validates: Requirements 6.4** - No hardcoded configuration values in source code
	properties.Property("is idempotent for same inputs", prop.ForAll(
		func(key, envValue, defaultValue string) bool {
			envKey := "KDO_PROP_TEST_" + key
			_ = os.Setenv(envKey, envValue)
			defer os.Unsetenv(envKey)

			result1 := GetEnvWithDefault(envKey, defaultValue)
			result2 := GetEnvWithDefault(envKey, defaultValue)
			return result1 == result2
		},
		genEnvKeyPart(),
		gen.AnyString(),
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// TestRequireEnvProperty tests that RequireEnv follows 12-Factor fail-fast principles.
func TestRequireEnvProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: RequireEnv returns error for unset required variables
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("returns error for unset required variables", prop.ForAll(
		func(key string) bool {
			envKey := "KDO_PROP_TEST_REQ_" + key
			_ = os.Unsetenv(envKey)

			_, err := RequireEnv(envKey)
			if err == nil {
				return false
			}

			// Verify error is EnvError type
			envErr, ok := err.(*EnvError)
			if !ok {
				return false
			}

			// Verify error contains the variable name
			return envErr.Variable == envKey
		},
		genEnvKeyPart(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: RequireEnv returns value for set required variables
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("returns value for set required variables", prop.ForAll(
		func(key, value string) bool {
			envKey := "KDO_PROP_TEST_REQ_" + key
			_ = os.Setenv(envKey, value)
			defer os.Unsetenv(envKey)

			result, err := RequireEnv(envKey)
			if err != nil {
				return false
			}

			return result == value
		},
		genEnvKeyPart(),
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: RequireEnv returns error for empty required variables
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("returns error for empty required variables", prop.ForAll(
		func(key string) bool {
			envKey := "KDO_PROP_TEST_REQ_" + key
			_ = os.Setenv(envKey, "")
			defer os.Unsetenv(envKey)

			_, err := RequireEnv(envKey)
			if err == nil {
				return false
			}

			// Verify error is EnvError type
			envErr, ok := err.(*EnvError)
			if !ok {
				return false
			}

			// Verify error contains the variable name
			return envErr.Variable == envKey
		},
		genEnvKeyPart(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: RequireEnv error message contains variable name
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("error message contains variable name", prop.ForAll(
		func(key string) bool {
			envKey := "KDO_PROP_TEST_REQ_" + key
			_ = os.Unsetenv(envKey)

			_, err := RequireEnv(envKey)
			if err == nil {
				return false
			}

			// Error message should contain the variable name
			errMsg := err.Error()
			return len(errMsg) > 0 && contains(errMsg, envKey)
		},
		genEnvKeyPart(),
	))

	properties.TestingRun(t)
}

// TestIsEnvSetProperty tests that IsEnvSet correctly distinguishes set vs unset variables.
func TestIsEnvSetProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: IsEnvSet returns false for unset variables
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("returns false for unset variables", prop.ForAll(
		func(key string) bool {
			envKey := "KDO_PROP_TEST_ISSET_" + key
			_ = os.Unsetenv(envKey)

			return !IsEnvSet(envKey)
		},
		genEnvKeyPart(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: IsEnvSet returns true for set variables (even if empty)
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("returns true for set variables", prop.ForAll(
		func(key, value string) bool {
			envKey := "KDO_PROP_TEST_ISSET_" + key
			_ = os.Setenv(envKey, value)
			defer os.Unsetenv(envKey)

			return IsEnvSet(envKey)
		},
		genEnvKeyPart(),
		gen.AnyString(), // Can be empty - IsEnvSet should still return true
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: IsEnvSet distinguishes empty from unset
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("distinguishes empty from unset", prop.ForAll(
		func(key string) bool {
			envKey := "KDO_PROP_TEST_ISSET_" + key

			// First, ensure it's unset
			_ = os.Unsetenv(envKey)
			unsetResult := IsEnvSet(envKey)

			// Then set to empty
			_ = os.Setenv(envKey, "")
			defer os.Unsetenv(envKey)
			emptyResult := IsEnvSet(envKey)

			// Unset should be false, empty should be true
			return !unsetResult && emptyResult
		},
		genEnvKeyPart(),
	))

	properties.TestingRun(t)
}

// TestGetEnvOrEmptyProperty tests that GetEnvOrEmpty returns empty for unset variables.
func TestGetEnvOrEmptyProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: GetEnvOrEmpty returns empty string for unset variables
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("returns empty string for unset variables", prop.ForAll(
		func(key string) bool {
			envKey := "KDO_PROP_TEST_EMPTY_" + key
			_ = os.Unsetenv(envKey)

			return GetEnvOrEmpty(envKey) == ""
		},
		genEnvKeyPart(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: GetEnvOrEmpty returns value for set variables
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("returns value for set variables", prop.ForAll(
		func(key, value string) bool {
			envKey := "KDO_PROP_TEST_EMPTY_" + key
			_ = os.Setenv(envKey, value)
			defer os.Unsetenv(envKey)

			return GetEnvOrEmpty(envKey) == value
		},
		genEnvKeyPart(),
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

// TestEnvErrorProperty tests that EnvError provides proper error information.
func TestEnvErrorProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: EnvError.Error() contains variable name
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("error message contains variable name", prop.ForAll(
		func(variable, message string) bool {
			err := &EnvError{
				Variable: variable,
				Message:  message,
			}

			errMsg := err.Error()
			return contains(errMsg, variable)
		},
		genEnvKeyPart(),
		gen.AnyString(),
	))

	// Feature: clean-12factor-refactor, Property 9: Environment Configuration
	// Property: EnvError.Error() contains message
	// **Validates: Requirements 6.1** - All configuration values read from environment variables
	properties.Property("error message contains message", prop.ForAll(
		func(variable, message string) bool {
			err := &EnvError{
				Variable: variable,
				Message:  message,
			}

			errMsg := err.Error()
			return contains(errMsg, message)
		},
		genEnvKeyPart(),
		genNonEmptyString(),
	))

	properties.TestingRun(t)
}

// Generator functions for property-based testing

// genEnvKeyPart generates valid environment variable key parts.
// Environment variable names should be alphanumeric with underscores.
func genEnvKeyPart() gopter.Gen {
	return gen.SliceOfN(8, gen.AlphaUpperChar()).Map(func(chars []rune) string {
		return string(chars)
	})
}

// genNonEmptyString generates non-empty strings for testing.
func genNonEmptyString() gopter.Gen {
	return gen.AnyString().SuchThat(func(s string) bool {
		return s != ""
	})
}

// contains checks if a string contains a substring.
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return len(substr) == 0
}
