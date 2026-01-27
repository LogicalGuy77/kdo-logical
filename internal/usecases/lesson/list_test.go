package lesson

import (
	"errors"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// mockListLessonStorage is a mock implementation of ports.LessonStorage
// for testing the ListUseCase.
type mockListLessonStorage struct {
	// ListFunc is called when List is invoked.
	ListFunc func() ([]entities.Lesson, error)

	// FindFunc is called when Find is invoked.
	FindFunc func(query string) ([]entities.Lesson, error)

	// Track method calls for verification.
	ListCalled bool
	FindCalled bool
	FindQuery  string
}

func (m *mockListLessonStorage) Add(_ entities.Lesson) error {
	return nil
}

func (m *mockListLessonStorage) List() ([]entities.Lesson, error) {
	m.ListCalled = true

	if m.ListFunc != nil {
		return m.ListFunc()
	}

	return nil, nil
}

func (m *mockListLessonStorage) Remove(_ string) error {
	return nil
}

func (m *mockListLessonStorage) Find(query string) ([]entities.Lesson, error) {
	m.FindCalled = true
	m.FindQuery = query

	if m.FindFunc != nil {
		return m.FindFunc(query)
	}

	return nil, nil
}

func (m *mockListLessonStorage) Stats() (ports.StorageStats, error) {
	return ports.StorageStats{}, nil
}

func TestNewListUseCase(t *testing.T) {
	t.Parallel()

	storage := &mockListLessonStorage{}
	uc := NewListUseCase(storage)

	if uc == nil {
		t.Fatal("NewListUseCase() returned nil")
	}

	if uc.storage != storage {
		t.Error("NewListUseCase() did not set storage correctly")
	}
}

func TestListUseCase_Execute_ListAll_Success(t *testing.T) {
	t.Parallel()

	expectedLessons := []entities.Lesson{
		{
			Title:     "Lesson 1",
			Symptom:   "Symptom 1",
			RootCause: "Root cause 1",
			Fix:       []string{"Fix 1"},
		},
		{
			Title:     "Lesson 2",
			Symptom:   "Symptom 2",
			RootCause: "Root cause 2",
			Fix:       []string{"Fix 2"},
		},
	}

	storage := &mockListLessonStorage{
		ListFunc: func() ([]entities.Lesson, error) {
			return expectedLessons, nil
		},
	}
	uc := NewListUseCase(storage)

	input := ListInput{Query: ""} // Empty query should list all

	output, err := uc.Execute(input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output == nil {
		t.Fatal("Execute() output = nil, want non-nil")
	}

	if len(output.Lessons) != len(expectedLessons) {
		t.Errorf("Execute() Lessons count = %d, want %d",
			len(output.Lessons), len(expectedLessons))
	}

	if !storage.ListCalled {
		t.Error("Execute() did not call storage.List()")
	}

	if storage.FindCalled {
		t.Error("Execute() called storage.Find() when query was empty")
	}
}

func TestListUseCase_Execute_ListAll_Empty(t *testing.T) {
	t.Parallel()

	storage := &mockListLessonStorage{
		ListFunc: func() ([]entities.Lesson, error) {
			return []entities.Lesson{}, nil
		},
	}
	uc := NewListUseCase(storage)

	input := ListInput{Query: ""}

	output, err := uc.Execute(input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output == nil {
		t.Fatal("Execute() output = nil, want non-nil")
	}

	if len(output.Lessons) != 0 {
		t.Errorf("Execute() Lessons count = %d, want 0", len(output.Lessons))
	}

	if !storage.ListCalled {
		t.Error("Execute() did not call storage.List()")
	}
}

func TestListUseCase_Execute_ListAll_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("storage unavailable")

	storage := &mockListLessonStorage{
		ListFunc: func() ([]entities.Lesson, error) {
			return nil, expectedErr
		},
	}
	uc := NewListUseCase(storage)

	input := ListInput{Query: ""}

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

	if !storage.ListCalled {
		t.Error("Execute() did not call storage.List()")
	}
}

func TestListUseCase_Execute_Find_Success(t *testing.T) {
	t.Parallel()

	expectedLessons := []entities.Lesson{
		{
			Title:     "Docker Lesson",
			Symptom:   "Docker symptom",
			RootCause: "Docker root cause",
			Fix:       []string{"Docker fix"},
		},
	}

	storage := &mockListLessonStorage{
		FindFunc: func(_ string) ([]entities.Lesson, error) {
			return expectedLessons, nil
		},
	}
	uc := NewListUseCase(storage)

	input := ListInput{Query: "docker"}

	output, err := uc.Execute(input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output == nil {
		t.Fatal("Execute() output = nil, want non-nil")
	}

	if len(output.Lessons) != len(expectedLessons) {
		t.Errorf("Execute() Lessons count = %d, want %d",
			len(output.Lessons), len(expectedLessons))
	}

	if !storage.FindCalled {
		t.Error("Execute() did not call storage.Find()")
	}

	if storage.FindQuery != "docker" {
		t.Errorf("Execute() FindQuery = %q, want %q",
			storage.FindQuery, "docker")
	}

	if storage.ListCalled {
		t.Error("Execute() called storage.List() when query was provided")
	}
}

func TestListUseCase_Execute_Find_NoResults(t *testing.T) {
	t.Parallel()

	storage := &mockListLessonStorage{
		FindFunc: func(_ string) ([]entities.Lesson, error) {
			return []entities.Lesson{}, nil
		},
	}
	uc := NewListUseCase(storage)

	input := ListInput{Query: "nonexistent"}

	output, err := uc.Execute(input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output == nil {
		t.Fatal("Execute() output = nil, want non-nil")
	}

	if len(output.Lessons) != 0 {
		t.Errorf("Execute() Lessons count = %d, want 0", len(output.Lessons))
	}

	if !storage.FindCalled {
		t.Error("Execute() did not call storage.Find()")
	}
}

func TestListUseCase_Execute_Find_Error(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("search failed")

	storage := &mockListLessonStorage{
		FindFunc: func(_ string) ([]entities.Lesson, error) {
			return nil, expectedErr
		},
	}
	uc := NewListUseCase(storage)

	input := ListInput{Query: "docker"}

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

	if !storage.FindCalled {
		t.Error("Execute() did not call storage.Find()")
	}
}

func TestListUseCase_Execute_PassesQueryToStorage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		query string
	}{
		{
			name:  "simple query",
			query: "docker",
		},
		{
			name:  "query with spaces",
			query: "docker container",
		},
		{
			name:  "query with special chars",
			query: "error: connection refused",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			storage := &mockListLessonStorage{
				FindFunc: func(_ string) ([]entities.Lesson, error) {
					return []entities.Lesson{}, nil
				},
			}
			uc := NewListUseCase(storage)

			input := ListInput{Query: tt.query}

			_, err := uc.Execute(input)
			if err != nil {
				t.Fatalf("Execute() error = %v, want nil", err)
			}

			if storage.FindQuery != tt.query {
				t.Errorf("FindQuery = %q, want %q",
					storage.FindQuery, tt.query)
			}
		})
	}
}

func TestListUseCase_Execute_ReturnsLessonsInOrder(t *testing.T) {
	t.Parallel()

	expectedLessons := []entities.Lesson{
		{Title: "First", Symptom: "S1", RootCause: "R1", Fix: []string{"F1"}},
		{Title: "Second", Symptom: "S2", RootCause: "R2", Fix: []string{"F2"}},
		{Title: "Third", Symptom: "S3", RootCause: "R3", Fix: []string{"F3"}},
	}

	storage := &mockListLessonStorage{
		ListFunc: func() ([]entities.Lesson, error) {
			return expectedLessons, nil
		},
	}
	uc := NewListUseCase(storage)

	input := ListInput{Query: ""}

	output, err := uc.Execute(input)
	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	for i, lesson := range output.Lessons {
		if lesson.Title != expectedLessons[i].Title {
			t.Errorf("Lesson[%d].Title = %q, want %q",
				i, lesson.Title, expectedLessons[i].Title)
		}
	}
}

func TestListUseCase_Execute_NilLessonsReturnsEmptySlice(t *testing.T) {
	t.Parallel()

	storage := &mockListLessonStorage{
		ListFunc: func() ([]entities.Lesson, error) {
			return nil, nil // Storage returns nil slice
		},
	}
	uc := NewListUseCase(storage)

	input := ListInput{Query: ""}

	output, err := uc.Execute(input)

	if err != nil {
		t.Fatalf("Execute() error = %v, want nil", err)
	}

	if output == nil {
		t.Fatal("Execute() output = nil, want non-nil")
	}

	// nil slice is acceptable - it's equivalent to empty
	// len() for nil slices is defined as zero
	if len(output.Lessons) != 0 {
		t.Errorf("Execute() Lessons = %v, want nil or empty", output.Lessons)
	}
}
