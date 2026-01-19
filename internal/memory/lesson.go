// Package memory provides operational memory storage for AI agents.
package memory

import (
	"strings"
)

// Lesson represents a promoted issue stored in the repo.
// Lessons are persistent, version-controlled knowledge shared with the team
// via the .kdo/lessons-learned.md file.
type Lesson struct {
	Title     string
	Symptom   string
	RootCause string
	Fix       []string // Renamed from FixSteps for Markdown clarity
	Files     []string
}

// Validate checks all field constraints for the Lesson.
// Returns a validation error if any constraint is violated.
// Note: The 6KB file size limit is enforced at the store level, not here.
func (l *Lesson) Validate() error {
	if err := l.validateTitle(); err != nil {
		return err
	}

	if err := l.validateSymptom(); err != nil {
		return err
	}

	if err := l.validateRootCause(); err != nil {
		return err
	}

	if err := l.validateFix(); err != nil {
		return err
	}

	if err := l.validateFiles(); err != nil {
		return err
	}

	return l.validateWordCount()
}

// validateTitle checks the title field constraints.
func (l *Lesson) validateTitle() error {
	if l.Title == "" {
		return &ErrValidation{
			Field:   "title",
			Message: "cannot be empty",
		}
	}

	if len(l.Title) > MaxTitleLength {
		return &ErrValidation{
			Field:   "title",
			Message: "exceeds maximum length of 200 characters",
		}
	}

	return nil
}

// validateSymptom checks the symptom field constraints.
func (l *Lesson) validateSymptom() error {
	if l.Symptom == "" {
		return &ErrValidation{
			Field:   "symptom",
			Message: "cannot be empty",
		}
	}

	if len(l.Symptom) > MaxSymptomLength {
		return &ErrValidation{
			Field:   "symptom",
			Message: "exceeds maximum length of 500 characters",
		}
	}

	return nil
}

// validateRootCause checks the rootCause field constraints.
func (l *Lesson) validateRootCause() error {
	if l.RootCause == "" {
		return &ErrValidation{
			Field:   "rootCause",
			Message: "cannot be empty",
		}
	}

	if len(l.RootCause) > MaxRootCauseLength {
		return &ErrValidation{
			Field:   "rootCause",
			Message: "exceeds maximum length of 300 characters",
		}
	}

	return nil
}

// validateFix checks the fix field constraints.
func (l *Lesson) validateFix() error {
	if len(l.Fix) == 0 {
		return &ErrValidation{
			Field:   "fix",
			Message: "must contain at least one step",
		}
	}

	if len(l.Fix) > MaxFixSteps {
		return &ErrValidation{
			Field:   "fix",
			Message: "exceeds maximum of 6 items",
		}
	}

	for idx, step := range l.Fix {
		if len(step) > MaxFixStepLength {
			return &ErrValidation{
				Field:   "fix",
				Message: "item " + itoa(idx+1) + " exceeds maximum length of 200 characters",
			}
		}
	}

	return nil
}

// validateFiles checks the files field constraints.
func (l *Lesson) validateFiles() error {
	if len(l.Files) > MaxFiles {
		return &ErrValidation{
			Field:   "files",
			Message: "exceeds maximum of 10 items",
		}
	}

	return nil
}

// validateWordCount checks that the total word count doesn't exceed the limit.
// Word count is approximate, counting whitespace-separated tokens.
func (l *Lesson) validateWordCount() error {
	wordCount := l.WordCount()

	if wordCount > MaxLessonWords {
		return &ErrValidation{
			Field:   "content",
			Message: "exceeds maximum of approximately 200 words",
		}
	}

	return nil
}

// WordCount returns the approximate word count of the lesson content.
// Counts whitespace-separated tokens across all text fields.
func (l *Lesson) WordCount() int {
	count := countWords(l.Title)
	count += countWords(l.Symptom)
	count += countWords(l.RootCause)

	for _, step := range l.Fix {
		count += countWords(step)
	}

	for _, file := range l.Files {
		count += countWords(file)
	}

	return count
}

// countWords counts whitespace-separated words in a string.
func countWords(s string) int {
	if s == "" {
		return 0
	}

	return len(strings.Fields(s))
}

// Equal compares two Lessons for equality.
// Used primarily in tests to verify round-trip serialization.
func (l *Lesson) Equal(other Lesson) bool {
	if l.Title != other.Title {
		return false
	}

	if l.Symptom != other.Symptom {
		return false
	}

	if l.RootCause != other.RootCause {
		return false
	}

	if !stringSlicesEqual(l.Fix, other.Fix) {
		return false
	}

	return stringSlicesEqual(l.Files, other.Files)
}
