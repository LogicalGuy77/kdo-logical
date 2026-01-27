package entities

import (
	"errors"
	"testing"
)

func TestValidationError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		field    string
		message  string
		expected string
	}{
		{
			name:     "empty field",
			field:    "title",
			message:  "cannot be empty",
			expected: "validation error: title cannot be empty",
		},
		{
			name:     "exceeds length",
			field:    "symptom",
			message:  "exceeds maximum length",
			expected: "validation error: symptom exceeds maximum length",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := &ValidationError{Field: tt.field, Message: tt.message}
			if err.Error() != tt.expected {
				t.Errorf("Error() = %q, want %q", err.Error(), tt.expected)
			}
		})
	}
}

func TestNotFoundError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		title    string
		expected string
	}{
		{
			name:     "lesson not found",
			title:    "my-lesson",
			expected: "not found: my-lesson",
		},
		{
			name:     "issue not found",
			title:    "docker-build-failure",
			expected: "not found: docker-build-failure",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := &NotFoundError{Title: tt.title}
			if err.Error() != tt.expected {
				t.Errorf("Error() = %q, want %q", err.Error(), tt.expected)
			}
		})
	}
}

func TestCapacityError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		store    string
		current  int
		maximum  int
		expected string
	}{
		{
			name:     "session full",
			store:    "session",
			current:  20,
			maximum:  20,
			expected: "session capacity exceeded: 20/20",
		},
		{
			name:     "lessons full",
			store:    "lessons",
			current:  25,
			maximum:  25,
			expected: "lessons capacity exceeded: 25/25",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := &CapacityError{Store: tt.store, Current: tt.current, Maximum: tt.maximum}
			if err.Error() != tt.expected {
				t.Errorf("Error() = %q, want %q", err.Error(), tt.expected)
			}
		})
	}
}

func TestErrorsImplementErrorInterface(t *testing.T) {
	t.Parallel()

	// Verify all error types implement the error interface
	var _ error = &ValidationError{}
	var _ error = &NotFoundError{}
	var _ error = &CapacityError{}
}

func TestErrorsCanBeUsedWithErrorsAs(t *testing.T) {
	t.Parallel()

	t.Run("ValidationError", func(t *testing.T) {
		t.Parallel()

		err := &ValidationError{Field: "title", Message: "cannot be empty"}
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) {
			t.Error("errors.As failed for ValidationError")
		}
		if validationErr.Field != "title" {
			t.Errorf("Field = %q, want %q", validationErr.Field, "title")
		}
	})

	t.Run("NotFoundError", func(t *testing.T) {
		t.Parallel()

		err := &NotFoundError{Title: "my-lesson"}
		var notFoundErr *NotFoundError
		if !errors.As(err, &notFoundErr) {
			t.Error("errors.As failed for NotFoundError")
		}
		if notFoundErr.Title != "my-lesson" {
			t.Errorf("Title = %q, want %q", notFoundErr.Title, "my-lesson")
		}
	})

	t.Run("CapacityError", func(t *testing.T) {
		t.Parallel()

		err := &CapacityError{Store: "session", Current: 20, Maximum: 20}
		var capacityErr *CapacityError
		if !errors.As(err, &capacityErr) {
			t.Error("errors.As failed for CapacityError")
		}
		if capacityErr.Store != "session" {
			t.Errorf("Store = %q, want %q", capacityErr.Store, "session")
		}
	})
}

func TestDomainConstants(t *testing.T) {
	t.Parallel()

	// Verify constants have expected values based on design document
	tests := []struct {
		name     string
		got      int
		expected int
	}{
		{"MaxTitleLength", MaxTitleLength, 200},
		{"MaxSymptomLength", MaxSymptomLength, 500},
		{"MaxRootCauseLength", MaxRootCauseLength, 300},
		{"MaxFixSteps", MaxFixSteps, 6},
		{"MaxFixStepLength", MaxFixStepLength, 200},
		{"MaxFiles", MaxFiles, 10},
		{"MaxCommands", MaxCommands, 5},
		{"MaxCommandLength", MaxCommandLength, 200},
		{"MaxLessonWords", MaxLessonWords, 200},
		{"MaxSessionIssues", MaxSessionIssues, 20},
		{"MaxRepoLessons", MaxRepoLessons, 25},
		{"MaxLessonsFileSize", MaxLessonsFileSize, 6 * 1024},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if tt.got != tt.expected {
				t.Errorf("%s = %d, want %d", tt.name, tt.got, tt.expected)
			}
		})
	}
}
