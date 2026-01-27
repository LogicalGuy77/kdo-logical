// Package cli provides CLI adapter implementations for command handlers.
// CLI handlers are thin translation layers that delegate to use cases,
// following CLEAN architecture principles.
package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/actualyze-ai/kdo/internal/entities"
)

// ErrorTranslator translates domain errors to user-friendly CLI messages.
// This follows CLEAN architecture by keeping error translation in the adapter layer.
type ErrorTranslator struct{}

// NewErrorTranslator creates a new ErrorTranslator.
func NewErrorTranslator() *ErrorTranslator {
	return &ErrorTranslator{}
}

// Translate converts a domain error to a user-friendly message.
// Returns the original error message if no specific translation is available.
func (t *ErrorTranslator) Translate(err error) string {
	if err == nil {
		return ""
	}

	if msg := t.translateDomainError(err); msg != "" {
		return msg
	}

	if msg := t.translateStorageError(err); msg != "" {
		return msg
	}

	return t.translateGenericError(err)
}

// translateDomainError handles domain-specific error types.
func (t *ErrorTranslator) translateDomainError(err error) string {
	var validationErr *entities.ValidationError
	if errors.As(err, &validationErr) {
		return t.formatValidationError(validationErr)
	}

	var notFoundErr *entities.NotFoundError
	if errors.As(err, &notFoundErr) {
		return t.formatNotFoundError(notFoundErr)
	}

	var capacityErr *entities.CapacityError
	if errors.As(err, &capacityErr) {
		return t.formatCapacityError(capacityErr)
	}

	return ""
}

// translateStorageError handles storage-specific error types.
func (t *ErrorTranslator) translateStorageError(err error) string {
	var duplicateErr *entities.DuplicateError
	if errors.As(err, &duplicateErr) {
		return fmt.Sprintf("Error: A lesson with title '%s' already exists", duplicateErr.Title)
	}

	var parseErr *entities.ParseError
	if errors.As(err, &parseErr) {
		return fmt.Sprintf("Error: Failed to parse %s: %s", parseErr.Source, parseErr.Message)
	}

	return ""
}

// translateGenericError handles common infrastructure errors.
func (t *ErrorTranslator) translateGenericError(err error) string {
	errMsg := err.Error()

	if t.isDockerNotRunning(errMsg) {
		return "Error: Docker is not running. Please start Docker and try again."
	}

	if t.isImageNotFound(errMsg) {
		return "Error: Image not found. Run 'kdo install' to pull the image."
	}

	if t.isConnectionRefused(errMsg) {
		return "Error: Cannot connect to Docker. Is Docker running?"
	}

	if t.isPermissionDenied(errMsg) {
		return "Error: Permission denied. Try running with sudo or add user to docker group."
	}

	return fmt.Sprintf("Error: %s", t.sanitizeErrorMessage(errMsg))
}

// formatValidationError creates a user-friendly validation error message.
func (t *ErrorTranslator) formatValidationError(err *entities.ValidationError) string {
	field := t.humanizeFieldName(err.Field)
	return fmt.Sprintf("Error: %s %s", field, err.Message)
}

// formatNotFoundError creates a user-friendly not found error message.
func (t *ErrorTranslator) formatNotFoundError(err *entities.NotFoundError) string {
	return fmt.Sprintf("Error: '%s' not found", err.Title)
}

// formatCapacityError creates a user-friendly capacity error message.
func (t *ErrorTranslator) formatCapacityError(err *entities.CapacityError) string {
	store := t.humanizeStoreName(err.Store)
	return fmt.Sprintf("Error: %s is full (%d/%d items)", store, err.Current, err.Maximum)
}

// humanizeFieldName converts field names to human-readable format.
func (t *ErrorTranslator) humanizeFieldName(field string) string {
	switch field {
	case "title":
		return "Title"
	case "symptom":
		return "Symptom"
	case "rootCause":
		return "Root cause"
	case "fix":
		return "Fix steps"
	case "files":
		return "Files"
	case "commands":
		return "Commands"
	case "name":
		return "Name"
	case "image":
		return "Image"
	default:
		return strings.Title(field) //nolint:staticcheck // Title is fine for simple field names
	}
}

// humanizeStoreName converts store names to human-readable format.
func (t *ErrorTranslator) humanizeStoreName(store string) string {
	switch store {
	case "session":
		return "Session memory"
	case "lessons":
		return "Lessons repository"
	default:
		return strings.Title(store) //nolint:staticcheck // Title is fine for simple store names
	}
}

// isDockerNotRunning checks if the error indicates Docker is not running.
func (t *ErrorTranslator) isDockerNotRunning(msg string) bool {
	patterns := []string{
		"cannot connect to the docker daemon",
		"is the docker daemon running",
		"docker daemon is not running",
	}
	return t.containsAny(msg, patterns)
}

// isImageNotFound checks if the error indicates an image was not found.
func (t *ErrorTranslator) isImageNotFound(msg string) bool {
	patterns := []string{
		"no such image",
		"image not found",
		"manifest unknown",
	}
	return t.containsAny(msg, patterns)
}

// isConnectionRefused checks if the error indicates a connection was refused.
func (t *ErrorTranslator) isConnectionRefused(msg string) bool {
	patterns := []string{
		"connection refused",
		"connect: connection refused",
	}
	return t.containsAny(msg, patterns)
}

// isPermissionDenied checks if the error indicates a permission issue.
func (t *ErrorTranslator) isPermissionDenied(msg string) bool {
	patterns := []string{
		"permission denied",
		"got permission denied",
	}
	return t.containsAny(msg, patterns)
}

// containsAny checks if the message contains any of the patterns (case-insensitive).
func (t *ErrorTranslator) containsAny(msg string, patterns []string) bool {
	lowerMsg := strings.ToLower(msg)
	for _, pattern := range patterns {
		if strings.Contains(lowerMsg, pattern) {
			return true
		}
	}
	return false
}

// sanitizeErrorMessage removes internal details from error messages.
func (t *ErrorTranslator) sanitizeErrorMessage(msg string) string {
	// Remove common prefixes that expose internal structure
	prefixes := []string{
		"docker create: ",
		"docker start: ",
		"docker stop: ",
		"docker remove: ",
		"creating container: ",
		"starting container: ",
		"stopping container: ",
		"removing container: ",
		"loading session: ",
		"saving session: ",
		"validating lesson: ",
		"validating issue: ",
	}

	result := msg
	for _, prefix := range prefixes {
		result = strings.TrimPrefix(result, prefix)
	}

	return result
}

// TranslateError is a convenience function for translating errors.
// It creates a translator and translates the error in one call.
func TranslateError(err error) string {
	return NewErrorTranslator().Translate(err)
}
