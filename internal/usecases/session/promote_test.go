package session

import (
	"errors"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// mockLessonStorage is a mock implementation of ports.LessonStorage
// for testing the PromoteUseCase.
type mockLessonStorage struct {
	// AddFunc is called when Add is invoked.
	AddFunc func(lesson entities.Lesson) error

	// Track method calls for verification.
	AddCalled bool
	AddLesson entities.Lesson
}

func (m *mockLessonStorage) Add(lesson entities.Lesson) error {
	m.AddCalled = true
	m.AddLesson = lesson

	if m.AddFunc != nil {
		return m.AddFunc(lesson)
	}

	return nil
}

func (m *mockLessonStorage) List() ([]entities.Lesson, error) {
	return nil, nil
}

func (m *mockLessonStorage) Remove(_ string) error {
	return nil
}

func (m *mockLessonStorage) Find(_ string) ([]entities.Lesson, error) {
	return nil, nil
}

func (m *mockLessonStorage) Stats() (ports.StorageStats, error) {
	return ports.StorageStats{}, nil
}

func TestNewPromoteUseCase(t *testing.T) {
	t.Parallel()

	sessionStorage := &mockSessionStorage{}
	lessonStorage := &mockLessonStorage{}
	uc := NewPromoteUseCase(sessionStorage, lessonStorage)

	if uc == nil {
		t.Fatal("NewPromoteUseCase() returned nil")
	}

	if uc.sessionStorage == nil {
		t.Error("NewPromoteUseCase() did not set sessionStorage")
	}

	if uc.lessonStorage == nil {
		t.Error("NewPromoteUseCase() did not set lessonStorage")
	}
}

func TestPromoteUseCase_Execute_Success(t *testing.T) {
	t.Parallel()

	existingIssue := entities.Issue{
		Title:     "Test Issue",
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1: Do this", "Step 2: Do that"},
		Files:     []string{"file1.go", "file2.go"},
	}

	existingSession := &entities.Session{
		ID:      "test-session",
		RepoKey: "test-repo",
	}
	_ = existingSession.AddIssue(existingIssue)

	sessionStorage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return existingSession, nil
		},
	}
	lessonStorage := &mockLessonStorage{}

	uc := NewPromoteUseCase(sessionStorage, lessonStorage)

	input := PromoteInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
	}

	output, err := uc.Execute(input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output == nil {
		t.Fatal("Execute() output = nil, want non-nil")
	}

	if output.Lesson == nil {
		t.Fatal("Execute() output.Lesson = nil, want non-nil")
	}

	if output.Session == nil {
		t.Fatal("Execute() output.Session = nil, want non-nil")
	}

	// Verify lesson was created with correct data
	if output.Lesson.Title != existingIssue.Title {
		t.Errorf("Execute() Lesson.Title = %q, want %q",
			output.Lesson.Title, existingIssue.Title)
	}

	if output.Lesson.Symptom != existingIssue.Symptom {
		t.Errorf("Execute() Lesson.Symptom = %q, want %q",
			output.Lesson.Symptom, existingIssue.Symptom)
	}

	if output.Lesson.RootCause != existingIssue.RootCause {
		t.Errorf("Execute() Lesson.RootCause = %q, want %q",
			output.Lesson.RootCause, existingIssue.RootCause)
	}

	// Verify storage methods were called
	if !sessionStorage.LoadCalled {
		t.Error("Execute() did not call sessionStorage.Load()")
	}

	if !lessonStorage.AddCalled {
		t.Error("Execute() did not call lessonStorage.Add()")
	}

	if !sessionStorage.SaveCalled {
		t.Error("Execute() did not call sessionStorage.Save()")
	}
}

func TestPromoteUseCase_Execute_IssueRemovedFromSession(t *testing.T) {
	t.Parallel()

	existingIssue := entities.Issue{
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1"},
	}

	existingSession := &entities.Session{
		ID:      "test-session",
		RepoKey: "test-repo",
	}
	_ = existingSession.AddIssue(existingIssue)

	sessionStorage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return existingSession, nil
		},
	}
	lessonStorage := &mockLessonStorage{}

	uc := NewPromoteUseCase(sessionStorage, lessonStorage)

	input := PromoteInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
	}

	output, err := uc.Execute(input)
	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	// Verify issue was removed from session
	if output.Session.IssueCount() != 0 {
		t.Errorf("Execute() Session.IssueCount() = %d, want 0",
			output.Session.IssueCount())
	}

	issue, _ := output.Session.FindIssue("Test Issue")
	if issue != nil {
		t.Error("Execute() issue still exists in session after promotion")
	}
}

func TestPromoteUseCase_Execute_NotFoundError(t *testing.T) {
	t.Parallel()

	sessionStorage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return &entities.Session{
				ID:      "test-session",
				RepoKey: "test-repo",
			}, nil
		},
	}
	lessonStorage := &mockLessonStorage{}

	uc := NewPromoteUseCase(sessionStorage, lessonStorage)

	input := PromoteInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Non-existent Issue",
	}

	output, err := uc.Execute(input)

	if err == nil {
		t.Fatal("Execute() error = nil, want not found error")
	}

	if output != nil {
		t.Errorf("Execute() output = %v, want nil", output)
	}

	// Verify it's a NotFoundError
	var notFoundErr *entities.NotFoundError
	if !errors.As(err, &notFoundErr) {
		t.Errorf("Execute() error type = %T, want *entities.NotFoundError", err)
	}

	// Verify lesson was not added (expected since issue not found)
	if lessonStorage.AddCalled {
		t.Error("Execute() called lessonStorage.Add() despite not found error")
	}

	if sessionStorage.SaveCalled {
		t.Error("Execute() called sessionStorage.Save() despite not found error")
	}
}

func TestPromoteUseCase_Execute_LoadError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("storage unavailable")

	sessionStorage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return nil, expectedErr
		},
	}
	lessonStorage := &mockLessonStorage{}

	uc := NewPromoteUseCase(sessionStorage, lessonStorage)

	input := PromoteInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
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

	if !sessionStorage.LoadCalled {
		t.Error("Execute() did not call sessionStorage.Load()")
	}

	if lessonStorage.AddCalled {
		t.Error("Execute() called lessonStorage.Add() despite load failure")
	}

	if sessionStorage.SaveCalled {
		t.Error("Execute() called sessionStorage.Save() despite load failure")
	}
}

func TestPromoteUseCase_Execute_AddLessonError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("lesson storage full")

	existingIssue := entities.Issue{
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1"},
	}

	existingSession := &entities.Session{
		ID:      "test-session",
		RepoKey: "test-repo",
	}
	_ = existingSession.AddIssue(existingIssue)

	sessionStorage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return existingSession, nil
		},
	}
	lessonStorage := &mockLessonStorage{
		AddFunc: func(_ entities.Lesson) error {
			return expectedErr
		},
	}

	uc := NewPromoteUseCase(sessionStorage, lessonStorage)

	input := PromoteInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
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

	if !lessonStorage.AddCalled {
		t.Error("Execute() did not call lessonStorage.Add()")
	}

	if sessionStorage.SaveCalled {
		t.Error("Execute() called sessionStorage.Save() despite add lesson failure")
	}
}

func TestPromoteUseCase_Execute_SaveSessionError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("save failed")

	existingIssue := entities.Issue{
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1"},
	}

	existingSession := &entities.Session{
		ID:      "test-session",
		RepoKey: "test-repo",
	}
	_ = existingSession.AddIssue(existingIssue)

	sessionStorage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return existingSession, nil
		},
		SaveFunc: func(_ *entities.Session) error {
			return expectedErr
		},
	}
	lessonStorage := &mockLessonStorage{}

	uc := NewPromoteUseCase(sessionStorage, lessonStorage)

	input := PromoteInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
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

	if !sessionStorage.LoadCalled {
		t.Error("Execute() did not call sessionStorage.Load()")
	}

	if !lessonStorage.AddCalled {
		t.Error("Execute() did not call lessonStorage.Add()")
	}

	if !sessionStorage.SaveCalled {
		t.Error("Execute() did not call sessionStorage.Save()")
	}
}

func TestPromoteUseCase_Execute_LessonDataMapping(t *testing.T) {
	t.Parallel()

	existingIssue := entities.Issue{
		Title:     "Unique Title",
		Symptom:   "Unique symptom description",
		RootCause: "Unique root cause",
		FixSteps:  []string{"Fix step 1", "Fix step 2", "Fix step 3"},
		Files:     []string{"path/to/file1.go", "path/to/file2.go"},
		Commands:  []string{"go test ./...", "go build"},
	}

	existingSession := &entities.Session{
		ID:      "test-session",
		RepoKey: "test-repo",
	}
	_ = existingSession.AddIssue(existingIssue)

	sessionStorage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return existingSession, nil
		},
	}
	lessonStorage := &mockLessonStorage{}

	uc := NewPromoteUseCase(sessionStorage, lessonStorage)

	input := PromoteInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Unique Title",
	}

	_, err := uc.Execute(input)
	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	// Verify the lesson was created with correct data from issue
	lesson := lessonStorage.AddLesson

	if lesson.Title != existingIssue.Title {
		t.Errorf("Lesson.Title = %q, want %q", lesson.Title, existingIssue.Title)
	}

	if lesson.Symptom != existingIssue.Symptom {
		t.Errorf("Lesson.Symptom = %q, want %q", lesson.Symptom, existingIssue.Symptom)
	}

	if lesson.RootCause != existingIssue.RootCause {
		t.Errorf("Lesson.RootCause = %q, want %q", lesson.RootCause, existingIssue.RootCause)
	}

	if len(lesson.Fix) != len(existingIssue.FixSteps) {
		t.Errorf("Lesson.Fix length = %d, want %d",
			len(lesson.Fix), len(existingIssue.FixSteps))
	}

	if len(lesson.Files) != len(existingIssue.Files) {
		t.Errorf("Lesson.Files length = %d, want %d",
			len(lesson.Files), len(existingIssue.Files))
	}

	// Note: Commands are not transferred to Lesson (by design)
}

func TestPromoteUseCase_Execute_MultipleIssuesInSession(t *testing.T) {
	t.Parallel()

	issue1 := entities.Issue{
		Title:     "Issue 1",
		Symptom:   "Symptom 1",
		RootCause: "Root cause 1",
		FixSteps:  []string{"Fix 1"},
	}
	issue2 := entities.Issue{
		Title:     "Issue 2",
		Symptom:   "Symptom 2",
		RootCause: "Root cause 2",
		FixSteps:  []string{"Fix 2"},
	}
	issue3 := entities.Issue{
		Title:     "Issue 3",
		Symptom:   "Symptom 3",
		RootCause: "Root cause 3",
		FixSteps:  []string{"Fix 3"},
	}

	existingSession := &entities.Session{
		ID:      "test-session",
		RepoKey: "test-repo",
	}
	_ = existingSession.AddIssue(issue1)
	_ = existingSession.AddIssue(issue2)
	_ = existingSession.AddIssue(issue3)

	sessionStorage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return existingSession, nil
		},
	}
	lessonStorage := &mockLessonStorage{}

	uc := NewPromoteUseCase(sessionStorage, lessonStorage)

	// Promote the middle issue
	input := PromoteInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Issue 2",
	}

	output, err := uc.Execute(input)
	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	// Verify only Issue 2 was promoted
	if output.Lesson.Title != "Issue 2" {
		t.Errorf("Execute() Lesson.Title = %q, want %q",
			output.Lesson.Title, "Issue 2")
	}

	// Verify session still has 2 issues (Issue 1 and Issue 3)
	if output.Session.IssueCount() != 2 {
		t.Errorf("Execute() Session.IssueCount() = %d, want 2",
			output.Session.IssueCount())
	}

	// Verify Issue 2 was removed
	issue, _ := output.Session.FindIssue("Issue 2")
	if issue != nil {
		t.Error("Execute() Issue 2 still exists in session after promotion")
	}

	// Verify Issue 1 and Issue 3 still exist
	issue1Found, _ := output.Session.FindIssue("Issue 1")
	if issue1Found == nil {
		t.Error("Execute() Issue 1 was incorrectly removed from session")
	}

	issue3Found, _ := output.Session.FindIssue("Issue 3")
	if issue3Found == nil {
		t.Error("Execute() Issue 3 was incorrectly removed from session")
	}
}

func TestPromoteUseCase_Execute_SessionSavedWithCorrectState(t *testing.T) {
	t.Parallel()

	existingIssue := entities.Issue{
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1"},
	}

	existingSession := &entities.Session{
		ID:      "test-session",
		RepoKey: "test-repo",
	}
	_ = existingSession.AddIssue(existingIssue)

	sessionStorage := &mockSessionStorage{
		LoadFunc: func() (*entities.Session, error) {
			return existingSession, nil
		},
	}
	lessonStorage := &mockLessonStorage{}

	uc := NewPromoteUseCase(sessionStorage, lessonStorage)

	input := PromoteInput{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
	}

	_, err := uc.Execute(input)
	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	// Verify the saved session has the issue removed
	if sessionStorage.SaveSession == nil {
		t.Fatal("Execute() did not save session")
	}

	if sessionStorage.SaveSession.IssueCount() != 0 {
		t.Errorf("Saved session IssueCount() = %d, want 0",
			sessionStorage.SaveSession.IssueCount())
	}

	issue, _ := sessionStorage.SaveSession.FindIssue("Test Issue")
	if issue != nil {
		t.Error("Saved session still contains the promoted issue")
	}
}
