package cli

import (
	"errors"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/lesson"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
	"github.com/actualyze-ai/kdo/internal/usecases/session"
)

// mockLessonStorage implements ports.LessonStorage for testing.
type mockLessonStorage struct {
	addErr    error
	listErr   error
	findErr   error
	removeErr error

	lessons []entities.Lesson

	addCalled    bool
	listCalled   bool
	findCalled   bool
	removeCalled bool
}

func (m *mockLessonStorage) Add(l entities.Lesson) error {
	m.addCalled = true
	if m.addErr != nil {
		return m.addErr
	}
	m.lessons = append(m.lessons, l)
	return nil
}

func (m *mockLessonStorage) List() ([]entities.Lesson, error) {
	m.listCalled = true
	return m.lessons, m.listErr
}

func (m *mockLessonStorage) Remove(_ string) error {
	m.removeCalled = true
	return m.removeErr
}

func (m *mockLessonStorage) Find(_ string) ([]entities.Lesson, error) {
	m.findCalled = true
	return m.lessons, m.findErr
}

func (m *mockLessonStorage) Stats() (ports.StorageStats, error) {
	return ports.StorageStats{}, nil
}

// mockSessionStorage implements ports.SessionStorage for testing.
type mockSessionStorage struct {
	loadErr error
	saveErr error
	session *entities.Session

	loadCalled bool
	saveCalled bool
}

func (m *mockSessionStorage) Load() (*entities.Session, error) {
	m.loadCalled = true
	if m.loadErr != nil {
		return nil, m.loadErr
	}
	if m.session == nil {
		m.session = &entities.Session{ID: "test-session", RepoKey: "test-repo"}
	}
	return m.session, nil
}

func (m *mockSessionStorage) Save(_ *entities.Session) error {
	m.saveCalled = true
	return m.saveErr
}

// mockLessonUIAdapter implements LessonUIAdapter for testing.
type mockLessonUIAdapter struct {
	renderAddSuccessCalled          bool
	renderListSuccessCalled         bool
	renderRemoveLessonSuccessCalled bool
	renderRemoveSuccessCalled       bool
	renderPromoteSuccessCalled      bool
	renderStatsSuccessCalled        bool
	renderErrorCalled               bool

	lastAddResult          AddLessonResult
	lastListResult         ListLessonsResult
	lastRemoveLessonResult RemoveLessonResult
	lastRemoveResult       RemoveIssueResult
	lastPromoteResult      PromoteIssueResult
	lastStatsResult        StatsResult
	lastError              error

	renderAddErr          error
	renderListErr         error
	renderRemoveLessonErr error
	renderRemoveErr       error
	renderPromoteErr      error
	renderStatsErr        error
	renderErrorErr        error
}

func (m *mockLessonUIAdapter) RenderAddLessonSuccess(result AddLessonResult) error {
	m.renderAddSuccessCalled = true
	m.lastAddResult = result
	return m.renderAddErr
}

func (m *mockLessonUIAdapter) RenderListLessonsSuccess(result ListLessonsResult) error {
	m.renderListSuccessCalled = true
	m.lastListResult = result
	return m.renderListErr
}

func (m *mockLessonUIAdapter) RenderRemoveLessonSuccess(result RemoveLessonResult) error {
	m.renderRemoveLessonSuccessCalled = true
	m.lastRemoveLessonResult = result
	return m.renderRemoveLessonErr
}

func (m *mockLessonUIAdapter) RenderRemoveIssueSuccess(result RemoveIssueResult) error {
	m.renderRemoveSuccessCalled = true
	m.lastRemoveResult = result
	return m.renderRemoveErr
}

func (m *mockLessonUIAdapter) RenderPromoteIssueSuccess(result PromoteIssueResult) error {
	m.renderPromoteSuccessCalled = true
	m.lastPromoteResult = result
	return m.renderPromoteErr
}

func (m *mockLessonUIAdapter) RenderStatsSuccess(result StatsResult) error {
	m.renderStatsSuccessCalled = true
	m.lastStatsResult = result
	return m.renderStatsErr
}

func (m *mockLessonUIAdapter) RenderError(err error) error {
	m.renderErrorCalled = true
	m.lastError = err
	return m.renderErrorErr
}

// Test helpers.

func newTestLesson(title string) entities.Lesson {
	return entities.Lesson{
		Title:     title,
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go"},
	}
}

func newTestAddLessonArgs(title string) AddLessonArgs {
	return AddLessonArgs{
		Title:     title,
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go"},
	}
}

func newTestIssue(title string) entities.Issue {
	return entities.Issue{
		Title:     title,
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go"},
	}
}

// AddLessonHandler tests.

func TestNewAddLessonHandler(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := lesson.NewAddUseCase(storage)
	ui := &mockLessonUIAdapter{}

	handler := NewAddLessonHandler(uc, ui)

	if handler == nil {
		t.Fatal("expected handler to be created")
	}
	if handler.useCase != uc {
		t.Error("expected use case to be set")
	}
	if handler.ui != ui {
		t.Error("expected UI adapter to be set")
	}
}

func TestAddLessonHandler_Handle_Success(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := lesson.NewAddUseCase(storage)
	ui := &mockLessonUIAdapter{}
	handler := NewAddLessonHandler(uc, ui)

	args := newTestAddLessonArgs("Test Lesson")

	err := handler.Handle(args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderAddSuccessCalled {
		t.Error("expected RenderAddLessonSuccess to be called")
	}
	if ui.lastAddResult.Title != "Test Lesson" {
		t.Errorf("expected title %q, got %q", "Test Lesson", ui.lastAddResult.Title)
	}
	if ui.lastAddResult.WordCount == 0 {
		t.Error("expected non-zero word count")
	}
}

func TestAddLessonHandler_Handle_ValidationError(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := lesson.NewAddUseCase(storage)
	ui := &mockLessonUIAdapter{}
	handler := NewAddLessonHandler(uc, ui)

	args := AddLessonArgs{
		Title:     "", // Invalid: empty title
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1"},
	}

	err := handler.Handle(args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderErrorCalled {
		t.Error("expected RenderError to be called")
	}
}

func TestAddLessonHandler_Handle_StorageError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("storage failure")
	storage := &mockLessonStorage{addErr: expectedErr}
	uc := lesson.NewAddUseCase(storage)
	ui := &mockLessonUIAdapter{}
	handler := NewAddLessonHandler(uc, ui)

	args := newTestAddLessonArgs("Test Lesson")

	err := handler.Handle(args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderErrorCalled {
		t.Error("expected RenderError to be called")
	}
}

func TestAddLessonHandler_mapArgsToInput(t *testing.T) {
	t.Parallel()

	handler := &AddLessonHandler{}
	args := AddLessonArgs{
		Title:     "Test Title",
		Symptom:   "Test Symptom",
		RootCause: "Test Root Cause",
		Fix:       []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go", "file2.go"},
	}

	input := handler.mapArgsToInput(args)

	if input.Title != args.Title {
		t.Errorf("expected Title %q, got %q", args.Title, input.Title)
	}
	if input.Symptom != args.Symptom {
		t.Errorf("expected Symptom %q, got %q", args.Symptom, input.Symptom)
	}
	if input.RootCause != args.RootCause {
		t.Errorf("expected RootCause %q, got %q", args.RootCause, input.RootCause)
	}
	if len(input.Fix) != len(args.Fix) {
		t.Errorf("expected %d fix steps, got %d", len(args.Fix), len(input.Fix))
	}
	if len(input.Files) != len(args.Files) {
		t.Errorf("expected %d files, got %d", len(args.Files), len(input.Files))
	}
}

func TestAddLessonHandler_mapOutputToResult_WithLesson(t *testing.T) {
	t.Parallel()

	handler := &AddLessonHandler{}
	output := &lesson.AddOutput{
		Lesson: &entities.Lesson{
			Title:     "Test Lesson",
			Symptom:   "Test symptom",
			RootCause: "Test root cause",
			Fix:       []string{"Step 1"},
		},
	}

	result := handler.mapOutputToResult(output)

	if result.Title != "Test Lesson" {
		t.Errorf("expected Title %q, got %q", "Test Lesson", result.Title)
	}
	if result.WordCount != 9 {
		t.Errorf("expected WordCount 9, got %d", result.WordCount)
	}
}

func TestAddLessonHandler_mapOutputToResult_NilLesson(t *testing.T) {
	t.Parallel()

	handler := &AddLessonHandler{}
	output := &lesson.AddOutput{Lesson: nil}

	result := handler.mapOutputToResult(output)

	if result.Title != "" {
		t.Errorf("expected empty Title, got %q", result.Title)
	}
	if result.WordCount != 0 {
		t.Errorf("expected WordCount 0, got %d", result.WordCount)
	}
}

// ListLessonsHandler tests.

func TestNewListLessonsHandler(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := lesson.NewListUseCase(storage)
	ui := &mockLessonUIAdapter{}

	handler := NewListLessonsHandler(uc, ui)

	if handler == nil {
		t.Fatal("expected handler to be created")
	}
	if handler.useCase != uc {
		t.Error("expected use case to be set")
	}
	if handler.ui != ui {
		t.Error("expected UI adapter to be set")
	}
}

func TestListLessonsHandler_Handle_Success(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{
		lessons: []entities.Lesson{
			newTestLesson("Lesson 1"),
			newTestLesson("Lesson 2"),
		},
	}
	uc := lesson.NewListUseCase(storage)
	ui := &mockLessonUIAdapter{}
	handler := NewListLessonsHandler(uc, ui)

	args := ListLessonsArgs{}

	err := handler.Handle(args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderListSuccessCalled {
		t.Error("expected RenderListLessonsSuccess to be called")
	}
	if len(ui.lastListResult.Lessons) != 2 {
		t.Errorf("expected 2 lessons, got %d", len(ui.lastListResult.Lessons))
	}
}

func TestListLessonsHandler_Handle_WithQuery(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{
		lessons: []entities.Lesson{newTestLesson("Matching Lesson")},
	}
	uc := lesson.NewListUseCase(storage)
	ui := &mockLessonUIAdapter{}
	handler := NewListLessonsHandler(uc, ui)

	args := ListLessonsArgs{Query: "Matching"}

	err := handler.Handle(args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !storage.findCalled {
		t.Error("expected Find to be called for query")
	}
}

func TestListLessonsHandler_Handle_StorageError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("storage failure")
	storage := &mockLessonStorage{listErr: expectedErr}
	uc := lesson.NewListUseCase(storage)
	ui := &mockLessonUIAdapter{}
	handler := NewListLessonsHandler(uc, ui)

	args := ListLessonsArgs{}

	err := handler.Handle(args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderErrorCalled {
		t.Error("expected RenderError to be called")
	}
}

func TestListLessonsHandler_mapArgsToInput(t *testing.T) {
	t.Parallel()

	handler := &ListLessonsHandler{}
	args := ListLessonsArgs{Query: "test query"}

	input := handler.mapArgsToInput(args)

	if input.Query != args.Query {
		t.Errorf("expected Query %q, got %q", args.Query, input.Query)
	}
}

func TestListLessonsHandler_mapOutputToResult(t *testing.T) {
	t.Parallel()

	handler := &ListLessonsHandler{}
	output := &lesson.ListOutput{
		Lessons: []entities.Lesson{
			newTestLesson("Lesson 1"),
			newTestLesson("Lesson 2"),
		},
	}

	result := handler.mapOutputToResult(output)

	if len(result.Lessons) != 2 {
		t.Errorf("expected 2 lessons, got %d", len(result.Lessons))
	}
	if result.Lessons[0].Title != "Lesson 1" {
		t.Errorf("expected first lesson title %q, got %q", "Lesson 1", result.Lessons[0].Title)
	}
}

func TestListLessonsHandler_mapLessonToInfo(t *testing.T) {
	t.Parallel()

	handler := &ListLessonsHandler{}
	l := &entities.Lesson{
		Title:     "Test Title",
		Symptom:   "Test Symptom",
		RootCause: "Test Root Cause",
		Fix:       []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go"},
	}

	info := handler.mapLessonToInfo(l)

	if info.Title != l.Title {
		t.Errorf("expected Title %q, got %q", l.Title, info.Title)
	}
	if info.Symptom != l.Symptom {
		t.Errorf("expected Symptom %q, got %q", l.Symptom, info.Symptom)
	}
	if info.RootCause != l.RootCause {
		t.Errorf("expected RootCause %q, got %q", l.RootCause, info.RootCause)
	}
	if len(info.Fix) != len(l.Fix) {
		t.Errorf("expected %d fix steps, got %d", len(l.Fix), len(info.Fix))
	}
	if len(info.Files) != len(l.Files) {
		t.Errorf("expected %d files, got %d", len(l.Files), len(info.Files))
	}
	if info.WordCount != l.WordCount() {
		t.Errorf("expected WordCount %d, got %d", l.WordCount(), info.WordCount)
	}
}

// RemoveIssueHandler tests.

func TestNewRemoveIssueHandler(t *testing.T) {
	t.Parallel()

	storage := &mockSessionStorage{}
	uc := session.NewRememberUseCase(storage)
	ui := &mockLessonUIAdapter{}

	handler := NewRemoveIssueHandler(uc, ui)

	if handler == nil {
		t.Fatal("expected handler to be created")
	}
	if handler.useCase != uc {
		t.Error("expected use case to be set")
	}
	if handler.ui != ui {
		t.Error("expected UI adapter to be set")
	}
}

func TestRemoveIssueHandler_Handle(t *testing.T) {
	t.Parallel()

	storage := &mockSessionStorage{}
	uc := session.NewRememberUseCase(storage)
	ui := &mockLessonUIAdapter{}
	handler := NewRemoveIssueHandler(uc, ui)

	args := RemoveIssueArgs{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
	}

	err := handler.Handle(args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderRemoveSuccessCalled {
		t.Error("expected RenderRemoveIssueSuccess to be called")
	}
}

// PromoteIssueHandler tests.

func TestNewPromoteIssueHandler(t *testing.T) {
	t.Parallel()

	sessionStorage := &mockSessionStorage{}
	lessonStorage := &mockLessonStorage{}
	uc := session.NewPromoteUseCase(sessionStorage, lessonStorage)
	ui := &mockLessonUIAdapter{}

	handler := NewPromoteIssueHandler(uc, ui)

	if handler == nil {
		t.Fatal("expected handler to be created")
	}
	if handler.useCase != uc {
		t.Error("expected use case to be set")
	}
	if handler.ui != ui {
		t.Error("expected UI adapter to be set")
	}
}

func TestPromoteIssueHandler_Handle_Success(t *testing.T) {
	t.Parallel()

	issue := newTestIssue("Test Issue")
	sessionStorage := &mockSessionStorage{
		session: &entities.Session{
			ID:      "test-session",
			RepoKey: "test-repo",
			Issues:  []entities.Issue{issue},
		},
	}
	lessonStorage := &mockLessonStorage{}
	uc := session.NewPromoteUseCase(sessionStorage, lessonStorage)
	ui := &mockLessonUIAdapter{}
	handler := NewPromoteIssueHandler(uc, ui)

	args := PromoteIssueArgs{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Test Issue",
	}

	err := handler.Handle(args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderPromoteSuccessCalled {
		t.Error("expected RenderPromoteIssueSuccess to be called")
	}
	if ui.lastPromoteResult.Title != "Test Issue" {
		t.Errorf("expected title %q, got %q", "Test Issue", ui.lastPromoteResult.Title)
	}
}

func TestPromoteIssueHandler_Handle_NotFoundError(t *testing.T) {
	t.Parallel()

	sessionStorage := &mockSessionStorage{
		session: &entities.Session{
			ID:      "test-session",
			RepoKey: "test-repo",
			Issues:  []entities.Issue{}, // No issues
		},
	}
	lessonStorage := &mockLessonStorage{}
	uc := session.NewPromoteUseCase(sessionStorage, lessonStorage)
	ui := &mockLessonUIAdapter{}
	handler := NewPromoteIssueHandler(uc, ui)

	args := PromoteIssueArgs{
		SessionID: "test-session",
		RepoKey:   "test-repo",
		Title:     "Non-existent Issue",
	}

	err := handler.Handle(args)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ui.renderErrorCalled {
		t.Error("expected RenderError to be called")
	}
}

func TestPromoteIssueHandler_mapArgsToInput(t *testing.T) {
	t.Parallel()

	handler := &PromoteIssueHandler{}
	args := PromoteIssueArgs{
		SessionID: "session-123",
		RepoKey:   "repo-key",
		Title:     "Test Issue",
	}

	input := handler.mapArgsToInput(args)

	if input.SessionID != args.SessionID {
		t.Errorf("expected SessionID %q, got %q", args.SessionID, input.SessionID)
	}
	if input.RepoKey != args.RepoKey {
		t.Errorf("expected RepoKey %q, got %q", args.RepoKey, input.RepoKey)
	}
	if input.Title != args.Title {
		t.Errorf("expected Title %q, got %q", args.Title, input.Title)
	}
}

func TestPromoteIssueHandler_mapOutputToResult_WithLesson(t *testing.T) {
	t.Parallel()

	handler := &PromoteIssueHandler{}
	output := &session.PromoteOutput{
		Lesson: &entities.Lesson{
			Title:     "Promoted Lesson",
			Symptom:   "Test symptom",
			RootCause: "Test root cause",
			Fix:       []string{"Step 1"},
		},
	}

	result := handler.mapOutputToResult(output)

	if result.Title != "Promoted Lesson" {
		t.Errorf("expected Title %q, got %q", "Promoted Lesson", result.Title)
	}
	if result.WordCount != 9 {
		t.Errorf("expected WordCount 9, got %d", result.WordCount)
	}
}

func TestPromoteIssueHandler_mapOutputToResult_NilLesson(t *testing.T) {
	t.Parallel()

	handler := &PromoteIssueHandler{}
	output := &session.PromoteOutput{Lesson: nil}

	result := handler.mapOutputToResult(output)

	if result.Title != "" {
		t.Errorf("expected empty Title, got %q", result.Title)
	}
	if result.WordCount != 0 {
		t.Errorf("expected WordCount 0, got %d", result.WordCount)
	}
}
