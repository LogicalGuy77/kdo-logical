package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepoLessonsPath(t *testing.T) {
	t.Parallel()

	path := RepoLessonsPath()
	expected := ".kdo/lessons-learned.md"

	if path != expected {
		t.Errorf("RepoLessonsPath() = %q, want %q", path, expected)
	}
}

func TestNewFileLessonStore(t *testing.T) {
	t.Parallel()

	repoRoot := "/home/user/project"
	store := NewFileLessonStore(repoRoot)

	expectedPath := filepath.Join(repoRoot, ".kdo", "lessons-learned.md")
	if store.Path() != expectedPath {
		t.Errorf("Path() = %q, want %q", store.Path(), expectedPath)
	}
}

func TestFileLessonStore_Add_Valid(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	lesson := Lesson{
		Title:     "Docker build fails on M1",
		Symptom:   "exec format error when running container",
		RootCause: "Base image doesn't support ARM64",
		Fix:       []string{"Add --platform linux/amd64 to build command"},
		Files:     []string{"Dockerfile"},
	}

	if err := store.Add(lesson); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 1 {
		t.Errorf("List() returned %d lessons, want 1", len(lessons))
	}

	if lessons[0].Title != lesson.Title {
		t.Errorf("Saved lesson title = %q, want %q", lessons[0].Title, lesson.Title)
	}
}

func TestFileLessonStore_Add_EmptyTitle(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	lesson := Lesson{
		Title:     "",
		Symptom:   "test symptom",
		RootCause: "test cause",
		Fix:       []string{"test fix"},
	}

	err := store.Add(lesson)
	if err == nil {
		t.Error("Add() should return error")
	}

	if _, ok := err.(*ErrValidation); !ok {
		t.Errorf("Add() error type = %T, want *ErrValidation", err)
	}
}

func TestFileLessonStore_Add_EmptySymptom(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	lesson := Lesson{
		Title:     "Test Title",
		Symptom:   "",
		RootCause: "test cause",
		Fix:       []string{"test fix"},
	}

	err := store.Add(lesson)
	if err == nil {
		t.Error("Add() should return error")
	}

	if _, ok := err.(*ErrValidation); !ok {
		t.Errorf("Add() error type = %T, want *ErrValidation", err)
	}
}

func TestFileLessonStore_Add_Duplicate(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	lesson := Lesson{
		Title:     "Duplicate Test",
		Symptom:   "test symptom",
		RootCause: "test cause",
		Fix:       []string{"test fix"},
	}

	if err := store.Add(lesson); err != nil {
		t.Fatalf("First Add() error = %v", err)
	}

	err := store.Add(lesson)
	if err == nil {
		t.Fatal("Second Add() should return error for duplicate")
	}

	if _, ok := err.(*ErrDuplicate); !ok {
		t.Errorf("Add() error type = %T, want *ErrDuplicate", err)
	}

	if !strings.Contains(err.Error(), "Duplicate Test") {
		t.Errorf("Error message should contain title, got: %v", err)
	}
}

func TestFileLessonStore_Add_CapacityLimit(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	for i := 0; i < MaxRepoLessons; i++ {
		lesson := Lesson{
			Title:     "Lesson " + itoa(i+1),
			Symptom:   "symptom",
			RootCause: "cause",
			Fix:       []string{"fix"},
		}

		if err := store.Add(lesson); err != nil {
			t.Fatalf("Add() lesson %d error = %v", i+1, err)
		}
	}

	extraLesson := Lesson{
		Title:     "Extra Lesson",
		Symptom:   "symptom",
		RootCause: "cause",
		Fix:       []string{"fix"},
	}

	err := store.Add(extraLesson)
	if err == nil {
		t.Fatal("Add() should return error when at capacity")
	}

	if _, ok := err.(*ErrCapacity); !ok {
		t.Errorf("Add() error type = %T, want *ErrCapacity", err)
	}
}

func TestFileLessonStore_List_Empty(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 0 {
		t.Errorf("List() returned %d lessons, want 0", len(lessons))
	}
}

func TestFileLessonStore_List_Multiple(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	for i := 0; i < 3; i++ {
		lesson := Lesson{
			Title:     "Lesson " + itoa(i+1),
			Symptom:   "symptom " + itoa(i+1),
			RootCause: "cause " + itoa(i+1),
			Fix:       []string{"fix " + itoa(i+1)},
		}

		if addErr := store.Add(lesson); addErr != nil {
			t.Fatalf("Add() error = %v", addErr)
		}
	}

	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 3 {
		t.Errorf("List() returned %d lessons, want 3", len(lessons))
	}

	for i, lesson := range lessons {
		expected := "Lesson " + itoa(i+1)
		if lesson.Title != expected {
			t.Errorf("Lesson %d title = %q, want %q", i, lesson.Title, expected)
		}
	}
}

func TestFileLessonStore_Remove(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	for i := 0; i < 3; i++ {
		lesson := Lesson{
			Title:     "Lesson " + itoa(i+1),
			Symptom:   "symptom",
			RootCause: "cause",
			Fix:       []string{"fix"},
		}

		if addErr := store.Add(lesson); addErr != nil {
			t.Fatalf("Add() error = %v", addErr)
		}
	}

	if err := store.Remove("Lesson 2"); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 2 {
		t.Errorf("List() returned %d lessons, want 2", len(lessons))
	}

	if lessons[0].Title != "Lesson 1" || lessons[1].Title != "Lesson 3" {
		t.Errorf("Wrong lessons remain: %v", lessons)
	}
}

func TestFileLessonStore_Remove_NotFound(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	err := store.Remove("Nonexistent")
	if err == nil {
		t.Fatal("Remove() should return error for nonexistent lesson")
	}

	if _, ok := err.(*ErrNotFound); !ok {
		t.Errorf("Remove() error type = %T, want *ErrNotFound", err)
	}
}

func TestFileLessonStore_Check_Empty(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	stats, err := store.Check()
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}

	if stats.Count != 0 {
		t.Errorf("Count = %d, want 0", stats.Count)
	}

	if stats.RemainingSlots != MaxRepoLessons {
		t.Errorf("RemainingSlots = %d, want %d", stats.RemainingSlots, MaxRepoLessons)
	}
}

func TestFileLessonStore_Check_WithLessons(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	for i := 0; i < 5; i++ {
		lesson := Lesson{
			Title:     "Lesson " + itoa(i+1),
			Symptom:   "symptom",
			RootCause: "cause",
			Fix:       []string{"fix"},
		}

		if addErr := store.Add(lesson); addErr != nil {
			t.Fatalf("Add() error = %v", addErr)
		}
	}

	stats, err := store.Check()
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}

	if stats.Count != 5 {
		t.Errorf("Count = %d, want 5", stats.Count)
	}

	if stats.RemainingSlots != MaxRepoLessons-5 {
		t.Errorf("RemainingSlots = %d, want %d", stats.RemainingSlots, MaxRepoLessons-5)
	}

	if stats.TotalSize <= 0 {
		t.Errorf("TotalSize = %d, want > 0", stats.TotalSize)
	}

	if stats.RemainingBytes != MaxLessonsFileSize-stats.TotalSize {
		t.Errorf("RemainingBytes = %d, want %d", stats.RemainingBytes, MaxLessonsFileSize-stats.TotalSize)
	}
}

func createTestLessonsForFind(t *testing.T, store *FileLessonStore) {
	t.Helper()

	lessons := []Lesson{
		{
			Title:     "Docker build fails",
			Symptom:   "exec format error",
			RootCause: "ARM64 incompatibility",
			Fix:       []string{"Add platform flag"},
			Files:     []string{"Dockerfile"},
		},
		{
			Title:     "Tests require DATABASE_URL",
			Symptom:   "connection refused",
			RootCause: "Missing environment variable",
			Fix:       []string{"Set DATABASE_URL"},
			Files:     []string{".env.test"},
		},
		{
			Title:     "Build timeout",
			Symptom:   "process killed",
			RootCause: "Resource limits",
			Fix:       []string{"Increase timeout"},
		},
	}

	for _, lesson := range lessons {
		if err := store.Add(lesson); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
	}
}

func TestFileLessonStore_Find(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		query     string
		wantCount int
	}{
		{"find by title", "Docker", 1},
		{"find by symptom", "connection", 1},
		{"find by root cause", "ARM64", 1},
		{"find by fix step", "timeout", 1},
		{"find by file", "Dockerfile", 1},
		{"case insensitive", "docker", 1},
		{"no matches", "nonexistent", 0},
		{"empty query returns all", "", 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tmpDir := t.TempDir()
			store := NewFileLessonStore(tmpDir)
			createTestLessonsForFind(t, store)

			results, err := store.Find(tt.query)
			if err != nil {
				t.Fatalf("Find() error = %v", err)
			}

			if len(results) != tt.wantCount {
				t.Errorf("Find(%q) returned %d results, want %d", tt.query, len(results), tt.wantCount)
			}
		})
	}
}

func TestFileLessonStore_FileNotFound(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 0 {
		t.Errorf("List() returned %v, want empty slice", lessons)
	}
}

func TestFileLessonStore_MalformedMarkdown(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	malformedContent := `# Lessons Learned

## Missing Required Fields

This lesson is missing symptom, root cause, and fix.
`

	if err := os.WriteFile(store.Path(), []byte(malformedContent), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := store.List()
	if err == nil {
		t.Fatal("List() should return error for malformed markdown")
	}

	if !strings.Contains(err.Error(), "parse") {
		t.Errorf("Error should mention parse, got: %v", err)
	}
}

func TestFileLessonStore_AtomicWrite(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	lesson := Lesson{
		Title:     "Atomic Write Test",
		Symptom:   "test symptom",
		RootCause: "test cause",
		Fix:       []string{"test fix"},
	}

	if err := store.Add(lesson); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	info, err := os.Stat(store.Path())
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	perm := info.Mode().Perm()
	if perm != 0o644 {
		t.Errorf("File permissions = %o, want 0644", perm)
	}
}

func TestFileLessonStore_CreatesDirectory(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	nestedPath := filepath.Join(tmpDir, "nested", "repo")
	store := NewFileLessonStore(nestedPath)

	lesson := Lesson{
		Title:     "Directory Creation Test",
		Symptom:   "test symptom",
		RootCause: "test cause",
		Fix:       []string{"test fix"},
	}

	if err := store.Add(lesson); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	kdoDir := filepath.Join(nestedPath, ".kdo")
	if _, err := os.Stat(kdoDir); os.IsNotExist(err) {
		t.Error(".kdo directory was not created")
	}
}

func TestFileLessonStore_FileSizeLimit(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	largeSymptom := strings.Repeat("word ", 100)
	addedCount := addLessonsUntilLimit(t, store, largeSymptom)

	if addedCount == 0 {
		t.Error("Should have been able to add at least one lesson")
	}

	stats, err := store.Check()
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}

	if stats.TotalSize > MaxLessonsFileSize {
		t.Errorf("TotalSize = %d, exceeds limit of %d", stats.TotalSize, MaxLessonsFileSize)
	}
}

// addLessonsUntilLimit adds lessons until a limit is reached.
func addLessonsUntilLimit(t *testing.T, store *FileLessonStore, symptom string) int {
	t.Helper()

	var addedCount int
	for i := 0; i < MaxRepoLessons; i++ {
		lesson := Lesson{
			Title:     "Large Lesson " + itoa(i+1),
			Symptom:   symptom,
			RootCause: "This is a root cause with some words",
			Fix:       []string{"Step one", "Step two", "Step three"},
			Files:     []string{"file1.go", "file2.go"},
		}

		err := store.Add(lesson)
		if err != nil {
			if isExpectedLimitError(err) {
				break
			}

			t.Fatalf("Add() unexpected error = %v", err)
		}

		addedCount++
	}

	return addedCount
}

// isExpectedLimitError checks if the error is a size or capacity limit error.
func isExpectedLimitError(err error) bool {
	if _, ok := err.(*ErrValidation); ok && strings.Contains(err.Error(), "file size") {
		return true
	}

	if _, ok := err.(*ErrCapacity); ok {
		return true
	}

	return false
}

// =============================================================================
// Edge Case Tests for Task 6.4
// Validates: Requirements 9.1
// =============================================================================

// TestFileLessonStore_List_FileNotFound_ReturnsEmptySlice tests that List()
// returns an empty slice (not an error) when the file doesn't exist.
func TestFileLessonStore_List_FileNotFound_ReturnsEmptySlice(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	// Verify file doesn't exist
	if _, err := os.Stat(store.Path()); !os.IsNotExist(err) {
		t.Fatal("File should not exist before test")
	}

	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() should not return error for non-existent file, got: %v", err)
	}

	if lessons == nil {
		t.Error("List() should return empty slice, not nil")
	}

	if len(lessons) != 0 {
		t.Errorf("List() returned %d lessons, want 0", len(lessons))
	}
}

// TestFileLessonStore_Add_CreatesFileAndDirectory tests that Add() creates
// both the directory and file if they don't exist.
func TestFileLessonStore_Add_CreatesFileAndDirectory(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	deepPath := filepath.Join(tmpDir, "deep", "nested", "path")
	store := NewFileLessonStore(deepPath)
	kdoDir := filepath.Join(deepPath, ".kdo")

	verifyPathNotExists(t, kdoDir, ".kdo directory should not exist before test")

	lesson := createSimpleLesson("Test Lesson")
	if err := store.Add(lesson); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	verifyPathExists(t, kdoDir, ".kdo directory was not created")
	verifyPathExists(t, store.Path(), "lessons-learned.md file was not created")
	verifyLessonCount(t, store, 1)
}

// verifyPathNotExists checks that a path does not exist.
func verifyPathNotExists(t *testing.T, path, msg string) {
	t.Helper()

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal(msg)
	}
}

// verifyPathExists checks that a path exists.
func verifyPathExists(t *testing.T, path, msg string) {
	t.Helper()

	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Error(msg)
	}
}

// verifyLessonCount checks that the store contains the expected number of lessons.
func verifyLessonCount(t *testing.T, store *FileLessonStore, expected int) {
	t.Helper()

	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != expected {
		t.Errorf("List() returned %d lessons, want %d", len(lessons), expected)
	}
}

// createSimpleLesson creates a minimal valid lesson for testing.
func createSimpleLesson(title string) Lesson {
	return Lesson{
		Title:     title,
		Symptom:   "test symptom",
		RootCause: "test cause",
		Fix:       []string{"test fix"},
	}
}

// TestFileLessonStore_MalformedMarkdown_MissingSymptom tests handling of
// Markdown with missing Symptom section.
func TestFileLessonStore_MalformedMarkdown_MissingSymptom(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	malformedContent := `# Lessons Learned

## Test Lesson

**Root Cause**: test cause

**Fix**:
1. test fix
`

	if err := os.WriteFile(store.Path(), []byte(malformedContent), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := store.List()
	if err == nil {
		t.Fatal("List() should return error for missing Symptom")
	}

	if !strings.Contains(err.Error(), "Symptom") {
		t.Errorf("Error should mention Symptom, got: %v", err)
	}
}

// TestFileLessonStore_MalformedMarkdown_MissingRootCause tests handling of
// Markdown with missing Root Cause section.
func TestFileLessonStore_MalformedMarkdown_MissingRootCause(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	malformedContent := `# Lessons Learned

## Test Lesson

**Symptom**: test symptom

**Fix**:
1. test fix
`

	if err := os.WriteFile(store.Path(), []byte(malformedContent), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := store.List()
	if err == nil {
		t.Fatal("List() should return error for missing Root Cause")
	}

	if !strings.Contains(err.Error(), "Root Cause") {
		t.Errorf("Error should mention Root Cause, got: %v", err)
	}
}

// TestFileLessonStore_MalformedMarkdown_MissingFix tests handling of
// Markdown with missing Fix section.
func TestFileLessonStore_MalformedMarkdown_MissingFix(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	malformedContent := `# Lessons Learned

## Test Lesson

**Symptom**: test symptom

**Root Cause**: test cause
`

	if err := os.WriteFile(store.Path(), []byte(malformedContent), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := store.List()
	if err == nil {
		t.Fatal("List() should return error for missing Fix")
	}

	if !strings.Contains(err.Error(), "fix") {
		t.Errorf("Error should mention fix, got: %v", err)
	}
}

// TestFileLessonStore_MalformedMarkdown_MissingTitle tests handling of
// Markdown with missing title (## heading).
func TestFileLessonStore_MalformedMarkdown_MissingTitle(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	// Content with ## but no actual lesson title format
	malformedContent := `# Lessons Learned

**Symptom**: test symptom

**Root Cause**: test cause

**Fix**:
1. test fix
`

	if err := os.WriteFile(store.Path(), []byte(malformedContent), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	// This should return empty since there's no ## title to parse
	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	// No lessons should be parsed since there's no ## title
	if len(lessons) != 0 {
		t.Errorf("List() returned %d lessons, want 0 (no valid lesson sections)", len(lessons))
	}
}

// TestFileLessonStore_MalformedMarkdown_EmptyFixSteps tests handling of
// Markdown with empty fix steps.
func TestFileLessonStore_MalformedMarkdown_EmptyFixSteps(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	malformedContent := `# Lessons Learned

## Test Lesson

**Symptom**: test symptom

**Root Cause**: test cause

**Fix**:
`

	if err := os.WriteFile(store.Path(), []byte(malformedContent), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := store.List()
	if err == nil {
		t.Fatal("List() should return error for empty fix steps")
	}

	if !strings.Contains(err.Error(), "fix") {
		t.Errorf("Error should mention fix, got: %v", err)
	}
}

// TestFileLessonStore_SizeLimitEnforcement tests that adding a lesson that
// would exceed MaxLessonsFileSize returns ErrValidation.
func TestFileLessonStore_SizeLimitEnforcement(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)
	largeContent := strings.Repeat("word ", 80)

	lastErr := addLargeLessonsUntilLimit(t, store, largeContent)

	if lastErr == nil {
		t.Fatal("Should have hit a limit")
	}

	verifyLimitError(t, lastErr)
	verifySizeWithinLimit(t, store)
}

// addLargeLessonsUntilLimit adds large lessons until a limit is reached.
func addLargeLessonsUntilLimit(t *testing.T, store *FileLessonStore, content string) error {
	t.Helper()

	var lastErr error
	for i := range MaxRepoLessons {
		lesson := Lesson{
			Title:     "Large Lesson " + itoa(i+1),
			Symptom:   content,
			RootCause: content,
			Fix:       []string{content, content},
			Files:     []string{"file1.go", "file2.go", "file3.go"},
		}

		lastErr = store.Add(lesson)
		if lastErr != nil {
			break
		}
	}

	return lastErr
}

// verifyLimitError checks that the error is either ErrValidation or ErrCapacity.
func verifyLimitError(t *testing.T, err error) {
	t.Helper()

	_, isValidation := err.(*ErrValidation)
	_, isCapacity := err.(*ErrCapacity)

	if !isValidation && !isCapacity {
		t.Errorf("Expected ErrValidation or ErrCapacity, got: %T - %v", err, err)
	}
}

// verifySizeWithinLimit checks that the store's total size is within limits.
func verifySizeWithinLimit(t *testing.T, store *FileLessonStore) {
	t.Helper()

	stats, err := store.Check()
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}

	if stats.TotalSize > MaxLessonsFileSize {
		t.Errorf("TotalSize = %d, exceeds limit of %d", stats.TotalSize, MaxLessonsFileSize)
	}
}

// TestFileLessonStore_Find_EmptyStore tests Find() on an empty store.
func TestFileLessonStore_Find_EmptyStore(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	results, err := store.Find("anything")
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}

	if len(results) != 0 {
		t.Errorf("Find() returned %d results, want 0", len(results))
	}
}

// TestFileLessonStore_Find_PartialMatch tests Find() with partial string matches.
func TestFileLessonStore_Find_PartialMatch(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)
	addDockerLesson(t, store)

	tests := []struct {
		name      string
		query     string
		wantMatch bool
	}{
		{"partial title match", "build", true},
		{"partial symptom match", "format", true},
		{"partial root cause match", "ARM", true},
		{"partial fix match", "platform", true},
		{"partial file match", "compose", true},
		{"no match", "kubernetes", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			verifyFindMatch(t, store, tt.query, tt.wantMatch)
		})
	}
}

// addDockerLesson adds a Docker-related lesson for testing Find().
func addDockerLesson(t *testing.T, store *FileLessonStore) {
	t.Helper()

	lesson := Lesson{
		Title:     "Docker build fails on M1 Mac",
		Symptom:   "exec format error when running container",
		RootCause: "Base image doesn't support ARM64 architecture",
		Fix:       []string{"Add --platform linux/amd64 to build command"},
		Files:     []string{"Dockerfile", "docker-compose.yml"},
	}

	if err := store.Add(lesson); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
}

// verifyFindMatch checks that Find() returns the expected match result.
func verifyFindMatch(t *testing.T, store *FileLessonStore, query string, wantMatch bool) {
	t.Helper()

	results, err := store.Find(query)
	if err != nil {
		t.Fatalf("Find() error = %v", err)
	}

	gotMatch := len(results) > 0
	if gotMatch != wantMatch {
		t.Errorf("Find(%q) match = %v, want %v", query, gotMatch, wantMatch)
	}
}

// TestFileLessonStore_Remove_EmptyStore tests Remove() on an empty store
// (file doesn't exist).
func TestFileLessonStore_Remove_EmptyStore(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	err := store.Remove("Nonexistent")
	if err == nil {
		t.Fatal("Remove() should return error for empty store")
	}

	if _, ok := err.(*ErrNotFound); !ok {
		t.Errorf("Remove() error type = %T, want *ErrNotFound", err)
	}
}

// TestFileLessonStore_Check_NonExistentFile tests Check() when the file
// doesn't exist.
func TestFileLessonStore_Check_NonExistentFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	stats, err := store.Check()
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}

	if stats.Count != 0 {
		t.Errorf("Count = %d, want 0", stats.Count)
	}

	if stats.RemainingSlots != MaxRepoLessons {
		t.Errorf("RemainingSlots = %d, want %d", stats.RemainingSlots, MaxRepoLessons)
	}

	if stats.RemainingBytes != MaxLessonsFileSize-stats.TotalSize {
		t.Errorf("RemainingBytes = %d, want %d", stats.RemainingBytes, MaxLessonsFileSize-stats.TotalSize)
	}
}

// TestFileLessonStore_Check_CorrectStatistics tests that Check() returns
// accurate statistics.
func TestFileLessonStore_Check_CorrectStatistics(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)
	addNumberedLessons(t, store, 3)

	stats, err := store.Check()
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}

	verifyStatistics(t, stats, 3)
	verifyFileSizeMatchesStats(t, store, stats)
}

// addNumberedLessons adds n numbered lessons to the store.
func addNumberedLessons(t *testing.T, store *FileLessonStore, n int) {
	t.Helper()

	for i := range n {
		lesson := Lesson{
			Title:     "Lesson " + itoa(i+1),
			Symptom:   "symptom " + itoa(i+1),
			RootCause: "cause " + itoa(i+1),
			Fix:       []string{"fix step " + itoa(i+1)},
			Files:     []string{"file" + itoa(i+1) + ".go"},
		}

		if err := store.Add(lesson); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
	}
}

// verifyStatistics checks that stats have expected values.
func verifyStatistics(t *testing.T, stats Stats, expectedCount int) {
	t.Helper()

	if stats.Count != expectedCount {
		t.Errorf("Count = %d, want %d", stats.Count, expectedCount)
	}

	expectedSlots := MaxRepoLessons - expectedCount
	if stats.RemainingSlots != expectedSlots {
		t.Errorf("RemainingSlots = %d, want %d", stats.RemainingSlots, expectedSlots)
	}

	if stats.TotalSize <= 0 {
		t.Errorf("TotalSize = %d, want > 0", stats.TotalSize)
	}

	expectedBytes := MaxLessonsFileSize - stats.TotalSize
	if stats.RemainingBytes != expectedBytes {
		t.Errorf("RemainingBytes = %d, want %d", stats.RemainingBytes, expectedBytes)
	}
}

// verifyFileSizeMatchesStats checks that the actual file size matches stats.
func verifyFileSizeMatchesStats(t *testing.T, store *FileLessonStore, stats Stats) {
	t.Helper()

	content, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	if stats.TotalSize != len(content) {
		t.Errorf("TotalSize = %d, actual file size = %d", stats.TotalSize, len(content))
	}
}

// TestFileLessonStore_MalformedMarkdown_CorruptedFile tests handling of
// completely corrupted/binary content.
func TestFileLessonStore_MalformedMarkdown_CorruptedFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	// Write some random bytes that aren't valid markdown
	corruptedContent := []byte{0x00, 0x01, 0x02, 0xFF, 0xFE, 0xFD}

	if err := os.WriteFile(store.Path(), corruptedContent, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	// Should return empty since there's no valid ## title
	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() should handle corrupted content gracefully, got error: %v", err)
	}

	if len(lessons) != 0 {
		t.Errorf("List() returned %d lessons, want 0 for corrupted content", len(lessons))
	}
}

// TestFileLessonStore_MalformedMarkdown_OnlyHeader tests handling of
// file with only the header and no lessons.
func TestFileLessonStore_MalformedMarkdown_OnlyHeader(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	headerOnlyContent := `# Lessons Learned

> Repository-specific operational knowledge. Auto-consulted by AI agents.
> Maximum 25 lessons to prevent context bloat.

`

	if err := os.WriteFile(store.Path(), []byte(headerOnlyContent), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 0 {
		t.Errorf("List() returned %d lessons, want 0 for header-only file", len(lessons))
	}
}

// TestFileLessonStore_MalformedMarkdown_EmptyFile tests handling of
// an empty file.
func TestFileLessonStore_MalformedMarkdown_EmptyFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	if err := os.WriteFile(store.Path(), []byte(""), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 0 {
		t.Errorf("List() returned %d lessons, want 0 for empty file", len(lessons))
	}
}
