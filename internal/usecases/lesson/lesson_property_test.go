//go:build property

// Package lesson provides use cases for lesson management.
// This file contains property-based tests for lesson use case orchestration.
package lesson

import (
	"reflect"
	"strings"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
// Use cases correctly orchestrate domain operations:
// - AddLessonUseCase validates and stores lessons
// - ListLessonsUseCase returns lessons based on query
//
// **Validates: Requirements 2.4, 2.5**

// propertyMockLessonStorage is a configurable mock for property testing.
// Named with "property" prefix to avoid conflicts with unit test mocks.
type propertyMockLessonStorage struct {
	// Stored lessons
	lessons []entities.Lesson

	// Behavior configuration
	addError  error
	listError error
	findError error

	// Call tracking
	addCalled    bool
	addLesson    entities.Lesson
	listCalled   bool
	findCalled   bool
	findQuery    string
	removeCalled bool
	removeTitle  string
	statsCalled  bool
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
	m.listCalled = true

	if m.listError != nil {
		return nil, m.listError
	}

	return m.lessons, nil
}

func (m *propertyMockLessonStorage) Remove(title string) error {
	m.removeCalled = true
	m.removeTitle = title

	return nil
}

func (m *propertyMockLessonStorage) Find(query string) ([]entities.Lesson, error) {
	m.findCalled = true
	m.findQuery = query

	if m.findError != nil {
		return nil, m.findError
	}

	// Simple substring matching for testing
	var results []entities.Lesson
	for _, lesson := range m.lessons {
		if strings.Contains(strings.ToLower(lesson.Title), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(lesson.Symptom), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(lesson.RootCause), strings.ToLower(query)) {
			results = append(results, lesson)
		}
	}

	return results, nil
}

func (m *propertyMockLessonStorage) Stats() (ports.StorageStats, error) {
	m.statsCalled = true

	return ports.StorageStats{
		LessonCount: len(m.lessons),
		MaxLessons:  entities.MaxRepoLessons,
	}, nil
}

// TestAddUseCaseOrchestrationProperty tests that AddUseCase correctly
// orchestrates lesson creation operations.
func TestAddUseCaseOrchestrationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: For any valid AddInput, AddUseCase creates a lesson with matching data
	properties.Property("creates lesson with matching data for valid input", prop.ForAll(
		func(input AddInput) bool {
			// Skip invalid inputs - they should fail validation
			if input.Title == "" || input.Symptom == "" || input.RootCause == "" || len(input.Fix) == 0 {
				return true
			}

			storage := &propertyMockLessonStorage{}
			uc := NewAddUseCase(storage)

			output, err := uc.Execute(input)

			// Should succeed for valid input
			if err != nil {
				return false
			}

			// Should have called Add on storage
			if !storage.addCalled {
				return false
			}

			// Output should contain the lesson
			if output == nil || output.Lesson == nil {
				return false
			}

			// Lesson data should match input
			if output.Lesson.Title != input.Title {
				return false
			}

			if output.Lesson.Symptom != input.Symptom {
				return false
			}

			if output.Lesson.RootCause != input.RootCause {
				return false
			}

			return true
		},
		genValidAddInput(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: For any invalid AddInput, AddUseCase returns a validation error
	properties.Property("returns validation error for invalid input", prop.ForAll(
		func(invalidType int) bool {
			storage := &propertyMockLessonStorage{}
			uc := NewAddUseCase(storage)

			var input AddInput
			switch invalidType % 4 {
			case 0:
				// Empty title
				input = AddInput{
					Title:     "",
					Symptom:   "Valid symptom",
					RootCause: "Valid root cause",
					Fix:       []string{"Step 1"},
				}
			case 1:
				// Empty symptom
				input = AddInput{
					Title:     "Valid title",
					Symptom:   "",
					RootCause: "Valid root cause",
					Fix:       []string{"Step 1"},
				}
			case 2:
				// Empty root cause
				input = AddInput{
					Title:     "Valid title",
					Symptom:   "Valid symptom",
					RootCause: "",
					Fix:       []string{"Step 1"},
				}
			case 3:
				// Empty fix steps
				input = AddInput{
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

			// Should NOT have called Add on storage
			if storage.addCalled {
				return false
			}

			return true
		},
		gen.IntRange(0, 100),
	))

	properties.TestingRun(t)
}

// TestListUseCaseOrchestrationProperty tests that ListUseCase correctly
// orchestrates lesson listing operations.
func TestListUseCaseOrchestrationProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: ListUseCase returns all lessons when query is empty
	properties.Property("returns all lessons when query is empty", prop.ForAll(
		func(lessons []entities.Lesson) bool {
			storage := &propertyMockLessonStorage{
				lessons: lessons,
			}
			uc := NewListUseCase(storage)

			input := ListInput{Query: ""}
			output, err := uc.Execute(input)

			// Should succeed
			if err != nil {
				return false
			}

			// Should have called List on storage
			if !storage.listCalled {
				return false
			}

			// Should NOT have called Find
			if storage.findCalled {
				return false
			}

			// Should return all lessons
			if output == nil {
				return false
			}

			return len(output.Lessons) == len(lessons)
		},
		genLessonSlice(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: ListUseCase returns filtered lessons when query is provided
	properties.Property("returns filtered lessons when query is provided", prop.ForAll(
		func(query string) bool {
			if query == "" {
				return true // Skip empty queries
			}

			// Create lessons with known content
			lessons := []entities.Lesson{
				{
					Title:     "Database connection issue",
					Symptom:   "Connection timeout",
					RootCause: "Pool exhausted",
					Fix:       []string{"Increase pool size"},
				},
				{
					Title:     "API rate limiting",
					Symptom:   "429 errors",
					RootCause: "Too many requests",
					Fix:       []string{"Add backoff"},
				},
			}

			storage := &propertyMockLessonStorage{
				lessons: lessons,
			}
			uc := NewListUseCase(storage)

			input := ListInput{Query: query}
			output, err := uc.Execute(input)

			// Should succeed
			if err != nil {
				return false
			}

			// Should have called Find on storage
			if !storage.findCalled {
				return false
			}

			// Should have passed the query
			if storage.findQuery != query {
				return false
			}

			// Should NOT have called List
			if storage.listCalled {
				return false
			}

			// Output should not be nil
			return output != nil
		},
		genNonEmptyString(),
	))

	// Feature: clean-12factor-refactor, Property 3: Use Case Orchestration Correctness
	// Property: ListUseCase returns domain entities
	properties.Property("returns domain entities", prop.ForAll(
		func(lessons []entities.Lesson) bool {
			storage := &propertyMockLessonStorage{
				lessons: lessons,
			}
			uc := NewListUseCase(storage)

			input := ListInput{Query: ""}
			output, err := uc.Execute(input)

			if err != nil {
				return false
			}

			if output == nil {
				return false
			}

			// All returned items must be valid Lesson entities
			for _, lesson := range output.Lessons {
				if lesson.Title == "" {
					return false
				}
			}

			return true
		},
		genLessonSlice(),
	))

	properties.TestingRun(t)
}

// Generator functions for property-based testing

// genValidAddInput generates valid AddInput instances.
func genValidAddInput() gopter.Gen {
	return gopter.CombineGens(
		genShortString(1, 50),  // Title
		genShortString(1, 100), // Symptom
		genShortString(1, 50),  // RootCause
		genFixSteps(),          // Fix
		genFilesList(),         // Files
	).Map(func(vals []interface{}) AddInput {
		return AddInput{
			Title:     vals[0].(string),
			Symptom:   vals[1].(string),
			RootCause: vals[2].(string),
			Fix:       vals[3].([]string),
			Files:     vals[4].([]string),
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

// genLessonSlice generates slices of valid Lesson entities.
func genLessonSlice() gopter.Gen {
	return gen.IntRange(0, 5).FlatMap(func(count interface{}) gopter.Gen {
		return gen.SliceOfN(count.(int), genLesson())
	}, reflect.TypeOf([]entities.Lesson{}))
}

// genLesson generates valid Lesson instances.
func genLesson() gopter.Gen {
	return gopter.CombineGens(
		genShortString(1, 50),  // Title
		genShortString(1, 100), // Symptom
		genShortString(1, 50),  // RootCause
		genFixSteps(),          // Fix
		genFilesList(),         // Files
	).Map(func(vals []interface{}) entities.Lesson {
		return entities.Lesson{
			Title:     vals[0].(string),
			Symptom:   vals[1].(string),
			RootCause: vals[2].(string),
			Fix:       vals[3].([]string),
			Files:     vals[4].([]string),
		}
	})
}
