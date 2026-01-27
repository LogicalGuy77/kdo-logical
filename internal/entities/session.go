// Package entities contains domain models and business rules.
// This package has no external dependencies - only standard library imports.
package entities

import "time"

// Session represents an AI agent session context.
// Sessions are ephemeral containers for debugging issues that can be
// recalled after context compaction. Issues within a session can be
// promoted to Lessons for persistent team knowledge.
type Session struct {
	ID        string
	RepoKey   string
	Issues    []Issue
	CreatedAt time.Time
	UpdatedAt time.Time
}

// AddIssue adds or updates an issue in the session.
// If an issue with the same title exists, it updates the existing issue.
// Returns a CapacityError if the session has reached MaxSessionIssues
// and the issue is new (not an update).
func (s *Session) AddIssue(issue Issue) error {
	existing, idx := s.FindIssue(issue.Title)

	if existing != nil {
		return s.updateIssue(idx, issue)
	}

	return s.addNewIssue(issue)
}

// updateIssue updates an existing issue at the given index.
func (s *Session) updateIssue(idx int, issue Issue) error {
	// Preserve original creation time
	issue.CreatedAt = s.Issues[idx].CreatedAt
	issue.UpdatedAt = time.Now()
	s.Issues[idx] = issue
	s.UpdatedAt = time.Now()

	return nil
}

// addNewIssue adds a new issue to the session.
func (s *Session) addNewIssue(issue Issue) error {
	if len(s.Issues) >= MaxSessionIssues {
		return &CapacityError{
			Store:   "session",
			Current: len(s.Issues),
			Maximum: MaxSessionIssues,
		}
	}

	now := time.Now()
	issue.CreatedAt = now
	issue.UpdatedAt = now
	s.Issues = append(s.Issues, issue)
	s.UpdatedAt = now

	return nil
}

// FindIssue finds an issue by title.
// Returns a pointer to the issue and its index if found.
// Returns nil and -1 if no issue with the given title exists.
func (s *Session) FindIssue(title string) (issue *Issue, index int) {
	for i := range s.Issues {
		if s.Issues[i].Title == title {
			return &s.Issues[i], i
		}
	}

	return nil, -1
}

// RemoveIssue removes an issue by title.
// Returns a NotFoundError if no issue with the given title exists.
func (s *Session) RemoveIssue(title string) error {
	_, idx := s.FindIssue(title)
	if idx < 0 {
		return &NotFoundError{Title: title}
	}

	s.Issues = append(s.Issues[:idx], s.Issues[idx+1:]...)
	s.UpdatedAt = time.Now()

	return nil
}

// IssueCount returns the number of issues in the session.
func (s *Session) IssueCount() int {
	return len(s.Issues)
}

// HasCapacity returns true if the session can accept more issues.
func (s *Session) HasCapacity() bool {
	return len(s.Issues) < MaxSessionIssues
}

// Equal compares two Sessions for equality.
// Used primarily in tests to verify round-trip serialization.
// Note: Timestamps are compared for equality, not just presence.
func (s *Session) Equal(other *Session) bool {
	if s == nil || other == nil {
		return s == other
	}

	if s.ID != other.ID {
		return false
	}

	if s.RepoKey != other.RepoKey {
		return false
	}

	if !s.CreatedAt.Equal(other.CreatedAt) {
		return false
	}

	if !s.UpdatedAt.Equal(other.UpdatedAt) {
		return false
	}

	return s.issuesEqual(other.Issues)
}

// issuesEqual compares two issue slices for equality.
func (s *Session) issuesEqual(other []Issue) bool {
	if len(s.Issues) != len(other) {
		return false
	}

	for i := range s.Issues {
		if !s.Issues[i].Equal(&other[i]) {
			return false
		}
	}

	return true
}
