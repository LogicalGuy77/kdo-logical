package cli

import (
	"errors"
	"fmt"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
)

// errorTestCase is a common test case structure for error translation tests.
type errorTestCase struct {
	name     string
	err      error
	expected string
}

func TestErrorTranslator_Translate_NilError(t *testing.T) {
	translator := NewErrorTranslator()

	result := translator.Translate(nil)

	if result != "" {
		t.Errorf("expected empty string for nil error, got %q", result)
	}
}

func TestErrorTranslator_Translate_ValidationError(t *testing.T) {
	tests := validationErrorTestCases()
	translator := NewErrorTranslator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := translator.Translate(tt.err)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func validationErrorTestCases() []errorTestCase {
	return []errorTestCase{
		{"title cannot be empty", &entities.ValidationError{Field: "title", Message: "cannot be empty"}, "Error: Title cannot be empty"},
		{"symptom exceeds maximum length", &entities.ValidationError{Field: "symptom", Message: "exceeds maximum length"}, "Error: Symptom exceeds maximum length"},
		{"rootCause is required", &entities.ValidationError{Field: "rootCause", Message: "is required"}, "Error: Root cause is required"},
		{"fix steps too many items", &entities.ValidationError{Field: "fix", Message: "too many items"}, "Error: Fix steps too many items"},
		{"files exceeds limit", &entities.ValidationError{Field: "files", Message: "exceeds limit"}, "Error: Files exceeds limit"},
		{"commands invalid format", &entities.ValidationError{Field: "commands", Message: "invalid format"}, "Error: Commands invalid format"},
		{"name cannot be empty", &entities.ValidationError{Field: "name", Message: "cannot be empty"}, "Error: Name cannot be empty"},
		{"image cannot be empty", &entities.ValidationError{Field: "image", Message: "cannot be empty"}, "Error: Image cannot be empty"},
	}
}

func TestErrorTranslator_Translate_NotFoundError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "lesson not found",
			err:      &entities.NotFoundError{Title: "my-lesson"},
			expected: "Error: 'my-lesson' not found",
		},
		{
			name:     "issue not found",
			err:      &entities.NotFoundError{Title: "debug-issue"},
			expected: "Error: 'debug-issue' not found",
		},
		{
			name:     "empty title not found",
			err:      &entities.NotFoundError{Title: ""},
			expected: "Error: '' not found",
		},
	}

	translator := NewErrorTranslator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := translator.Translate(tt.err)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestErrorTranslator_Translate_CapacityError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "session full",
			err:      &entities.CapacityError{Store: "session", Current: 20, Maximum: 20},
			expected: "Error: Session memory is full (20/20 items)",
		},
		{
			name:     "lessons full",
			err:      &entities.CapacityError{Store: "lessons", Current: 25, Maximum: 25},
			expected: "Error: Lessons repository is full (25/25 items)",
		},
		{
			name:     "unknown store full",
			err:      &entities.CapacityError{Store: "cache", Current: 100, Maximum: 100},
			expected: "Error: Cache is full (100/100 items)",
		},
	}

	translator := NewErrorTranslator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := translator.Translate(tt.err)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestErrorTranslator_Translate_StorageErrors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "duplicate lesson",
			err:      &entities.DuplicateError{Title: "existing-lesson"},
			expected: "Error: A lesson with title 'existing-lesson' already exists",
		},
		{
			name:     "parse error",
			err:      &entities.ParseError{Source: "lessons.md", Message: "invalid markdown"},
			expected: "Error: Failed to parse lessons.md: invalid markdown",
		},
	}

	translator := NewErrorTranslator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := translator.Translate(tt.err)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestErrorTranslator_Translate_DockerErrors(t *testing.T) {
	tests := dockerErrorTestCases()
	translator := NewErrorTranslator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := translator.Translate(tt.err)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func dockerErrorTestCases() []errorTestCase {
	return []errorTestCase{
		{"docker daemon not running", errors.New("Cannot connect to the Docker daemon at unix:///var/run/docker.sock"), "Error: Docker is not running. Please start Docker and try again."},
		{"is docker daemon running", errors.New("Is the docker daemon running?"), "Error: Docker is not running. Please start Docker and try again."},
		{"image not found", errors.New("No such image: ghcr.io/actualyze-ai/kdo:latest"), "Error: Image not found. Run 'kdo install' to pull the image."},
		{"manifest unknown", errors.New("manifest unknown: manifest unknown"), "Error: Image not found. Run 'kdo install' to pull the image."},
		{"connection refused", errors.New("connect: connection refused"), "Error: Cannot connect to Docker. Is Docker running?"},
		{"permission denied", errors.New("Got permission denied while trying to connect to the Docker daemon socket"), "Error: Permission denied. Try running with sudo or add user to docker group."},
	}
}

func TestErrorTranslator_Translate_GenericError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "simple error",
			err:      errors.New("something went wrong"),
			expected: "Error: something went wrong",
		},
		{
			name:     "strips docker create prefix",
			err:      errors.New("docker create: container already exists"),
			expected: "Error: container already exists",
		},
		{
			name:     "strips creating container prefix",
			err:      errors.New("creating container: network not found"),
			expected: "Error: network not found",
		},
	}

	translator := NewErrorTranslator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := translator.Translate(tt.err)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestErrorTranslator_Translate_WrappedErrors(t *testing.T) {
	// Test that wrapped errors are properly unwrapped and translated
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{
			name:     "wrapped validation error",
			err:      fmt.Errorf("validating lesson: %w", &entities.ValidationError{Field: "title", Message: "cannot be empty"}),
			expected: "Error: Title cannot be empty",
		},
		{
			name:     "wrapped not found error",
			err:      fmt.Errorf("finding issue: %w", &entities.NotFoundError{Title: "test-issue"}),
			expected: "Error: 'test-issue' not found",
		},
		{
			name:     "wrapped capacity error",
			err:      fmt.Errorf("adding issue: %w", &entities.CapacityError{Store: "session", Current: 20, Maximum: 20}),
			expected: "Error: Session memory is full (20/20 items)",
		},
		{
			name:     "double wrapped error",
			err:      fmt.Errorf("use case: %w", fmt.Errorf("storage: %w", &entities.NotFoundError{Title: "nested"})),
			expected: "Error: 'nested' not found",
		},
	}

	translator := NewErrorTranslator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := translator.Translate(tt.err)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestTranslateError_ConvenienceFunction(t *testing.T) {
	// Test the convenience function
	err := &entities.ValidationError{Field: "title", Message: "cannot be empty"}
	expected := "Error: Title cannot be empty"

	result := TranslateError(err)

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestTranslateError_NilError(t *testing.T) {
	result := TranslateError(nil)

	if result != "" {
		t.Errorf("expected empty string for nil error, got %q", result)
	}
}

func TestErrorTranslator_humanizeFieldName(t *testing.T) {
	translator := NewErrorTranslator()

	tests := []struct {
		field    string
		expected string
	}{
		{"title", "Title"},
		{"symptom", "Symptom"},
		{"rootCause", "Root cause"},
		{"fix", "Fix steps"},
		{"files", "Files"},
		{"commands", "Commands"},
		{"name", "Name"},
		{"image", "Image"},
		{"unknown", "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			result := translator.humanizeFieldName(tt.field)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestErrorTranslator_humanizeStoreName(t *testing.T) {
	translator := NewErrorTranslator()

	tests := []struct {
		store    string
		expected string
	}{
		{"session", "Session memory"},
		{"lessons", "Lessons repository"},
		{"unknown", "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.store, func(t *testing.T) {
			result := translator.humanizeStoreName(tt.store)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}
