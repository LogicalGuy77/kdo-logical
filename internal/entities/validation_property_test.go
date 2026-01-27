//go:build property

// Package entities contains domain models and business rules.
// This file contains property-based tests for entity validation.
package entities

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
// For any entity (Container, Lesson, Issue, Session) with invalid field values,
// calling Validate() SHALL return a domain-specific ValidationError that
// identifies the invalid field and constraint violated.
//
// **Validates: Requirements 1.2, 1.3, 1.4, 1.5, 1.6**

// TestContainerValidationProperty tests that Container.Validate() returns
// ValidationError for invalid containers.
func TestContainerValidationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Invalid containers return ValidationError
	properties.Property("invalid containers return ValidationError", prop.ForAll(
		func(c Container) bool {
			err := c.Validate()
			if err == nil {
				// Valid container - check that required fields are present
				return c.Name != "" && c.Image != ""
			}
			// Invalid container - must return ValidationError
			_, ok := err.(*ValidationError)
			return ok
		},
		genContainer(),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Containers with empty name always fail validation
	properties.Property("containers with empty name fail validation", prop.ForAll(
		func(image string) bool {
			c := Container{Name: "", Image: image}
			err := c.Validate()
			if err == nil {
				return false
			}
			valErr, ok := err.(*ValidationError)
			return ok && valErr.Field == "name"
		},
		gen.AnyString(),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Containers with empty image always fail validation
	properties.Property("containers with empty image fail validation", prop.ForAll(
		func(name string) bool {
			if name == "" {
				return true // Skip - name validation happens first
			}
			c := Container{Name: name, Image: ""}
			err := c.Validate()
			if err == nil {
				return false
			}
			valErr, ok := err.(*ValidationError)
			return ok && valErr.Field == "image"
		},
		gen.AnyString().SuchThat(func(s string) bool { return s != "" }),
	))

	properties.TestingRun(t)
}

// TestLessonValidationProperty tests that Lesson.Validate() returns
// ValidationError for invalid lessons.
func TestLessonValidationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Invalid lessons return ValidationError
	properties.Property("invalid lessons return ValidationError", prop.ForAll(
		func(l Lesson) bool {
			err := l.Validate()
			if err == nil {
				return true // Valid lesson
			}
			_, ok := err.(*ValidationError)
			return ok
		},
		genLesson(),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Lessons with empty title always fail validation
	properties.Property("lessons with empty title fail validation", prop.ForAll(
		func(symptom, rootCause string, fix []string) bool {
			l := Lesson{Title: "", Symptom: symptom, RootCause: rootCause, Fix: fix}
			err := l.Validate()
			if err == nil {
				return false
			}
			valErr, ok := err.(*ValidationError)
			return ok && valErr.Field == "title"
		},
		gen.AnyString(),
		gen.AnyString(),
		gen.SliceOf(gen.AnyString()),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Lessons with title exceeding max length fail validation
	properties.Property("lessons with title exceeding max length fail validation", prop.ForAll(
		func(extraLen int) bool {
			title := strings.Repeat("a", MaxTitleLength+extraLen+1)
			l := Lesson{
				Title:     title,
				Symptom:   "valid symptom",
				RootCause: "valid root cause",
				Fix:       []string{"valid fix"},
			}
			err := l.Validate()
			if err == nil {
				return false
			}
			valErr, ok := err.(*ValidationError)
			return ok && valErr.Field == "title"
		},
		gen.IntRange(0, 100),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Lessons with empty fix slice fail validation
	properties.Property("lessons with empty fix slice fail validation", prop.ForAll(
		func(title, symptom, rootCause string) bool {
			if title == "" || symptom == "" || rootCause == "" {
				return true // Skip - earlier validation will fail first
			}
			if len(title) > MaxTitleLength || len(symptom) > MaxSymptomLength || len(rootCause) > MaxRootCauseLength {
				return true // Skip - length validation will fail first
			}
			l := Lesson{Title: title, Symptom: symptom, RootCause: rootCause, Fix: []string{}}
			err := l.Validate()
			if err == nil {
				return false
			}
			valErr, ok := err.(*ValidationError)
			return ok && valErr.Field == "fix"
		},
		genBoundedString(1, MaxTitleLength),
		genBoundedString(1, MaxSymptomLength),
		genBoundedString(1, MaxRootCauseLength),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Lessons with too many fix steps fail validation
	properties.Property("lessons with too many fix steps fail validation", prop.ForAll(
		func(extraSteps int) bool {
			fix := make([]string, MaxFixSteps+extraSteps+1)
			for i := range fix {
				fix[i] = "step"
			}
			l := Lesson{
				Title:     "valid title",
				Symptom:   "valid symptom",
				RootCause: "valid root cause",
				Fix:       fix,
			}
			err := l.Validate()
			if err == nil {
				return false
			}
			valErr, ok := err.(*ValidationError)
			return ok && valErr.Field == "fix"
		},
		gen.IntRange(0, 10),
	))

	properties.TestingRun(t)
}

// TestIssueValidationProperty tests that Issue.Validate() returns
// ValidationError for invalid issues.
func TestIssueValidationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Invalid issues return ValidationError
	properties.Property("invalid issues return ValidationError", prop.ForAll(
		func(i Issue) bool {
			err := i.Validate()
			if err == nil {
				return true // Valid issue
			}
			_, ok := err.(*ValidationError)
			return ok
		},
		genIssue(),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Issues with empty title always fail validation
	properties.Property("issues with empty title fail validation", prop.ForAll(
		func(symptom, rootCause string, fixSteps []string) bool {
			i := Issue{Title: "", Symptom: symptom, RootCause: rootCause, FixSteps: fixSteps}
			err := i.Validate()
			if err == nil {
				return false
			}
			valErr, ok := err.(*ValidationError)
			return ok && valErr.Field == "title"
		},
		gen.AnyString(),
		gen.AnyString(),
		gen.SliceOf(gen.AnyString()),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Issues with title exceeding max length fail validation
	properties.Property("issues with title exceeding max length fail validation", prop.ForAll(
		func(extraLen int) bool {
			title := strings.Repeat("a", MaxTitleLength+extraLen+1)
			i := Issue{
				Title:     title,
				Symptom:   "valid symptom",
				RootCause: "valid root cause",
				FixSteps:  []string{"valid fix"},
			}
			err := i.Validate()
			if err == nil {
				return false
			}
			valErr, ok := err.(*ValidationError)
			return ok && valErr.Field == "title"
		},
		gen.IntRange(0, 100),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Issues with too many commands fail validation
	properties.Property("issues with too many commands fail validation", prop.ForAll(
		func(extraCmds int) bool {
			commands := make([]string, MaxCommands+extraCmds+1)
			for i := range commands {
				commands[i] = "cmd"
			}
			i := Issue{
				Title:     "valid title",
				Symptom:   "valid symptom",
				RootCause: "valid root cause",
				FixSteps:  []string{"valid fix"},
				Commands:  commands,
			}
			err := i.Validate()
			if err == nil {
				return false
			}
			valErr, ok := err.(*ValidationError)
			return ok && valErr.Field == "commands"
		},
		gen.IntRange(0, 10),
	))

	properties.TestingRun(t)
}

// TestSessionCapacityProperty tests that Session.AddIssue() returns
// CapacityError when the session is at capacity.
func TestSessionCapacityProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Adding issue to full session returns CapacityError
	properties.Property("adding issue to full session returns CapacityError", prop.ForAll(
		func(issueTitle string) bool {
			if issueTitle == "" {
				return true // Skip empty titles
			}

			// Create a session at capacity
			session := &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    make([]Issue, MaxSessionIssues),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			// Fill with unique issues
			for i := 0; i < MaxSessionIssues; i++ {
				session.Issues[i] = Issue{
					Title:     "existing-issue-" + itoa(i),
					Symptom:   "symptom",
					RootCause: "cause",
					FixSteps:  []string{"fix"},
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			}

			// Try to add a new issue (not an update)
			newIssue := Issue{
				Title:     issueTitle,
				Symptom:   "new symptom",
				RootCause: "new cause",
				FixSteps:  []string{"new fix"},
			}

			// Check if this would be an update (same title as existing)
			for _, existing := range session.Issues {
				if existing.Title == issueTitle {
					return true // Skip - this would be an update, not a new issue
				}
			}

			err := session.AddIssue(newIssue)
			if err == nil {
				return false
			}
			_, ok := err.(*CapacityError)
			return ok
		},
		genBoundedString(1, 50),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Updating existing issue in full session succeeds
	properties.Property("updating existing issue in full session succeeds", prop.ForAll(
		func(issueIdx int) bool {
			// Create a session at capacity
			session := &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    make([]Issue, MaxSessionIssues),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			// Fill with unique issues
			for i := 0; i < MaxSessionIssues; i++ {
				session.Issues[i] = Issue{
					Title:     "existing-issue-" + itoa(i),
					Symptom:   "symptom",
					RootCause: "cause",
					FixSteps:  []string{"fix"},
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			}

			// Update an existing issue (should succeed)
			idx := issueIdx % MaxSessionIssues
			updateIssue := Issue{
				Title:     session.Issues[idx].Title, // Same title = update
				Symptom:   "updated symptom",
				RootCause: "updated cause",
				FixSteps:  []string{"updated fix"},
			}

			err := session.AddIssue(updateIssue)
			return err == nil
		},
		gen.IntRange(0, MaxSessionIssues-1),
	))

	// Feature: clean-12factor-refactor, Property 1: Entity Validation Consistency
	// Property: Session with capacity can add new issues
	properties.Property("session with capacity can add new issues", prop.ForAll(
		func(currentCount int, issueTitle string) bool {
			if issueTitle == "" || currentCount >= MaxSessionIssues {
				return true // Skip invalid inputs
			}

			session := &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    make([]Issue, currentCount),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			// Fill with unique issues
			for i := 0; i < currentCount; i++ {
				session.Issues[i] = Issue{
					Title:     "existing-issue-" + itoa(i),
					Symptom:   "symptom",
					RootCause: "cause",
					FixSteps:  []string{"fix"},
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}
			}

			// Check if this would be an update
			for _, existing := range session.Issues {
				if existing.Title == issueTitle {
					return true // Skip - this would be an update
				}
			}

			newIssue := Issue{
				Title:     issueTitle,
				Symptom:   "new symptom",
				RootCause: "new cause",
				FixSteps:  []string{"new fix"},
			}

			err := session.AddIssue(newIssue)
			return err == nil
		},
		gen.IntRange(0, MaxSessionIssues-1),
		genBoundedString(1, 50),
	))

	properties.TestingRun(t)
}

// Generator functions for property-based testing

// genContainerState generates random ContainerState values.
func genContainerState() gopter.Gen {
	return gen.OneConstOf(
		ContainerStateCreated,
		ContainerStateRunning,
		ContainerStatePaused,
		ContainerStateStopped,
		ContainerStateExited,
		ContainerStateRemoving,
		ContainerState(""),
	)
}

// genContainerMode generates random ContainerMode values.
func genContainerMode() gopter.Gen {
	return gen.OneConstOf(
		ContainerModeProd,
		ContainerModeDev,
		ContainerMode(""),
	)
}

// genContainer generates random Container instances.
func genContainer() gopter.Gen {
	return gopter.CombineGens(
		gen.AnyString(),     // ID
		gen.AnyString(),     // Name
		gen.AnyString(),     // Image
		genContainerState(), // State
		genContainerMode(),  // Mode
	).Map(func(vals []interface{}) Container {
		return Container{
			ID:        vals[0].(string),
			Name:      vals[1].(string),
			Image:     vals[2].(string),
			State:     vals[3].(ContainerState),
			Mode:      vals[4].(ContainerMode),
			CreatedAt: time.Now(),
		}
	})
}

// genLesson generates random Lesson instances with various valid and invalid states.
func genLesson() gopter.Gen {
	return gopter.CombineGens(
		gen.AnyString(),              // Title
		gen.AnyString(),              // Symptom
		gen.AnyString(),              // RootCause
		gen.SliceOf(gen.AnyString()), // Fix
		gen.SliceOf(gen.AnyString()), // Files
	).Map(func(vals []interface{}) Lesson {
		return Lesson{
			Title:     vals[0].(string),
			Symptom:   vals[1].(string),
			RootCause: vals[2].(string),
			Fix:       vals[3].([]string),
			Files:     vals[4].([]string),
		}
	})
}

// genIssue generates random Issue instances with various valid and invalid states.
func genIssue() gopter.Gen {
	return gopter.CombineGens(
		gen.AnyString(),              // Title
		gen.AnyString(),              // Symptom
		gen.AnyString(),              // RootCause
		gen.SliceOf(gen.AnyString()), // FixSteps
		gen.SliceOf(gen.AnyString()), // Files
		gen.SliceOf(gen.AnyString()), // Commands
	).Map(func(vals []interface{}) Issue {
		return Issue{
			Title:     vals[0].(string),
			Symptom:   vals[1].(string),
			RootCause: vals[2].(string),
			FixSteps:  vals[3].([]string),
			Files:     vals[4].([]string),
			Commands:  vals[5].([]string),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
	})
}

// genBoundedString generates strings with length between min and max.
func genBoundedString(minLen, maxLen int) gopter.Gen {
	return gen.IntRange(minLen, maxLen).FlatMap(func(length interface{}) gopter.Gen {
		return gen.SliceOfN(length.(int), gen.AlphaChar()).Map(func(chars []rune) string {
			return string(chars)
		})
	}, reflect.TypeOf(""))
}
