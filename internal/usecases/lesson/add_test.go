package lesson

import (
	"errors"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// mockLessonStorage is a mock implementation of ports.LessonStorage
// for testing the AddUseCase.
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

func TestNewAddUseCase(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := NewAddUseCase(storage)

	if uc == nil {
		t.Fatal("NewAddUseCase() returned nil")
	}

	if uc.storage != storage {
		t.Error("NewAddUseCase() did not set storage correctly")
	}
}

func TestAddUseCase_Execute_Success(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := NewAddUseCase(storage)

	input := AddInput{
		Title:     "Test Lesson",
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

	if output.Lesson == nil {
		t.Fatal("Execute() output.Lesson = nil, want non-nil")
	}

	if output.Lesson.Title != input.Title {
		t.Errorf("Execute() Lesson.Title = %q, want %q",
			output.Lesson.Title, input.Title)
	}

	if output.Lesson.Symptom != input.Symptom {
		t.Errorf("Execute() Lesson.Symptom = %q, want %q",
			output.Lesson.Symptom, input.Symptom)
	}

	if output.Lesson.RootCause != input.RootCause {
		t.Errorf("Execute() Lesson.RootCause = %q, want %q",
			output.Lesson.RootCause, input.RootCause)
	}

	if !storage.AddCalled {
		t.Error("Execute() did not call storage.Add()")
	}
}

func TestAddUseCase_Execute_ValidationError_EmptyTitle(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := NewAddUseCase(storage)

	input := AddInput{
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

	if storage.AddCalled {
		t.Error("Execute() called storage.Add() despite validation failure")
	}
}

func TestAddUseCase_Execute_ValidationError_EmptySymptom(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := NewAddUseCase(storage)

	input := AddInput{
		Title:     "Test Lesson",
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

	if storage.AddCalled {
		t.Error("Execute() called storage.Add() despite validation failure")
	}
}

func TestAddUseCase_Execute_ValidationError_EmptyRootCause(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := NewAddUseCase(storage)

	input := AddInput{
		Title:     "Test Lesson",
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

	if storage.AddCalled {
		t.Error("Execute() called storage.Add() despite validation failure")
	}
}

func TestAddUseCase_Execute_ValidationError_EmptyFix(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := NewAddUseCase(storage)

	input := AddInput{
		Title:     "Test Lesson",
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

	if storage.AddCalled {
		t.Error("Execute() called storage.Add() despite validation failure")
	}
}

func TestAddUseCase_Execute_StorageError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("storage unavailable")

	storage := &mockLessonStorage{
		AddFunc: func(_ entities.Lesson) error {
			return expectedErr
		},
	}
	uc := NewAddUseCase(storage)

	input := AddInput{
		Title:     "Test Lesson",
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

	if !storage.AddCalled {
		t.Error("Execute() did not call storage.Add()")
	}
}

func TestAddUseCase_Execute_PassesInputToStorage(t *testing.T) {
	t.Parallel()

	storage := &mockLessonStorage{}
	uc := NewAddUseCase(storage)

	input := AddInput{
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

	if storage.AddLesson.Title != input.Title {
		t.Errorf("AddLesson.Title = %q, want %q",
			storage.AddLesson.Title, input.Title)
	}

	if storage.AddLesson.Symptom != input.Symptom {
		t.Errorf("AddLesson.Symptom = %q, want %q",
			storage.AddLesson.Symptom, input.Symptom)
	}

	if storage.AddLesson.RootCause != input.RootCause {
		t.Errorf("AddLesson.RootCause = %q, want %q",
			storage.AddLesson.RootCause, input.RootCause)
	}

	if len(storage.AddLesson.Fix) != len(input.Fix) {
		t.Errorf("AddLesson.Fix length = %d, want %d",
			len(storage.AddLesson.Fix), len(input.Fix))
	}

	if len(storage.AddLesson.Files) != len(input.Files) {
		t.Errorf("AddLesson.Files length = %d, want %d",
			len(storage.AddLesson.Files), len(input.Files))
	}
}

func TestAddUseCase_Execute_WithOptionalFiles(t *testing.T) {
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

			storage := &mockLessonStorage{}
			uc := NewAddUseCase(storage)

			input := AddInput{
				Title:     "Test Lesson",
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
			if len(storage.AddLesson.Files) != expectedLen {
				t.Errorf("AddLesson.Files length = %d, want %d",
					len(storage.AddLesson.Files), expectedLen)
			}
		})
	}
}
