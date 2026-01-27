// Package config provides configuration adapter implementations for the ConfigProvider port.
// This file contains environment variable helpers that follow 12-Factor App principles.
package config

import (
	"fmt"
	"os"
)

// EnvError represents an environment configuration error.
// It provides context about which variable failed and why.
type EnvError struct {
	Variable string
	Message  string
}

// Error implements the error interface.
func (e *EnvError) Error() string {
	return fmt.Sprintf("environment error: %s %s", e.Variable, e.Message)
}

// GetEnvWithDefault returns the value of an environment variable,
// or the provided default if the variable is not set.
// This follows 12-Factor App principle III: Store config in the environment.
//
// Example:
//
//	model := GetEnvWithDefault("OPENROUTER_MODEL", "anthropic/claude-sonnet-4")
func GetEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// RequireEnv returns the value of a required environment variable.
// If the variable is not set, it returns an EnvError with a descriptive message.
// This implements fail-fast behavior per 12-Factor App principles.
//
// Example:
//
//	apiKey, err := RequireEnv("OPENROUTER_API_KEY")
//	if err != nil {
//	    return fmt.Errorf("configuration error: %w", err)
//	}
func RequireEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", &EnvError{
			Variable: key,
			Message:  "is required but not set",
		}
	}
	return value, nil
}

// MustEnv returns the value of a required environment variable.
// If the variable is not set, it panics with a descriptive message.
// Use this only during application initialization where recovery is not possible.
//
// Example:
//
//	apiKey := MustEnv("OPENROUTER_API_KEY") // panics if not set
func MustEnv(key string) string {
	value, err := RequireEnv(key)
	if err != nil {
		panic(err)
	}
	return value
}

// IsEnvSet returns true if the environment variable is set (even if empty).
// This distinguishes between an unset variable and one explicitly set to empty.
func IsEnvSet(key string) bool {
	_, exists := os.LookupEnv(key)
	return exists
}

// GetEnvOrEmpty returns the value of an environment variable,
// or an empty string if not set. This is a convenience wrapper around os.Getenv.
func GetEnvOrEmpty(key string) string {
	return os.Getenv(key)
}
