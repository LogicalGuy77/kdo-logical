// Package lesson provides use cases for lesson management.
// Use cases orchestrate domain entities and port interfaces to implement
// application-specific business logic, following CLEAN architecture principles.
package lesson

import (
	"fmt"

	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// RemoveInput is an alias for ports.LessonRemoveInput for backward compatibility.
type RemoveInput = ports.LessonRemoveInput

// RemoveOutput is an alias for ports.LessonRemoveOutput for backward compatibility.
type RemoveOutput = ports.LessonRemoveOutput

// RemoveUseCase handles removing lessons from storage.
// It finds and removes a lesson by title through the storage port.
type RemoveUseCase struct {
	storage ports.LessonStorage
}

// NewRemoveUseCase creates a new RemoveUseCase with the given dependencies.
// The storage handles lesson persistence operations.
func NewRemoveUseCase(storage ports.LessonStorage) *RemoveUseCase {
	return &RemoveUseCase{storage: storage}
}

// Execute removes a lesson from storage by title.
// The method follows these steps:
// 1. Validate the title is not empty
// 2. Remove the lesson from storage
// 3. Return the result
//
// Returns RemoveOutput with the removed title, or an error if the lesson
// is not found or storage fails.
func (uc *RemoveUseCase) Execute(input RemoveInput) (*RemoveOutput, error) {
	if err := uc.validateInput(input); err != nil {
		return nil, err
	}

	if err := uc.removeLesson(input.Title); err != nil {
		return nil, err
	}

	return &RemoveOutput{Title: input.Title, Removed: true}, nil
}

// validateInput validates the input parameters.
func (uc *RemoveUseCase) validateInput(input RemoveInput) error {
	if input.Title == "" {
		return fmt.Errorf("validating input: title cannot be empty")
	}

	return nil
}

// removeLesson removes the lesson from storage.
func (uc *RemoveUseCase) removeLesson(title string) error {
	if err := uc.storage.Remove(title); err != nil {
		return fmt.Errorf("removing lesson: %w", err)
	}

	return nil
}
