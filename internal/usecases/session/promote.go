// Package session provides use cases for session memory management.
// Use cases orchestrate domain entities and port interfaces to implement
// application-specific business logic, following CLEAN architecture principles.
package session

import (
	"fmt"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// PromoteInput is an alias for ports.SessionPromoteInput for backward compatibility.
type PromoteInput = ports.SessionPromoteInput

// PromoteOutput is an alias for ports.SessionPromoteOutput for backward compatibility.
type PromoteOutput = ports.SessionPromoteOutput

// PromoteUseCase handles promoting issues from session memory to lessons.
// It converts ephemeral debugging knowledge to persistent team knowledge.
type PromoteUseCase struct {
	sessionStorage ports.SessionStorage
	lessonStorage  ports.LessonStorage
}

// NewPromoteUseCase creates a new PromoteUseCase with the given dependencies.
// The sessionStorage handles session persistence operations.
// The lessonStorage handles lesson persistence operations.
func NewPromoteUseCase(
	sessionStorage ports.SessionStorage,
	lessonStorage ports.LessonStorage,
) *PromoteUseCase {
	return &PromoteUseCase{
		sessionStorage: sessionStorage,
		lessonStorage:  lessonStorage,
	}
}

// Execute promotes an issue from session memory to a permanent lesson.
// The method follows these steps:
// 1. Load the session from storage
// 2. Find the issue in the session by title
// 3. Convert the issue to a lesson using entity method
// 4. Add the lesson to lesson storage
// 5. Remove the issue from the session
// 6. Save the session to storage
// 7. Return the created lesson and updated session
//
// Returns PromoteOutput with the lesson and session, or an error if
// the issue is not found or storage operations fail.
func (uc *PromoteUseCase) Execute(input PromoteInput) (*PromoteOutput, error) {
	session, err := uc.loadSession()
	if err != nil {
		return nil, err
	}

	issue, err := uc.findIssue(session, input.Title)
	if err != nil {
		return nil, err
	}

	lesson := uc.convertToLesson(issue)

	if err := uc.addLesson(lesson); err != nil {
		return nil, err
	}

	if err := uc.removeIssue(session, input.Title); err != nil {
		return nil, err
	}

	if err := uc.saveSession(session); err != nil {
		return nil, err
	}

	return &PromoteOutput{Lesson: &lesson, Session: session}, nil
}

// loadSession retrieves the session from storage.
func (uc *PromoteUseCase) loadSession() (*entities.Session, error) {
	session, err := uc.sessionStorage.Load()
	if err != nil {
		return nil, fmt.Errorf("loading session: %w", err)
	}

	return session, nil
}

// findIssue finds an issue in the session by title.
func (uc *PromoteUseCase) findIssue(session *entities.Session, title string) (*entities.Issue, error) {
	issue, _ := session.FindIssue(title)
	if issue == nil {
		return nil, fmt.Errorf("finding issue: %w", &entities.NotFoundError{Title: title})
	}

	return issue, nil
}

// convertToLesson converts an issue to a lesson using the entity method.
func (uc *PromoteUseCase) convertToLesson(issue *entities.Issue) entities.Lesson {
	return issue.ToLesson()
}

// addLesson adds the lesson to lesson storage.
func (uc *PromoteUseCase) addLesson(lesson entities.Lesson) error {
	if err := uc.lessonStorage.Add(lesson); err != nil {
		return fmt.Errorf("adding lesson: %w", err)
	}

	return nil
}

// removeIssue removes the issue from the session.
func (uc *PromoteUseCase) removeIssue(session *entities.Session, title string) error {
	if err := session.RemoveIssue(title); err != nil {
		return fmt.Errorf("removing issue from session: %w", err)
	}

	return nil
}

// saveSession persists the session to storage.
func (uc *PromoteUseCase) saveSession(session *entities.Session) error {
	if err := uc.sessionStorage.Save(session); err != nil {
		return fmt.Errorf("saving session: %w", err)
	}

	return nil
}
