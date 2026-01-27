package session

import (
	"errors"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
)

// mockSessionStorage is a mock implementation of ports.SessionStorage
// for testing the RememberUseCase.
type mockSessionStorage struct {
	// LoadFunc is called when Load is invoked.
	LoadFunc func() (*entities.Session, error)

	// SaveFunc is called when Save is invoked.
	SaveFunc func(session *entities.Session) error

	// Track method calls for verification.
	LoadCalled  bool
	SaveCalled  bool
	SaveSession *entities.Session
}

func (m *mockSessionStorage) Load() (*entities.Session, error) {
	m.LoadCalled = true

	if m.LoadFunc != nil {
		return m.LoadFunc()
	}

	return &entities.Session{}, nil
}

func (m *mockSessionStorage) Save(session *entities.Session) error {
	m.SaveCalled = true
	m.SaveSession = session

	if m.SaveFunc != nil {
		return m.SaveFunc(session)
	}

	return nil
}

func TestNewRememberUseCase(t *testing.T) {
	t.Parallel()

	storage := &mockSessionStorage{}
	uc := NewRememberUseCase(storage)

	if uc == nil {
		t.Fatal("NewRememberUseCase() returned nil")
	}

	if uc.storage != storage {
		t.Error("NewRememberUseCase() did not set storage correctly")
	}
}

func TestRememberUseCase_Execute_Success(t *testing.T) {
	t.Parallel()

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return &entities.Session{
				ID:      "test-session",
				RepoKey: "test-repo",
			}, nil
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1: Do this", "Step 2: Do that"},
		Files:     []string{"file1.go", "file2.go"},
	}

	output, err := uc.Execute(input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output == nil {
		t.Fatal("Execute() output = nil, want non-nil")
	}

	if output.Issue == nil {
		t.Fatal("Execute() output.Issue = nil, want non-nil")
	}

	if output.Session == nil {
		t.Fatal("Execute() output.Session = nil, want non-nil")
	}

	if output.Issue.Title != input.Title {
		t.Errorf("Execute() Issue.Title = %q, want %q",
			output.Issue.Title, input.Title)
	}

	if output.Issue.Symptom != input.Symptom {
		t.Errorf("Execute() Issue.Symptom = %q, want %q",
			output.Issue.Symptom, input.Symptom)
	}

	if output.Issue.RootCause != input.RootCause {
		t.Errorf("Execute() Issue.RootCause = %q, want %q",
			output.Issue.RootCause, input.RootCause)
	}

	if !storage.LoadCalled {
		t.Error("Execute() did not call storage.Load()")
	}

	if !storage.SaveCalled {
		t.Error("Execute() did not call storage.Save()")
	}
}

func TestRememberUseCase_Execute_ValidationError_EmptyTitle(t *testing.T) {
	t.Parallel()

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return &entities.Session{}, nil
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "", // Empty title should fail validation
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1"},
	}

	output, err := uc.Execute(input)

	if err == nil {
		t.Fatal("Execute() error = nil, want validation error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	// Verify it's a validation error
	var validationErr *entities.ValidationError
	if !errors.As(err, &validationErr) {
		t.Errorf("Execute() error type = %T, want *entities.ValidationError", err)
	}

	if storage.SaveCalled {
		t.Error("Execute() called storage.Save() despite validation failure")
	}
}

func TestRememberUseCase_Execute_ValidationError_EmptySymptom(t *testing.T) {
	t.Parallel()

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return &entities.Session{}, nil
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
		Symptom:   "", // Empty symptom should fail validation
		RootCause: "Test root cause",
		Fix:       []string{"Step 1"},
	}

	output, err := uc.Execute(input)

	if err == nil {
		t.Fatal("Execute() error = nil, want validation error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	var validationErr *entities.ValidationError
	if !errors.As(err, &validationErr) {
		t.Errorf("Execute() error type = %T, want *entities.ValidationError", err)
	}

	if storage.SaveCalled {
		t.Error("Execute() called storage.Save() despite validation failure")
	}
}

func TestRememberUseCase_Execute_ValidationError_EmptyRootCause(t *testing.T) {
	t.Parallel()

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return &entities.Session{}, nil
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "", // Empty root cause should fail validation
		Fix:       []string{"Step 1"},
	}

	output, err := uc.Execute(input)

	if err == nil {
		t.Fatal("Execute() error = nil, want validation error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	var validationErr *entities.ValidationError
	if !errors.As(err, &validationErr) {
		t.Errorf("Execute() error type = %T, want *entities.ValidationError", err)
	}

	if storage.SaveCalled {
		t.Error("Execute() called storage.Save() despite validation failure")
	}
}

func TestRememberUseCase_Execute_ValidationError_EmptyFix(t *testing.T) {
	t.Parallel()

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return &entities.Session{}, nil
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{}, // Empty fix should fail validation
	}

	output, err := uc.Execute(input)

	if err == nil {
		t.Fatal("Execute() error = nil, want validation error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	var validationErr *entities.ValidationError
	if !errors.As(err, &validationErr) {
		t.Errorf("Execute() error type = %T, want *entities.ValidationError", err)
	}

	if storage.SaveCalled {
		t.Error("Execute() called storage.Save() despite validation failure")
	}
}

func TestRememberUseCase_Execute_LoadError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("storage unavailable")

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return nil, expectedErr
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1"},
	}

	output, err := uc.Execute(input)

	if err == nil {
		t.Fatal("Execute() error = nil, want error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("Execute() error does not wrap expected error")
	}

	if !storage.LoadCalled {
		t.Error("Execute() did not call storage.Load()")
	}

	if storage.SaveCalled {
		t.Error("Execute() called storage.Save() despite load failure")
	}
}

func TestRememberUseCase_Execute_SaveError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("save failed")

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return &entities.Session{}, nil
		},
		SaveFunc: func(_ *entities.Session) error {
			return expectedErr
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1"},
	}

	output, err := uc.Execute(input)

	if err == nil {
		t.Fatal("Execute() error = nil, want error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("Execute() error does not wrap expected error")
	}

	if !storage.LoadCalled {
		t.Error("Execute() did not call storage.Load()")
	}

	if !storage.SaveCalled {
		t.Error("Execute() did not call storage.Save()")
	}
}

func TestRememberUseCase_Execute_CapacityError(t *testing.T) {
	t.Parallel()

	// Create a session at max capacity
	fullSession := &entities.Session{}
	for i := 0; i < entities.MaxSessionIssues; i++ {
		_ = fullSession.AddIssue(entities.Issue{
			Title:     "Issue " + string(rune('A'+i)),
			Symptom:   "Symptom",
			RootCause: "Root cause",
			FixSteps:  []string{"Fix"},
		})
	}

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return fullSession, nil
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "New Issue", // Different title, so it's a new issue
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1"},
	}

	output, err := uc.Execute(input)

	if err == nil {
		t.Fatal("Execute() error = nil, want capacity error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	var capacityErr *entities.CapacityError
	if !errors.As(err, &capacityErr) {
		t.Errorf("Execute() error type = %T, want *entities.CapacityError", err)
	}

	if storage.SaveCalled {
		t.Error("Execute() called storage.Save() despite capacity error")
	}
}

func TestRememberUseCase_Execute_UpdatesExistingIssue(t *testing.T) {
	t.Parallel()

	existingSession := &entities.Session{
		ID:      "test-session",
		RepoKey: "test-repo",
	}
	_ = existingSession.AddIssue(entities.Issue{
		Title:     "Existing Issue",
		Symptom:   "Old symptom",
		RootCause: "Old root cause",
		FixSteps:  []string{"Old fix"},
	})

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return existingSession, nil
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Existing Issue", // Same title, should update
		Symptom:   "New symptom",
		RootCause: "New root cause",
		Fix:       []string{"New fix step 1", "New fix step 2"},
	}

	output, err := uc.Execute(input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output == nil {
		t.Fatal("Execute() output = nil, want non-nil")
	}

	// Verify the session still has only one issue (updated, not added)
	if output.Session.IssueCount() != 1 {
		t.Errorf("Execute() Session.IssueCount() = %d, want 1",
			output.Session.IssueCount())
	}

	// Verify the issue was updated
	issue, _ := output.Session.FindIssue("Existing Issue")
	if issue == nil {
		t.Fatal("Execute() issue not found in session")
	}

	if issue.Symptom != "New symptom" {
		t.Errorf("Execute() Issue.Symptom = %q, want %q",
			issue.Symptom, "New symptom")
	}

	if issue.RootCause != "New root cause" {
		t.Errorf("Execute() Issue.RootCause = %q, want %q",
			issue.RootCause, "New root cause")
	}

	if len(issue.FixSteps) != 2 {
		t.Errorf("Execute() Issue.FixSteps length = %d, want 2",
			len(issue.FixSteps))
	}
}

func TestRememberUseCase_Execute_PassesInputToStorage(t *testing.T) {
	t.Parallel()

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return &entities.Session{
				ID:      "test-session",
				RepoKey: "test-repo",
			}, nil
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Unique Title",
		Symptom:   "Unique symptom description",
		RootCause: "Unique root cause",
		Fix:       []string{"Fix step 1", "Fix step 2", "Fix step 3"},
		Files:     []string{"path/to/file1.go", "path/to/file2.go"},
	}

	_, err := uc.Execute(input)
	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if storage.SaveSession == nil {
		t.Fatal("Execute() did not save session")
	}

	// Verify the issue was added to the session
	issue, _ := storage.SaveSession.FindIssue(input.Title)
	if issue == nil {
		t.Fatal("Execute() issue not found in saved session")
	}

	if issue.Title != input.Title {
		t.Errorf("Issue.Title = %q, want %q", issue.Title, input.Title)
	}

	if issue.Symptom != input.Symptom {
		t.Errorf("Issue.Symptom = %q, want %q", issue.Symptom, input.Symptom)
	}

	if issue.RootCause != input.RootCause {
		t.Errorf("Issue.RootCause = %q, want %q", issue.RootCause, input.RootCause)
	}

	if len(issue.FixSteps) != len(input.Fix) {
		t.Errorf("Issue.FixSteps length = %d, want %d",
			len(issue.FixSteps), len(input.Fix))
	}

	if len(issue.Files) != len(input.Files) {
		t.Errorf("Issue.Files length = %d, want %d",
			len(issue.Files), len(input.Files))
	}
}

func TestRememberUseCase_Execute_WithOptionalFiles(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		files []string
	}{
		{
			name:  "no files",
			files: nil,
		},
		{
			name:  "empty files slice",
			files: []string{},
		},
		{
			name:  "single file",
			files: []string{"file.go"},
		},
		{
			name:  "multiple files",
			files: []string{"file1.go", "file2.go", "file3.go"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			storage := &mockSessionStorage{
				LoadFunc: func() (*entities.Session, error) {
					return &entities.Session{}, nil
				},
			}
			uc := NewRememberUseCase(storage)

			input := RememberInput{
				SessionID: "test-session",
				RepoKey:   "test-repo",
				Title:     "Test Issue",
				Symptom:   "Test symptom",
				RootCause: "Test root cause",
				Fix:       []string{"Step 1"},
				Files:     tt.files,
			}

			output, err := uc.Execute(input)
			if err != nil {
				t.Fatalf("Execute() error = %v, want nil", err)
			}

			if output == nil {
				t.Fatal("Execute() output = nil, want non-nil")
			}

			expectedLen := len(tt.files)
			if len(output.Issue.Files) != expectedLen {
				t.Errorf("Issue.Files length = %d, want %d",
					len(output.Issue.Files), expectedLen)
			}
		})
	}
}

func TestRememberUseCase_Execute_AddsIssueToSession(t *testing.T) {
	t.Parallel()

	storage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return &entities.Session{
				ID:      "test-session",
				RepoKey: "test-repo",
			}, nil
		},
	}
	uc := NewRememberUseCase(storage)

	input := RememberInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1"},
	}

	output, err := uc.Execute(input)
	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output.Session.IssueCount() != 1 {
		t.Errorf("Execute() Session.IssueCount() = %d, want 1",
			output.Session.IssueCount())
	}

	issue, idx := output.Session.FindIssue("Test Issue")
	if issue == nil {
		t.Fatal("Execute() issue not found in session")
	}

	if idx != 0 {
		t.Errorf("Execute() issue index = %d, want 0", idx)
	}
}
