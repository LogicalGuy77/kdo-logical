package entities

import (
	"testing"
	"time"
)

func TestSession_AddIssue_NewIssue(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:        "test-session",
		RepoKey:   "test-repo",
		Issues:    []Issue{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	issue := Issue{
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "Test cause",
		FixSteps:  []string{"Step 1"},
	}

	err := session.AddIssue(issue)
	if err != nil {
		t.Errorf("AddIssue() error = %v, want nil", err)
	}

	if len(session.Issues) != 1 {
		t.Errorf("AddIssue() issues count = %d, want 1", len(session.Issues))
	}

	if session.Issues[0].Title != "Test Issue" {
		t.Errorf("AddIssue() title = %q, want %q", session.Issues[0].Title, "Test Issue")
	}
}

func TestSession_AddIssue_UpdateExisting(t *testing.T) {
	t.Parallel()

	now := time.Now()
	originalCreatedAt := now.Add(-time.Hour)

	session := &Session{
		ID:      "test-session",
		RepoKey: "test-repo",
		Issues: []Issue{
			{
				Title:     "Existing Issue",
				Symptom:   "Original symptom",
				RootCause: "Original cause",
				FixSteps:  []string{"Original step"},
				CreatedAt: originalCreatedAt,
				UpdatedAt: originalCreatedAt,
			},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	updatedIssue := Issue{
		Title:     "Existing Issue",
		Symptom:   "Updated symptom",
		RootCause: "Updated cause",
		FixSteps:  []string{"Updated step"},
	}

	err := session.AddIssue(updatedIssue)
	if err != nil {
		t.Errorf("AddIssue() error = %v, want nil", err)
	}

	if len(session.Issues) != 1 {
		t.Errorf("AddIssue() issues count = %d, want 1", len(session.Issues))
	}

	if session.Issues[0].Symptom != "Updated symptom" {
		t.Errorf("AddIssue() symptom = %q, want %q", session.Issues[0].Symptom, "Updated symptom")
	}

	// CreatedAt should be preserved
	if !session.Issues[0].CreatedAt.Equal(originalCreatedAt) {
		t.Errorf("AddIssue() CreatedAt = %v, want %v", session.Issues[0].CreatedAt, originalCreatedAt)
	}

	// UpdatedAt should be updated
	if session.Issues[0].UpdatedAt.Equal(originalCreatedAt) {
		t.Error("AddIssue() UpdatedAt should be updated")
	}
}

func TestSession_AddIssue_CapacityError(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:        "test-session",
		RepoKey:   "test-repo",
		Issues:    make([]Issue, MaxSessionIssues),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Fill with valid issues
	for i := 0; i < MaxSessionIssues; i++ {
		session.Issues[i] = Issue{
			Title:     "Issue " + itoa(i),
			Symptom:   "Symptom",
			RootCause: "Cause",
			FixSteps:  []string{"Fix"},
		}
	}

	newIssue := Issue{
		Title:     "New Issue",
		Symptom:   "New symptom",
		RootCause: "New cause",
		FixSteps:  []string{"New step"},
	}

	err := session.AddIssue(newIssue)
	if err == nil {
		t.Error("AddIssue() error = nil, want CapacityError")
		return
	}

	capErr, ok := err.(*CapacityError)
	if !ok {
		t.Errorf("AddIssue() error type = %T, want *CapacityError", err)
		return
	}

	if capErr.Store != "session" {
		t.Errorf("CapacityError.Store = %q, want %q", capErr.Store, "session")
	}

	if capErr.Current != MaxSessionIssues {
		t.Errorf("CapacityError.Current = %d, want %d", capErr.Current, MaxSessionIssues)
	}

	if capErr.Maximum != MaxSessionIssues {
		t.Errorf("CapacityError.Maximum = %d, want %d", capErr.Maximum, MaxSessionIssues)
	}
}

func TestSession_AddIssue_UpdateAtCapacity(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:        "test-session",
		RepoKey:   "test-repo",
		Issues:    make([]Issue, MaxSessionIssues),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Fill with valid issues
	for i := 0; i < MaxSessionIssues; i++ {
		session.Issues[i] = Issue{
			Title:     "Issue " + itoa(i),
			Symptom:   "Symptom",
			RootCause: "Cause",
			FixSteps:  []string{"Fix"},
		}
	}

	// Update an existing issue should succeed even at capacity
	updatedIssue := Issue{
		Title:     "Issue 0",
		Symptom:   "Updated symptom",
		RootCause: "Updated cause",
		FixSteps:  []string{"Updated fix"},
	}

	err := session.AddIssue(updatedIssue)
	if err != nil {
		t.Errorf("AddIssue() error = %v, want nil (update should succeed at capacity)", err)
	}

	if session.Issues[0].Symptom != "Updated symptom" {
		t.Errorf("AddIssue() symptom = %q, want %q", session.Issues[0].Symptom, "Updated symptom")
	}
}

func TestSession_FindIssue_Found(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:      "test-session",
		RepoKey: "test-repo",
		Issues: []Issue{
			{Title: "First Issue", Symptom: "S1", RootCause: "C1", FixSteps: []string{"F1"}},
			{Title: "Second Issue", Symptom: "S2", RootCause: "C2", FixSteps: []string{"F2"}},
			{Title: "Third Issue", Symptom: "S3", RootCause: "C3", FixSteps: []string{"F3"}},
		},
	}

	tests := []struct {
		name          string
		title         string
		expectedIdx   int
		expectedTitle string
	}{
		{"find first", "First Issue", 0, "First Issue"},
		{"find second", "Second Issue", 1, "Second Issue"},
		{"find third", "Third Issue", 2, "Third Issue"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			issue, idx := session.FindIssue(tt.title)

			if idx != tt.expectedIdx {
				t.Errorf("FindIssue() idx = %d, want %d", idx, tt.expectedIdx)
			}

			if issue == nil {
				t.Error("FindIssue() issue = nil, want non-nil")
				return
			}

			if issue.Title != tt.expectedTitle {
				t.Errorf("FindIssue() title = %q, want %q", issue.Title, tt.expectedTitle)
			}
		})
	}
}

func TestSession_FindIssue_NotFound(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:      "test-session",
		RepoKey: "test-repo",
		Issues: []Issue{
			{Title: "Existing Issue", Symptom: "S", RootCause: "C", FixSteps: []string{"F"}},
		},
	}

	issue, idx := session.FindIssue("Non-existent Issue")

	if idx != -1 {
		t.Errorf("FindIssue() idx = %d, want -1", idx)
	}

	if issue != nil {
		t.Errorf("FindIssue() issue = %v, want nil", issue)
	}
}

func TestSession_FindIssue_EmptySession(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:      "test-session",
		RepoKey: "test-repo",
		Issues:  []Issue{},
	}

	issue, idx := session.FindIssue("Any Issue")

	if idx != -1 {
		t.Errorf("FindIssue() idx = %d, want -1", idx)
	}

	if issue != nil {
		t.Errorf("FindIssue() issue = %v, want nil", issue)
	}
}

func TestSession_RemoveIssue_Success(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:      "test-session",
		RepoKey: "test-repo",
		Issues: []Issue{
			{Title: "First Issue", Symptom: "S1", RootCause: "C1", FixSteps: []string{"F1"}},
			{Title: "Second Issue", Symptom: "S2", RootCause: "C2", FixSteps: []string{"F2"}},
			{Title: "Third Issue", Symptom: "S3", RootCause: "C3", FixSteps: []string{"F3"}},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tests := []struct {
		name           string
		titleToRemove  string
		expectedCount  int
		remainingFirst string
	}{
		{"remove middle", "Second Issue", 2, "First Issue"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fresh copy for each test
			sessionCopy := &Session{
				ID:      session.ID,
				RepoKey: session.RepoKey,
				Issues:  make([]Issue, len(session.Issues)),
			}
			copy(sessionCopy.Issues, session.Issues)

			err := sessionCopy.RemoveIssue(tt.titleToRemove)
			if err != nil {
				t.Errorf("RemoveIssue() error = %v, want nil", err)
				return
			}

			if len(sessionCopy.Issues) != tt.expectedCount {
				t.Errorf("RemoveIssue() issues count = %d, want %d", len(sessionCopy.Issues), tt.expectedCount)
			}

			// Verify the removed issue is gone
			issue, _ := sessionCopy.FindIssue(tt.titleToRemove)
			if issue != nil {
				t.Errorf("RemoveIssue() issue still found after removal")
			}
		})
	}
}

func TestSession_RemoveIssue_First(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:      "test-session",
		RepoKey: "test-repo",
		Issues: []Issue{
			{Title: "First Issue", Symptom: "S1", RootCause: "C1", FixSteps: []string{"F1"}},
			{Title: "Second Issue", Symptom: "S2", RootCause: "C2", FixSteps: []string{"F2"}},
		},
	}

	err := session.RemoveIssue("First Issue")
	if err != nil {
		t.Errorf("RemoveIssue() error = %v, want nil", err)
	}

	if len(session.Issues) != 1 {
		t.Errorf("RemoveIssue() issues count = %d, want 1", len(session.Issues))
	}

	if session.Issues[0].Title != "Second Issue" {
		t.Errorf("RemoveIssue() remaining title = %q, want %q", session.Issues[0].Title, "Second Issue")
	}
}

func TestSession_RemoveIssue_Last(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:      "test-session",
		RepoKey: "test-repo",
		Issues: []Issue{
			{Title: "First Issue", Symptom: "S1", RootCause: "C1", FixSteps: []string{"F1"}},
			{Title: "Second Issue", Symptom: "S2", RootCause: "C2", FixSteps: []string{"F2"}},
		},
	}

	err := session.RemoveIssue("Second Issue")
	if err != nil {
		t.Errorf("RemoveIssue() error = %v, want nil", err)
	}

	if len(session.Issues) != 1 {
		t.Errorf("RemoveIssue() issues count = %d, want 1", len(session.Issues))
	}

	if session.Issues[0].Title != "First Issue" {
		t.Errorf("RemoveIssue() remaining title = %q, want %q", session.Issues[0].Title, "First Issue")
	}
}

func TestSession_RemoveIssue_NotFound(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:      "test-session",
		RepoKey: "test-repo",
		Issues: []Issue{
			{Title: "Existing Issue", Symptom: "S", RootCause: "C", FixSteps: []string{"F"}},
		},
	}

	err := session.RemoveIssue("Non-existent Issue")
	if err == nil {
		t.Error("RemoveIssue() error = nil, want NotFoundError")
		return
	}

	notFoundErr, ok := err.(*NotFoundError)
	if !ok {
		t.Errorf("RemoveIssue() error type = %T, want *NotFoundError", err)
		return
	}

	if notFoundErr.Title != "Non-existent Issue" {
		t.Errorf("NotFoundError.Title = %q, want %q", notFoundErr.Title, "Non-existent Issue")
	}
}

func TestSession_RemoveIssue_EmptySession(t *testing.T) {
	t.Parallel()

	session := &Session{
		ID:      "test-session",
		RepoKey: "test-repo",
		Issues:  []Issue{},
	}

	err := session.RemoveIssue("Any Issue")
	if err == nil {
		t.Error("RemoveIssue() error = nil, want NotFoundError")
		return
	}

	_, ok := err.(*NotFoundError)
	if !ok {
		t.Errorf("RemoveIssue() error type = %T, want *NotFoundError", err)
	}
}

func TestSession_IssueCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		issues   []Issue
		expected int
	}{
		{"empty session", []Issue{}, 0},
		{"nil issues", nil, 0},
		{"one issue", []Issue{{Title: "T", Symptom: "S", RootCause: "C", FixSteps: []string{"F"}}}, 1},
		{"multiple issues", []Issue{
			{Title: "T1", Symptom: "S1", RootCause: "C1", FixSteps: []string{"F1"}},
			{Title: "T2", Symptom: "S2", RootCause: "C2", FixSteps: []string{"F2"}},
			{Title: "T3", Symptom: "S3", RootCause: "C3", FixSteps: []string{"F3"}},
		}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			session := &Session{Issues: tt.issues}

			if got := session.IssueCount(); got != tt.expected {
				t.Errorf("IssueCount() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestSession_HasCapacity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		issueCount int
		expected   bool
	}{
		{"empty session", 0, true},
		{"one issue", 1, true},
		{"one below max", MaxSessionIssues - 1, true},
		{"at max", MaxSessionIssues, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			session := &Session{Issues: make([]Issue, tt.issueCount)}

			if got := session.HasCapacity(); got != tt.expected {
				t.Errorf("HasCapacity() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestSession_Equal(t *testing.T) {
	t.Parallel()

	now := time.Now()
	later := now.Add(time.Hour)

	tests := []struct {
		name     string
		session  *Session
		other    *Session
		expected bool
	}{
		{
			name:     "both nil returns true",
			session:  nil,
			other:    nil,
			expected: true,
		},
		{
			name:     "first nil returns false",
			session:  nil,
			other:    &Session{ID: "test"},
			expected: false,
		},
		{
			name:     "second nil returns false",
			session:  &Session{ID: "test"},
			other:    nil,
			expected: false,
		},
		{
			name: "identical sessions returns true",
			session: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []Issue{{Title: "T", Symptom: "S", RootCause: "C", FixSteps: []string{"F"}, CreatedAt: now, UpdatedAt: now}},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []Issue{{Title: "T", Symptom: "S", RootCause: "C", FixSteps: []string{"F"}, CreatedAt: now, UpdatedAt: now}},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: true,
		},
		{
			name: "different ID returns false",
			session: &Session{
				ID:        "session-a",
				RepoKey:   "test-repo",
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Session{
				ID:        "session-b",
				RepoKey:   "test-repo",
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different RepoKey returns false",
			session: &Session{
				ID:        "test-session",
				RepoKey:   "repo-a",
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Session{
				ID:        "test-session",
				RepoKey:   "repo-b",
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different CreatedAt returns false",
			session: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				CreatedAt: later,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different UpdatedAt returns false",
			session: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				CreatedAt: now,
				UpdatedAt: later,
			},
			expected: false,
		},
		{
			name: "different issue count returns false",
			session: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []Issue{{Title: "T", Symptom: "S", RootCause: "C", FixSteps: []string{"F"}, CreatedAt: now, UpdatedAt: now}},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []Issue{},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different issue content returns false",
			session: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []Issue{{Title: "Title A", Symptom: "S", RootCause: "C", FixSteps: []string{"F"}, CreatedAt: now, UpdatedAt: now}},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []Issue{{Title: "Title B", Symptom: "S", RootCause: "C", FixSteps: []string{"F"}, CreatedAt: now, UpdatedAt: now}},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "both empty issues returns true",
			session: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []Issue{},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []Issue{},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: true,
		},
		{
			name: "nil vs empty issues returns true",
			session: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    nil,
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Session{
				ID:        "test-session",
				RepoKey:   "test-repo",
				Issues:    []Issue{},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.session.Equal(tt.other); got != tt.expected {
				t.Errorf("Equal() = %v, want %v", got, tt.expected)
			}
		})
	}
}
