// Package entities contains domain models and business rules.
// This package has no external dependencies - only standard library imports.
package entities

import "fmt"

// ValidationError represents a field validation failure.
// Used when entity field constraints are violated.
type ValidationError struct {
	Field   string
	Message string
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s %s", e.Field, e.Message)
}

// NotFoundError represents a missing resource.
// Used when a requested entity cannot be found.
type NotFoundError struct {
	Title string
}

// Error implements the error interface.
func (e *NotFoundError) Error() string {
	return fmt.Sprintf("not found: %s", e.Title)
}

// CapacityError represents a storage limit exceeded.
// Used when a collection has reached its maximum capacity.
type CapacityError struct {
	Store   string
	Current int
	Maximum int
}

// Error implements the error interface.
func (e *CapacityError) Error() string {
	return fmt.Sprintf("%s capacity exceeded: %d/%d", e.Store, e.Current, e.Maximum)
}

// DuplicateError indicates a duplicate entry in storage.
// Used when attempting to create an entity that already exists.
type DuplicateError struct {
	Title string
}

// Error implements the error interface.
func (e *DuplicateError) Error() string {
	return fmt.Sprintf("lesson with title %q already exists", e.Title)
}

// ParseError indicates a parsing failure.
// Used when storage data cannot be parsed correctly.
type ParseError struct {
	Source  string
	Message string
}

// Error implements the error interface.
func (e *ParseError) Error() string {
	return fmt.Sprintf("parse error in %s: %s", e.Source, e.Message)
}

// Domain constants for entity field constraints.
// These define the validation rules for all domain entities.
const (
	// MaxTitleLength is the maximum length of a title in characters.
	// Applies to: Lesson.Title, Issue.Title
	MaxTitleLength = 200

	// MaxSymptomLength is the maximum length of a symptom description in characters.
	// Applies to: Lesson.Symptom, Issue.Symptom
	MaxSymptomLength = 500

	// MaxRootCauseLength is the maximum length of a root cause description in characters.
	// Applies to: Lesson.RootCause, Issue.RootCause
	MaxRootCauseLength = 300

	// MaxFixSteps is the maximum number of fix steps per entity.
	// Applies to: Lesson.Fix, Issue.FixSteps
	MaxFixSteps = 6

	// MaxFixStepLength is the maximum length of a single fix step in characters.
	// Applies to: each item in Lesson.Fix, Issue.FixSteps
	MaxFixStepLength = 200

	// MaxFiles is the maximum number of file paths per entity.
	// Applies to: Lesson.Files, Issue.Files
	MaxFiles = 10

	// MaxCommands is the maximum number of commands per issue.
	// Applies to: Issue.Commands
	MaxCommands = 5

	// MaxCommandLength is the maximum length of a single command in characters.
	// Applies to: each item in Issue.Commands
	MaxCommandLength = 200

	// MaxLessonWords is the approximate maximum word count per lesson.
	// Applies to: Lesson total word count
	MaxLessonWords = 200

	// MaxSessionIssues is the maximum number of issues in a session.
	// Applies to: Session.Issues
	MaxSessionIssues = 20

	// MaxRepoLessons is the maximum number of lessons in the repository.
	// Used by storage adapters for capacity checks.
	MaxRepoLessons = 25

	// MaxLessonsFileSize is the maximum size of the lessons file in bytes (6KB).
	// Used by storage adapters for file size checks.
	MaxLessonsFileSize = 6 * 1024
)
