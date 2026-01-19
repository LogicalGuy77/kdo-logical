package errors

import (
	"errors"
	"fmt"
)

// Sentinel errors.
var (
	ErrDockerNotRunning    = errors.New("docker daemon not running")
	ErrContainerNotFound   = errors.New("container not found")
	ErrContainerNotRunning = errors.New("container not running")
	ErrImageNotFound       = errors.New("image not found")
	ErrMissingAPIKey       = errors.New("OPENROUTER_API_KEY not set")
	ErrInvalidConfig       = errors.New("invalid configuration")
	ErrContainerExists     = errors.New("container already exists")
)

// CommandError wraps errors with command context.
type CommandError struct {
	Command string
	Err     error
}

func (e *CommandError) Error() string {
	return fmt.Sprintf("%s: %v", e.Command, e.Err)
}

func (e *CommandError) Unwrap() error {
	return e.Err
}

// DockerError wraps Docker API errors.
type DockerError struct {
	Operation string
	Resource  string
	Err       error
}

func (e *DockerError) Error() string {
	return fmt.Sprintf("docker %s %s: %v", e.Operation, e.Resource, e.Err)
}

func (e *DockerError) Unwrap() error {
	return e.Err
}

// ConfigError represents configuration errors.
type ConfigError struct {
	Key     string
	Value   string
	Message string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("config error for '%s': %s", e.Key, e.Message)
}

// UsageError marks errors caused by invalid CLI usage.
type UsageError struct {
	Message string
}

func (e *UsageError) Error() string {
	return e.Message
}

// NewUsageError constructs a UsageError.
func NewUsageError(message string) error {
	return &UsageError{Message: message}
}
