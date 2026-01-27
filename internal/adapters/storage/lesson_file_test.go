package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
)

func TestNewFileLessonStorage(t *testing.T) {
	t.Parallel()

	storage := NewFileLessonStorage("/repo/root")

	expected := "/repo/root/.kdo/lessons-learned.md"
	if storage.Path() != expected {
		t.Errorf("Path() = %q, want %q", storage.Path(), expected)
	}
}

func TestFileLessonStorage_Add(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := NewFileLessonStorage(tmpDir)

	lesson := validLesson("Test Lesson")

	err := storage.Add(lesson)
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	lessons, err := storage.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 1 {
		t.Errorf("List() returned %d lessons, want 1", len(lessons))
	}

	if lessons[0].Title != lesson.Title {
		t.Errorf("Title = %q, want %q", lessons[0].Title, lesson.Title)
	}
}

func TestFileLessonStorage_Add_ValidationError(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := NewFileLessonStorage(tmpDir)

	lesson := entities.Lesson{Title: ""} // Invalid: empty title

	err := storage.Add(lesson)
	if err == nil {
		t.Fatal("Add() expected error for invalid lesson")
	}
}

func TestFileLessonStorage_Add_DuplicateError(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := NewFileLessonStorage(tmpDir)

	lesson := validLesson("Duplicate Test")

	if err := storage.Add(lesson); err != nil {
		t.Fatalf("First Add() error = %v", err)
	}

	err := storage.Add(lesson)
	if err == nil {
		t.Fatal("Second Add() expected error for duplicate")
	}

	if _, ok := err.(*DuplicateError); !ok {
		t.Errorf("Add() error type = %T, want *DuplicateError", err)
	}
}

func TestFileLessonStorage_List_EmptyFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := NewFileLessonStorage(tmpDir)

	lessons, err := storage.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 0 {
		t.Errorf("List() returned %d lessons, want 0", len(lessons))
	}
}

func TestFileLessonStorage_List_MultipleLessons(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := NewFileLessonStorage(tmpDir)

	lessons := []entities.Lesson{
		validLesson("Lesson One"),
		validLesson("Lesson Two"),
		validLesson("Lesson Three"),
	}

	for _, lesson := range lessons {
		if err := storage.Add(lesson); err != nil {
			t.Fatalf("Add(%q) error = %v", lesson.Title, err)
		}
	}

	result, err := storage.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(result) != len(lessons) {
		t.Errorf("List() returned %d lessons, want %d", len(result), len(lessons))
	}
}

func TestFileLessonStorage_Remove(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := NewFileLessonStorage(tmpDir)

	lesson := validLesson("To Remove")

	if err := storage.Add(lesson); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	err := storage.Remove(lesson.Title)
	if err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	lessons, err := storage.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 0 {
		t.Errorf("List() returned %d lessons after remove, want 0", len(lessons))
	}
}

func TestFileLessonStorage_Remove_NotFound(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := NewFileLessonStorage(tmpDir)

	err := storage.Remove("Nonexistent")
	if err == nil {
		t.Fatal("Remove() expected error for nonexistent lesson")
	}

	if _, ok := err.(*entities.NotFoundError); !ok {
		t.Errorf("Remove() error type = %T, want *entities.NotFoundError", err)
	}
}

func TestFileLessonStorage_Find(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := NewFileLessonStorage(tmpDir)

	addTestLessonsForFind(t, storage)

	tests := []struct {
		name      string
		query     string
		wantCount int
	}{
		{"empty query returns all", "", 3},
		{"match title", "Database", 1},
		{"match symptom", "connection", 2},
		{"case insensitive", "ERROR", 2},
		{"no match", "nonexistent", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := storage.Find(tt.query)
			if err != nil {
				t.Fatalf("Find(%q) error = %v", tt.query, err)
			}

			if len(result) != tt.wantCount {
				t.Errorf("Find(%q) returned %d, want %d", tt.query, len(result), tt.wantCount)
			}
		})
	}
}

// addTestLessonsForFind adds test lessons for the Find test.
func addTestLessonsForFind(t *testing.T, storage *FileLessonStorage) {
	t.Helper()

	lessons := []entities.Lesson{
		validLessonWithSymptom("Database Error", "Connection timeout"),
		validLessonWithSymptom("API Error", "Rate limit exceeded"),
		validLessonWithSymptom("Cache Miss", "Redis connection failed"),
	}

	for _, lesson := range lessons {
		if err := storage.Add(lesson); err != nil {
			t.Fatalf("Add(%q) error = %v", lesson.Title, err)
		}
	}
}

func TestFileLessonStorage_Stats(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := NewFileLessonStorage(tmpDir)

	lesson := validLesson("Stats Test")

	if err := storage.Add(lesson); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	stats, err := storage.Stats()
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	if stats.LessonCount != 1 {
		t.Errorf("LessonCount = %d, want 1", stats.LessonCount)
	}

	if stats.MaxLessons != entities.MaxRepoLessons {
		t.Errorf("MaxLessons = %d, want %d", stats.MaxLessons, entities.MaxRepoLessons)
	}

	if stats.FileSizeBytes <= 0 {
		t.Errorf("FileSizeBytes = %d, want > 0", stats.FileSizeBytes)
	}

	if stats.MaxFileSizeBytes != entities.MaxLessonsFileSize {
		t.Errorf("MaxFileSizeBytes = %d, want %d", stats.MaxFileSizeBytes, entities.MaxLessonsFileSize)
	}
}

func TestFileLessonStorage_Stats_Empty(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := NewFileLessonStorage(tmpDir)

	stats, err := storage.Stats()
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	if stats.LessonCount != 0 {
		t.Errorf("LessonCount = %d, want 0", stats.LessonCount)
	}
}

func TestFileLessonStorage_Persistence(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	// Create storage and add lesson
	storage1 := NewFileLessonStorage(tmpDir)
	lesson := validLesson("Persistent Lesson")

	if err := storage1.Add(lesson); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	// Create new storage instance and verify lesson persists
	storage2 := NewFileLessonStorage(tmpDir)
	lessons, err := storage2.List()

	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 1 {
		t.Errorf("List() returned %d lessons, want 1", len(lessons))
	}

	if lessons[0].Title != lesson.Title {
		t.Errorf("Title = %q, want %q", lessons[0].Title, lesson.Title)
	}
}

func TestFileLessonStorage_CreatesDirectory(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	nestedPath := filepath.Join(tmpDir, "nested", "repo")
	storage := NewFileLessonStorage(nestedPath)

	lesson := validLesson("Directory Test")

	err := storage.Add(lesson)
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	// Verify directory was created
	kdoDir := filepath.Join(nestedPath, ".kdo")
	if _, err := os.Stat(kdoDir); os.IsNotExist(err) {
		t.Errorf(".kdo directory was not created")
	}
}

// validLesson creates a valid lesson for testing.
func validLesson(title string) entities.Lesson {
	return entities.Lesson{
		Title:     title,
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1", "Step 2"},
		Files:     []string{"file.go"},
	}
}

// validLessonWithSymptom creates a valid lesson with a custom symptom.
func validLessonWithSymptom(title, symptom string) entities.Lesson {
	lesson := validLesson(title)
	lesson.Symptom = symptom

	return lesson
}
