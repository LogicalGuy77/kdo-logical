// Package session provides use cases for session memory management.
// Use cases orchestrate domain entities and port interfaces to implement
// application-specific business logic, following CLEAN architecture principles.
package session

import (
	"fmt"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// RememberInput is an alias for ports.SessionRememberInput for backward compatibility.
type RememberInput = ports.SessionRememberInput

// RememberOutput is an alias for ports.SessionRememberOutput for backward compatibility.
type RememberOutput = ports.SessionRememberOutput

// RememberUseCase handles storing issues in session memory.
// It validates the issue data and persists it through the storage port.
type RememberUseCase struct {
	storage ports.SessionStorage
}

// NewRememberUseCase creates a new RememberUseCase with the given dependencies.
// The storage handles session persistence operations.
func NewRememberUseCase(storage ports.SessionStorage) *RememberUseCase {
	return &RememberUseCase{storage: storage}
}

// Execute stores an issue in session memory after validation.
// The method follows these steps:
// 1. Load the session from storage
// 2. Create a new Issue entity from the input
// 3. Validate the issue using entity validation rules
// 4. Add the issue to the session
// 5. Save the session to storage
// 6. Return the created issue and updated session
//
// Returns RememberOutput with the issue and session, or an error if
// validation or storage fails.
func (uc *RememberUseCase) Execute(input RememberInput) (*RememberOutput, error) {
	session, err := uc.loadSession()
	if err != nil {
		return nil, err
	}

	issue := uc.buildIssue(input)

	if err := uc.validateIssue(issue); err != nil {
		return nil, err
	}

	if err := uc.addIssueToSession(session, issue); err != nil {
		return nil, err
	}

	if err := uc.saveSession(session); err != nil {
		return nil, err
	}

	return &RememberOutput{Issue: issue, Session: session}, nil
}

// loadSession retrieves the session from storage.
func (uc *RememberUseCase) loadSession() (*entities.Session, error) {
	session, err := uc.storage.Load()
	if err != nil {
		return nil, fmt.Errorf("loading session: %w", err)
	}

	return session, nil
}

// buildIssue creates an Issue entity from the input parameters.
func (uc *RememberUseCase) buildIssue(input RememberInput) *entities.Issue {
	return &entities.Issue{
		Title:     input.Title,
		Symptom:   input.Symptom,
		RootCause: input.RootCause,
		FixSteps:  input.Fix,
		Files:     input.Files,
	}
}

// validateIssue validates the issue using entity validation rules.
func (uc *RememberUseCase) validateIssue(issue *entities.Issue) error {
	if err := issue.Validate(); err != nil {
		return fmt.Errorf("validating issue: %w", err)
	}

	return nil
}

// addIssueToSession adds the issue to the session.
func (uc *RememberUseCase) addIssueToSession(session *entities.Session, issue *entities.Issue) error {
	if err := session.AddIssue(*issue); err != nil {
		return fmt.Errorf("adding issue to session: %w", err)
	}

	return nil
}

// saveSession persists the session to storage.
func (uc *RememberUseCase) saveSession(session *entities.Session) error {
	if err := uc.storage.Save(session); err != nil {
		return fmt.Errorf("saving session: %w", err)
	}

	return nil
}
