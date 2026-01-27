// Package lesson provides use cases for lesson management.
// Use cases orchestrate domain entities and port interfaces to implement
// application-specific business logic, following CLEAN architecture principles.
package lesson

import (
	"fmt"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// AddInput is an alias for ports.LessonAddInput for backward compatibility.
type AddInput = ports.LessonAddInput

// AddOutput is an alias for ports.LessonAddOutput for backward compatibility.
type AddOutput = ports.LessonAddOutput

// AddUseCase handles adding lessons to storage.
// It validates the lesson data and persists it through the storage port.
type AddUseCase struct {
	storage ports.LessonStorage
}

// NewAddUseCase creates a new AddUseCase with the given dependencies.
// The storage handles lesson persistence operations.
func NewAddUseCase(storage ports.LessonStorage) *AddUseCase {
	return &AddUseCase{storage: storage}
}

// Execute adds a lesson to storage after validation.
// The method follows these steps:
// 1. Create a new Lesson entity from the input
// 2. Validate the lesson using entity validation rules
// 3. Add the lesson to storage
// 4. Return the created lesson
//
// Returns AddOutput with the created lesson, or an error if validation
// or storage fails.
func (uc *AddUseCase) Execute(input AddInput) (*AddOutput, error) {
	lesson := uc.buildLesson(input)

	if err := uc.validateLesson(lesson); err != nil {
		return nil, err
	}

	if err := uc.storeLesson(lesson); err != nil {
		return nil, err
	}

	return &AddOutput{Lesson: lesson}, nil
}

// buildLesson creates a Lesson entity from the input parameters.
func (uc *AddUseCase) buildLesson(input AddInput) *entities.Lesson {
	return &entities.Lesson{
		Title:     input.Title,
		Symptom:   input.Symptom,
		RootCause: input.RootCause,
		Fix:       input.Fix,
		Files:     input.Files,
	}
}

// validateLesson validates the lesson using entity validation rules.
func (uc *AddUseCase) validateLesson(lesson *entities.Lesson) error {
	if err := lesson.Validate(); err != nil {
		return fmt.Errorf("validating lesson: %w", err)
	}

	return nil
}

// storeLesson persists the lesson to storage.
func (uc *AddUseCase) storeLesson(lesson *entities.Lesson) error {
	if err := uc.storage.Add(*lesson); err != nil {
		return fmt.Errorf("storing lesson: %w", err)
	}

	return nil
}
