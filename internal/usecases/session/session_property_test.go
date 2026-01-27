//go:build property

// Package session provides use cases for session memory management.
// This file contains property-based tests for session use case orchestration.
package session

import (
	"reflect"
	"testing"
	"time"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
// Use cases correctly orchestrate domain operations:
// - RememberIssueUseCase validates and stores issues in session
// - PromoteIssueUseCase converts issues to lessons
//
// **Validates: Requirements 2.4, 2.5**

// propertyMockSessionStorage is a configurable mock for property testing.
// Named with "property" prefix to avoid conflicts with unit test mocks.
type propertyMockSessionStorage struct {
	// Session data
	session *entities.Session

	// Behavior configuration
	loadError error
	saveError error

	// Call tracking
	loadCalled   bool
	saveCalled   bool
	savedSession *entities.Session
}

func (m *propertyMockSessionStorage) Load() (*entities.Session, error) {
	m.loadCalled = true

	if m.loadError != nil {
		return nil, m.loadError
	}

	if m.session == nil {
		// Return empty session if none exists
		return &entities.Session{
			ID:        "test-session",
			RepoKey:   "test-repo",
			Issues:    []entities.Issue{},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}, nil
	}

	return m.session, nil
}

func (m *propertyMockSessionStorage) Save(session *entities.Session) error {
	m.saveCalled = true
	m.savedSession = session

	if m.saveError != nil {
		return m.saveError
	}

	m.session = session

	return nil
}

// propertyMockLessonStorage is a configurable mock for lesson storage.
type propertyMockLessonStorage struct {
	// Stored lessons
	lessons []entities.Lesson

	// Behavior configuration
	addError error

	// Call tracking
	addCalled bool
	addLesson entities.Lesson
}

func (m *propertyMockLessonStorage) Add(lesson entities.Lesson) error {
	m.addCalled = true
	m.addLesson = lesson

	if m.addError != nil {
		return m.addError
	}

	m.lessons = append(m.lessons, lesson)

	return nil
}

func (m *propertyMockLessonStorage) List() ([]entities.Lesson, error) {
	return m.lessons, nil
}

func (m *propertyMockLessonStorage) Remove(_ string) error {
	return nil
}

func (m *propertyMockLessonStorage) Find(_ string) ([]entities.Lesson, error) {
	return nil, nil
}

func (m *propertyMockLessonStorage) Stats() (ports.StorageStats, error) {
	return ports.StorageStats{}, nil
}

// TestRememberUseCaseOrchestrationProperty tests that RememberUseCase correctly
// orchestrates issue storage operations.
func TestRememberUseCaseOrchestrationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: For any valid RememberInput, RememberUseCase adds issue to session
	properties.Property("adds issue to session for valid input", prop.ForAll(
		func(input RememberInput) bool {
			// Skip invalid inputs
			if input.Title == "" || input.Symptom == "" || input.RootCause == "" || len(input.Fix) == 0 {
				return true
			}

			storage := &propertyMockSessionStorage{}
			uc := NewRememberUseCase(storage)

			output, err := uc.Execute(input)

			// Should succeed for valid input
			if err != nil {
				return false
			}

			// Should have called Load on storage
			if !storage.loadCalled {
				return false
			}

			// Should have called Save on storage
			if !storage.saveCalled {
				return false
			}

			// Output should contain the issue
			if output == nil || output.Issue == nil {
				return false
			}

			// Issue data should match input
			if output.Issue.Title != input.Title {
				return false
			}

			if output.Issue.Symptom != input.Symptom {
				return false
			}

			if output.Issue.RootCause != input.RootCause {
				return false
			}

			// Session should contain the issue
			if output.Session == nil {
				return false
			}

			found, _ := output.Session.FindIssue(input.Title)

			return found != nil
		},
		genValidRememberInput(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: For any invalid RememberInput, RememberUseCase returns a validation error
	properties.Property("returns validation error for invalid input", prop.ForAll(
		func(invalidType int) bool {
			storage := &propertyMockSessionStorage{}
			uc := NewRememberUseCase(storage)

			var input RememberInput
			switch invalidType % 4 {
			case 0:
				// Empty title
				input = RememberInput{
					SessionID: "session-1",
					RepoKey:   "repo-1",
					Title:     "",
					Symptom:   "Valid symptom",
					RootCause: "Valid root cause",
					Fix:       []string{"Step 1"},
				}
			case 1:
				// Empty symptom
				input = RememberInput{
					SessionID: "session-1",
					RepoKey:   "repo-1",
					Title:     "Valid title",
					Symptom:   "",
					RootCause: "Valid root cause",
					Fix:       []string{"Step 1"},
				}
			case 2:
				// Empty root cause
				input = RememberInput{
					SessionID: "session-1",
					RepoKey:   "repo-1",
					Title:     "Valid title",
					Symptom:   "Valid symptom",
					RootCause: "",
					Fix:       []string{"Step 1"},
				}
			case 3:
				// Empty fix steps
				input = RememberInput{
					SessionID: "session-1",
					RepoKey:   "repo-1",
					Title:     "Valid title",
					Symptom:   "Valid symptom",
					RootCause: "Valid root cause",
					Fix:       []string{},
				}
			}

			_, err := uc.Execute(input)

			// Should fail with error
			if err == nil {
				return false
			}

			// Should NOT have called Save on storage
			if storage.saveCalled {
				return false
			}

			return true
		},
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}

// TestPromoteUseCaseOrchestrationProperty tests that PromoteUseCase correctly
// orchestrates issue-to-lesson conversion operations.
func TestPromoteUseCaseOrchestrationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: PromoteUseCase converts issue to lesson with matching data
	properties.Property("converts issue to lesson with matching data", prop.ForAll(
		func(issue entities.Issue) bool {
			// Skip invalid issues
			if issue.Title == "" || issue.Symptom == "" || issue.RootCause == "" || len(issue.FixSteps) == 0 {
				return true
			}

			// Create session with the issue
			session := &entities.Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []entities.Issue{issue},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			sessionStorage := &propertyMockSessionStorage{session: session}
			lessonStorage := &propertyMockLessonStorage{}
			uc := NewPromoteUseCase(sessionStorage, lessonStorage)

			input := PromoteInput{
				SessionID: "test-session",
				RepoKey:   "test-repo",
				Title:     issue.Title,
			}

			output, err := uc.Execute(input)

			// Should succeed
			if err != nil {
				return false
			}

			// Should have called Add on lesson storage
			if !lessonStorage.addCalled {
				return false
			}

			// Output should contain the lesson
			if output == nil || output.Lesson == nil {
				return false
			}

			// Lesson data should match issue data
			if output.Lesson.Title != issue.Title {
				return false
			}

			if output.Lesson.Symptom != issue.Symptom {
				return false
			}

			if output.Lesson.RootCause != issue.RootCause {
				return false
			}

			return true
		},
		genValidIssue(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: PromoteUseCase removes issue from session after promotion
	properties.Property("removes issue from session after promotion", prop.ForAll(
		func(issue entities.Issue) bool {
			// Skip invalid issues
			if issue.Title == "" || issue.Symptom == "" || issue.RootCause == "" || len(issue.FixSteps) == 0 {
				return true
			}

			// Create session with the issue
			session := &entities.Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []entities.Issue{issue},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			sessionStorage := &propertyMockSessionStorage{session: session}
			lessonStorage := &propertyMockLessonStorage{}
			uc := NewPromoteUseCase(sessionStorage, lessonStorage)

			input := PromoteInput{
				SessionID: "test-session",
				RepoKey:   "test-repo",
				Title:     issue.Title,
			}

			output, err := uc.Execute(input)

			// Should succeed
			if err != nil {
				return false
			}

			// Should have called Save on session storage
			if !sessionStorage.saveCalled {
				return false
			}

			// Session should no longer contain the issue
			if output == nil || output.Session == nil {
				return false
			}

			found, _ := output.Session.FindIssue(issue.Title)

			return found == nil
		},
		genValidIssue(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: PromoteUseCase returns NotFoundError for non-existent issues
	properties.Property("returns NotFoundError for non-existent issues", prop.ForAll(
		func(title string) bool {
			if title == "" {
				return true // Skip empty titles
			}

			// Create empty session (no issues)
			session := &entities.Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []entities.Issue{},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			sessionStorage := &propertyMockSessionStorage{session: session}
			lessonStorage := &propertyMockLessonStorage{}
			uc := NewPromoteUseCase(sessionStorage, lessonStorage)

			input := PromoteInput{
				SessionID: "test-session",
				RepoKey:   "test-repo",
				Title:     title,
			}

			_, err := uc.Execute(input)

			// Should fail with error
			if err == nil {
				return false
			}

			// Should NOT have called Add on lesson storage
			if lessonStorage.addCalled {
				return false
			}

			return true
		},
		genNonEmptyString(),
	))

	properties.TestingRun(t)
}

// Generator functions for property-based testing

// genValidRememberInput generates valid RememberInput instances.
func genValidRememberInput() gopter.Gen {
	return gopter.CombineGens(
		genShortString(1, 20),  // SessionID
		genShortString(1, 20),  // RepoKey
		genShortString(1, 50),  // Title
		genShortString(1, 100), // Symptom
		genShortString(1, 50),  // RootCause
		genFixSteps(),          // Fix
		genFilesList(),         // Files
	).Map(func(vals []interface{}) RememberInput {
		return RememberInput{
			SessionID: vals[0].(string),
			RepoKey:   vals[1].(string),
			Title:     vals[2].(string),
			Symptom:   vals[3].(string),
			RootCause: vals[4].(string),
			Fix:       vals[5].([]string),
			Files:     vals[6].([]string),
		}
	})
}

// genValidIssue generates valid Issue instances.
func genValidIssue() gopter.Gen {
	return gopter.CombineGens(
		genShortString(1, 50),  // Title
		genShortString(1, 100), // Symptom
		genShortString(1, 50),  // RootCause
		genFixSteps(),          // FixSteps
		genFilesList(),         // Files
	).Map(func(vals []interface{}) entities.Issue {
		now := time.Now()

		return entities.Issue{
			Title:     vals[0].(string),
			Symptom:   vals[1].(string),
			RootCause: vals[2].(string),
			FixSteps:  vals[3].([]string),
			Files:     vals[4].([]string),
			CreatedAt: now,
			UpdatedAt: now,
		}
	})
}

// genShortString generates strings within a length range.
func genShortString(minLen, maxLen int) gopter.Gen {
	return gen.IntRange(minLen, maxLen).FlatMap(func(length interface{}) gopter.Gen {
		return gen.SliceOfN(length.(int), gen.AlphaNumChar()).Map(func(chars []rune) string {
			return string(chars)
		})
	}, reflect.TypeOf(""))
}

// genNonEmptyString generates non-empty strings.
func genNonEmptyString() gopter.Gen {
	return genShortString(1, 30)
}

// genFixSteps generates valid fix steps (1-6 items).
func genFixSteps() gopter.Gen {
	return gen.IntRange(1, 3).FlatMap(func(count interface{}) gopter.Gen {
		return gen.SliceOfN(count.(int), genShortString(1, 50))
	}, reflect.TypeOf([]string{}))
}

// genFilesList generates optional file paths (0-5 items).
func genFilesList() gopter.Gen {
	return gen.IntRange(0, 3).FlatMap(func(count interface{}) gopter.Gen {
		return gen.SliceOfN(count.(int), genShortString(1, 30))
	}, reflect.TypeOf([]string{}))
}
