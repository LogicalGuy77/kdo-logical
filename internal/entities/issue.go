// Package entities contains domain models and business rules.
// This package has no external dependencies - only standard library imports.
package entities

import "time"

// Issue represents an ephemeral debugging record.
// Issues capture debugging knowledge including symptoms, root causes,
// and fix steps that can be recalled after context compaction.
// Issues are session-scoped and can be promoted to Lessons for persistence.
type Issue struct {
	Title     string
	Symptom   string
	RootCause string
	FixSteps  []string
	Files     []string
	Commands  []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Validate checks all field constraints for the Issue.
// Returns a ValidationError if any constraint is violated.
func (i *Issue) Validate() error {
	if err := i.validateTitle(); err != nil {
		return err
	}

	if err := i.validateSymptom(); err != nil {
		return err
	}

	if err := i.validateRootCause(); err != nil {
		return err
	}

	if err := i.validateFixSteps(); err != nil {
		return err
	}

	if err := i.validateFiles(); err != nil {
		return err
	}

	return i.validateCommands()
}

// validateTitle checks the title field constraints.
func (i *Issue) validateTitle() error {
	if i.Title == "" {
		return &ValidationError{
			Field:   "title",
			Message: "cannot be empty",
		}
	}

	if len(i.Title) > MaxTitleLength {
		return &ValidationError{
			Field:   "title",
			Message: "exceeds maximum length of 200 characters",
		}
	}

	return nil
}

// validateSymptom checks the symptom field constraints.
func (i *Issue) validateSymptom() error {
	if i.Symptom == "" {
		return &ValidationError{
			Field:   "symptom",
			Message: "cannot be empty",
		}
	}

	if len(i.Symptom) > MaxSymptomLength {
		return &ValidationError{
			Field:   "symptom",
			Message: "exceeds maximum length of 500 characters",
		}
	}

	return nil
}

// validateRootCause checks the rootCause field constraints.
func (i *Issue) validateRootCause() error {
	if i.RootCause == "" {
		return &ValidationError{
			Field:   "rootCause",
			Message: "cannot be empty",
		}
	}

	if len(i.RootCause) > MaxRootCauseLength {
		return &ValidationError{
			Field:   "rootCause",
			Message: "exceeds maximum length of 300 characters",
		}
	}

	return nil
}

// validateFixSteps checks the fixSteps field constraints.
func (i *Issue) validateFixSteps() error {
	if len(i.FixSteps) == 0 {
		return &ValidationError{
			Field:   "fixSteps",
			Message: "must contain at least one step",
		}
	}

	if len(i.FixSteps) > MaxFixSteps {
		return &ValidationError{
			Field:   "fixSteps",
			Message: "exceeds maximum of 6 items",
		}
	}

	for idx, step := range i.FixSteps {
		if len(step) > MaxFixStepLength {
			return &ValidationError{
				Field:   "fixSteps",
				Message: "item " + itoa(idx+1) + " exceeds maximum length of 200 characters",
			}
		}
	}

	return nil
}

// validateFiles checks the files field constraints.
func (i *Issue) validateFiles() error {
	if len(i.Files) > MaxFiles {
		return &ValidationError{
			Field:   "files",
			Message: "exceeds maximum of 10 items",
		}
	}

	return nil
}

// validateCommands checks the commands field constraints.
func (i *Issue) validateCommands() error {
	if len(i.Commands) > MaxCommands {
		return &ValidationError{
			Field:   "commands",
			Message: "exceeds maximum of 5 items",
		}
	}

	for idx, cmd := range i.Commands {
		if len(cmd) > MaxCommandLength {
			return &ValidationError{
				Field:   "commands",
				Message: "item " + itoa(idx+1) + " exceeds maximum length of 200 characters",
			}
		}
	}

	return nil
}

// ToLesson converts an Issue to a Lesson for promotion.
// This enables ephemeral debugging knowledge to be persisted
// as version-controlled team knowledge.
func (i *Issue) ToLesson() Lesson {
	return Lesson{
		Title:     i.Title,
		Symptom:   i.Symptom,
		RootCause: i.RootCause,
		Fix:       i.FixSteps,
		Files:     i.Files,
	}
}

// Equal compares two Issues for equality.
// Used primarily in tests to verify round-trip serialization.
func (i *Issue) Equal(other *Issue) bool {
	if i == nil || other == nil {
		return i == other
	}

	if i.Title != other.Title {
		return false
	}

	if i.Symptom != other.Symptom {
		return false
	}

	if i.RootCause != other.RootCause {
		return false
	}

	if !stringSlicesEqual(i.FixSteps, other.FixSteps) {
		return false
	}

	if !stringSlicesEqual(i.Files, other.Files) {
		return false
	}

	if !stringSlicesEqual(i.Commands, other.Commands) {
		return false
	}

	if !i.CreatedAt.Equal(other.CreatedAt) {
		return false
	}

	return i.UpdatedAt.Equal(other.UpdatedAt)
}
