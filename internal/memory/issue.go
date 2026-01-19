// Package memory provides operational memory storage for AI agents.
// It implements a two-layer memory system: session-scoped ephemeral storage
// and repo-scoped persistent lessons.
package memory

import (
	"time"
)

// Issue represents an operational issue discovered during a session.
// Issues capture debugging knowledge including symptoms, root causes,
// and fix steps that can be recalled after context compaction.
type Issue struct {
	Title     string    `json:"title"`
	Symptom   string    `json:"symptom"`
	RootCause string    `json:"rootCause"`
	FixSteps  []string  `json:"fixSteps"`
	Files     []string  `json:"files"`
	Commands  []string  `json:"commands"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Validate checks all field constraints for the Issue.
// Returns a validation error if any constraint is violated.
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
		return &ErrValidation{
			Field:   "title",
			Message: "cannot be empty",
		}
	}

	if len(i.Title) > MaxTitleLength {
		return &ErrValidation{
			Field:   "title",
			Message: "exceeds maximum length of 200 characters",
		}
	}

	return nil
}

// validateSymptom checks the symptom field constraints.
func (i *Issue) validateSymptom() error {
	if i.Symptom == "" {
		return &ErrValidation{
			Field:   "symptom",
			Message: "cannot be empty",
		}
	}

	if len(i.Symptom) > MaxSymptomLength {
		return &ErrValidation{
			Field:   "symptom",
			Message: "exceeds maximum length of 500 characters",
		}
	}

	return nil
}

// validateRootCause checks the rootCause field constraints.
func (i *Issue) validateRootCause() error {
	if i.RootCause == "" {
		return &ErrValidation{
			Field:   "rootCause",
			Message: "cannot be empty",
		}
	}

	if len(i.RootCause) > MaxRootCauseLength {
		return &ErrValidation{
			Field:   "rootCause",
			Message: "exceeds maximum length of 300 characters",
		}
	}

	return nil
}

// validateFixSteps checks the fixSteps field constraints.
func (i *Issue) validateFixSteps() error {
	if len(i.FixSteps) == 0 {
		return &ErrValidation{
			Field:   "fixSteps",
			Message: "must contain at least one step",
		}
	}

	if len(i.FixSteps) > MaxFixSteps {
		return &ErrValidation{
			Field:   "fixSteps",
			Message: "exceeds maximum of 6 items",
		}
	}

	for idx, step := range i.FixSteps {
		if len(step) > MaxFixStepLength {
			return &ErrValidation{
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
		return &ErrValidation{
			Field:   "files",
			Message: "exceeds maximum of 10 items",
		}
	}

	return nil
}

// validateCommands checks the commands field constraints.
func (i *Issue) validateCommands() error {
	if len(i.Commands) > MaxCommands {
		return &ErrValidation{
			Field:   "commands",
			Message: "exceeds maximum of 5 items",
		}
	}

	for idx, cmd := range i.Commands {
		if len(cmd) > MaxCommandLength {
			return &ErrValidation{
				Field:   "commands",
				Message: "item " + itoa(idx+1) + " exceeds maximum length of 200 characters",
			}
		}
	}

	return nil
}

// Equal compares two Issues for equality.
// Used primarily in tests to verify round-trip serialization.
func (i *Issue) Equal(other Issue) bool {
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

// stringSlicesEqual compares two string slices for equality.
func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	for idx := range a {
		if a[idx] != b[idx] {
			return false
		}
	}

	return true
}

// itoa converts an integer to a string without importing strconv.
// This keeps the package dependency-light for simple conversions.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}

	return string(digits)
}
