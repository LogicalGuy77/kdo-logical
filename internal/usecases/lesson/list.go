// Package lesson provides use cases for lesson management.
// Use cases orchestrate domain entities and port interfaces to implement
// application-specific business logic, following CLEAN architecture principles.
package lesson

import (
	"fmt"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// ListInput is an alias for ports.LessonListInput for backward compatibility.
type ListInput = ports.LessonListInput

// ListOutput is an alias for ports.LessonListOutput for backward compatibility.
type ListOutput = ports.LessonListOutput

// ListUseCase handles listing lessons from storage.
// It retrieves lessons from the storage port, optionally filtering by query.
type ListUseCase struct {
	storage ports.LessonStorage
}

// NewListUseCase creates a new ListUseCase with the given dependencies.
// The storage handles lesson persistence operations.
func NewListUseCase(storage ports.LessonStorage) *ListUseCase {
	return &ListUseCase{storage: storage}
}

// Execute lists lessons from storage based on the input parameters.
// The method follows these steps:
// 1. If Query is provided, search lessons using storage.Find()
// 2. If Query is empty, retrieve all lessons using storage.List()
// 3. Return the list of lessons
//
// Returns ListOutput with the lessons, or an error if the storage operation fails.
func (uc *ListUseCase) Execute(input ListInput) (*ListOutput, error) {
	lessons, err := uc.fetchLessons(input.Query)
	if err != nil {
		return nil, err
	}

	return &ListOutput{Lessons: lessons}, nil
}

// fetchLessons retrieves lessons from storage based on the query.
func (uc *ListUseCase) fetchLessons(query string) ([]entities.Lesson, error) {
	if query != "" {
		return uc.findLessons(query)
	}

	return uc.listAllLessons()
}

// findLessons searches for lessons matching the query.
func (uc *ListUseCase) findLessons(query string) ([]entities.Lesson, error) {
	lessons, err := uc.storage.Find(query)
	if err != nil {
		return nil, fmt.Errorf("finding lessons: %w", err)
	}

	return lessons, nil
}

// listAllLessons retrieves all lessons from storage.
func (uc *ListUseCase) listAllLessons() ([]entities.Lesson, error) {
	lessons, err := uc.storage.List()
	if err != nil {
		return nil, fmt.Errorf("listing lessons: %w", err)
	}

	return lessons, nil
}
