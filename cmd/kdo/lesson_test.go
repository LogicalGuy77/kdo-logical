package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/actualyze-ai/kdo/internal/adapters/storage"
	"github.com/actualyze-ai/kdo/internal/entities"
)

// TestFormatFilesList tests the formatFilesList helper function.
func TestFormatFilesList(t *testing.T) {
	t.Run("empty list", func(t *testing.T) {
		if result := formatFilesList([]string{}); result != "-" {
			t.Errorf("formatFilesList([]) = %q, want '-'", result)
		}
	})

	t.Run("nil list", func(t *testing.T) {
		if result := formatFilesList(nil); result != "-" {
			t.Errorf("formatFilesList(nil) = %q, want '-'", result)
		}
	})

	t.Run("single file", func(t *testing.T) {
		if result := formatFilesList([]string{"main.go"}); result != "main.go" {
			t.Errorf("formatFilesList([main.go]) = %q, want 'main.go'", result)
		}
	})

	t.Run("two files", func(t *testing.T) {
		result := formatFilesList([]string{"main.go", "config.go"})
		if result != "main.go, config.go" {
			t.Errorf("formatFilesList() = %q, want 'main.go, config.go'", result)
		}
	})

	t.Run("three files", func(t *testing.T) {
		result := formatFilesList([]string{"main.go", "config.go", "helpers.go"})
		if result != "main.go, config.go (+1 more)" {
			t.Errorf("formatFilesList() = %q, want 'main.go, config.go (+1 more)'", result)
		}
	})

	t.Run("five files", func(t *testing.T) {
		result := formatFilesList([]string{"a.go", "b.go", "c.go", "d.go", "e.go"})
		if result != "a.go, b.go (+3 more)" {
			t.Errorf("formatFilesList() = %q, want 'a.go, b.go (+3 more)'", result)
		}
	})
}

// TestTruncateString tests the truncateString helper function.
func TestTruncateString(t *testing.T) {
	t.Run("empty string", func(t *testing.T) {
		if result := truncateString("", 10); result != "" {
			t.Errorf("truncateString('', 10) = %q, want ''", result)
		}
	})

	t.Run("string shorter than max", func(t *testing.T) {
		if result := truncateString("hello", 10); result != "hello" {
			t.Errorf("truncateString('hello', 10) = %q, want 'hello'", result)
		}
	})

	t.Run("string equal to max", func(t *testing.T) {
		if result := truncateString("hello", 5); result != "hello" {
			t.Errorf("truncateString('hello', 5) = %q, want 'hello'", result)
		}
	})

	t.Run("string longer than max", func(t *testing.T) {
		if result := truncateString("hello world", 8); result != "hello..." {
			t.Errorf("truncateString('hello world', 8) = %q, want 'hello...'", result)
		}
	})

	t.Run("long string truncated", func(t *testing.T) {
		input := "This is a very long string that needs truncation"
		expected := "This is a very lo..."
		if result := truncateString(input, 20); result != expected {
			t.Errorf("truncateString() = %q, want %q", result, expected)
		}
	})

	t.Run("max length 3 edge case", func(t *testing.T) {
		if result := truncateString("hello", 3); result != "..." {
			t.Errorf("truncateString('hello', 3) = %q, want '...'", result)
		}
	})
}

// TestGetSessionID tests the getSessionID function.
func TestGetSessionID(t *testing.T) {
	// Save original env and restore after test
	originalEnv := os.Getenv("KDO_SESSION_ID")
	defer func() {
		if originalEnv != "" {
			_ = os.Setenv("KDO_SESSION_ID", originalEnv)
		} else {
			_ = os.Unsetenv("KDO_SESSION_ID")
		}
	}()

	t.Run("returns cli when env not set", func(t *testing.T) {
		_ = os.Unsetenv("KDO_SESSION_ID")
		if result := getSessionID(); result != "cli" {
			t.Errorf("getSessionID() = %q, want %q", result, "cli")
		}
	})

	t.Run("returns env value when set", func(t *testing.T) {
		_ = os.Setenv("KDO_SESSION_ID", "test-session-123")
		if result := getSessionID(); result != "test-session-123" {
			t.Errorf("getSessionID() = %q, want %q", result, "test-session-123")
		}
	})

	t.Run("returns cli when env is empty string", func(t *testing.T) {
		_ = os.Setenv("KDO_SESSION_ID", "")
		if result := getSessionID(); result != "cli" {
			t.Errorf("getSessionID() = %q, want %q", result, "cli")
		}
	})
}

// TestPromptString tests the promptString function.
func TestPromptString(t *testing.T) {
	t.Run("simple input", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("hello\n"))
		result, err := promptString(reader, "Test")
		if err != nil || result != "hello" {
			t.Errorf("promptString() = %q, %v; want 'hello', nil", result, err)
		}
	})

	t.Run("input with spaces trimmed", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("  hello world  \n"))
		result, err := promptString(reader, "Test")
		if err != nil || result != "hello world" {
			t.Errorf("promptString() = %q, %v; want 'hello world', nil", result, err)
		}
	})

	t.Run("empty input", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("\n"))
		result, err := promptString(reader, "Test")
		if err != nil || result != "" {
			t.Errorf("promptString() = %q, %v; want '', nil", result, err)
		}
	})

	t.Run("input with tabs", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("\thello\t\n"))
		result, err := promptString(reader, "Test")
		if err != nil || result != "hello" {
			t.Errorf("promptString() = %q, %v; want 'hello', nil", result, err)
		}
	})
}

// TestPromptStringList tests the promptStringList function.
func TestPromptStringList(t *testing.T) {
	t.Run("single item", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("item1\n\n"))
		result, err := promptStringList(reader, "Test")
		if err != nil || len(result) != 1 || result[0] != "item1" {
			t.Errorf("promptStringList() = %v, %v; want [item1], nil", result, err)
		}
	})

	t.Run("multiple items", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("item1\nitem2\nitem3\n\n"))
		result, err := promptStringList(reader, "Test")
		if err != nil || len(result) != 3 {
			t.Errorf("promptStringList() = %v, %v; want 3 items, nil", result, err)
		}
	})

	t.Run("empty list", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("\n"))
		result, err := promptStringList(reader, "Test")
		if err != nil || result != nil {
			t.Errorf("promptStringList() = %v, %v; want nil, nil", result, err)
		}
	})
}

// TestPromptLessonDetails tests the promptLessonDetails function.
func TestPromptLessonDetails(t *testing.T) {
	input := "Test Title\nTest Symptom\nTest Root Cause\nFix Step 1\nFix Step 2\n\nfile1.go\nfile2.go\n\n"
	reader := bufio.NewReader(strings.NewReader(input))

	lesson, err := promptLessonDetails(reader)
	if err != nil {
		t.Fatalf("promptLessonDetails() error = %v", err)
	}

	if lesson.Title != "Test Title" {
		t.Errorf("lesson.Title = %q, want %q", lesson.Title, "Test Title")
	}
	if lesson.Symptom != "Test Symptom" {
		t.Errorf("lesson.Symptom = %q, want %q", lesson.Symptom, "Test Symptom")
	}
	if lesson.RootCause != "Test Root Cause" {
		t.Errorf("lesson.RootCause = %q, want %q", lesson.RootCause, "Test Root Cause")
	}
	if len(lesson.Fix) != 2 {
		t.Errorf("len(lesson.Fix) = %d, want %d", len(lesson.Fix), 2)
	}
	if len(lesson.Files) != 2 {
		t.Errorf("len(lesson.Files) = %d, want %d", len(lesson.Files), 2)
	}
}

// setupTestDir creates a temp directory and changes to it, returning cleanup function.
func setupTestDir(t *testing.T) (tmpDir string, cleanup func()) {
	t.Helper()
	tmpDir = t.TempDir()

	originalWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to change to temp directory: %v", err)
	}

	cleanup = func() {
		if chErr := os.Chdir(originalWd); chErr != nil {
			t.Errorf("failed to restore working directory: %v", chErr)
		}
	}

	return tmpDir, cleanup
}

// TestRunLessonListEmpty tests runLessonList with no lessons.
func TestRunLessonListEmpty(t *testing.T) {
	_, cleanup := setupTestDir(t)
	defer cleanup()

	err := runLessonList()
	if err != nil {
		t.Errorf("runLessonList() error = %v", err)
	}
}

// TestRunLessonListWithLessons tests runLessonList with lessons.
func TestRunLessonListWithLessons(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create .kdo directory: %v", err)
	}

	store := storage.NewFileLessonStorage(tmpDir)
	lesson := entities.Lesson{
		Title:     "Test Lesson",
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1", "Step 2"},
		Files:     []string{"main.go"},
	}
	if err := store.Add(lesson); err != nil {
		t.Fatalf("failed to add lesson: %v", err)
	}

	err := runLessonList()
	if err != nil {
		t.Errorf("runLessonList() error = %v", err)
	}
}

// TestRunLessonCheckEmpty tests runLessonCheck with no lessons.
func TestRunLessonCheckEmpty(t *testing.T) {
	_, cleanup := setupTestDir(t)
	defer cleanup()

	err := runLessonCheck()
	if err != nil {
		t.Errorf("runLessonCheck() error = %v", err)
	}
}

// TestRunLessonCheckWithLessons tests runLessonCheck with lessons.
func TestRunLessonCheckWithLessons(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create .kdo directory: %v", err)
	}

	store := storage.NewFileLessonStorage(tmpDir)
	lesson := entities.Lesson{
		Title:     "Test Lesson",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Fix step"},
		Files:     []string{"test.go"},
	}
	if err := store.Add(lesson); err != nil {
		t.Fatalf("failed to add lesson: %v", err)
	}

	err := runLessonCheck()
	if err != nil {
		t.Errorf("runLessonCheck() error = %v", err)
	}
}

// TestRunLessonRemoveNonExistent tests removing a non-existent lesson.
func TestRunLessonRemoveNonExistent(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create .kdo directory: %v", err)
	}

	err := runLessonRemove("Non-existent Lesson")
	if err == nil {
		t.Error("runLessonRemove() expected error for non-existent lesson")
	}
}

// TestRunLessonRemoveExisting tests removing an existing lesson.
func TestRunLessonRemoveExisting(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create .kdo directory: %v", err)
	}

	store := storage.NewFileLessonStorage(tmpDir)
	lesson := entities.Lesson{
		Title:     "Lesson to Remove",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Fix step"},
		Files:     []string{"test.go"},
	}
	if err := store.Add(lesson); err != nil {
		t.Fatalf("failed to add lesson: %v", err)
	}

	err := runLessonRemove("Lesson to Remove")
	if err != nil {
		t.Errorf("runLessonRemove() error = %v", err)
	}

	// Verify lesson was removed
	lessons, err := store.List()
	if err != nil {
		t.Fatalf("failed to list lessons: %v", err)
	}
	for _, l := range lessons {
		if l.Title == "Lesson to Remove" {
			t.Error("lesson was not removed")
		}
	}
}

// TestRunLessonSaveNonExistent tests saving a non-existent issue.
func TestRunLessonSaveNonExistent(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create .kdo directory: %v", err)
	}

	err := runLessonSave("Non-existent Issue")
	if err == nil {
		t.Error("runLessonSave() expected error for non-existent issue")
	}
}

// TestRunLessonSaveExisting tests saving an existing issue.
func TestRunLessonSaveExisting(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create .kdo directory: %v", err)
	}

	sessionID := "test-session-save"
	_ = os.Setenv("KDO_SESSION_ID", sessionID)
	defer func() { _ = os.Unsetenv("KDO_SESSION_ID") }()

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	createTestIssue(t, cwd, sessionID)

	if saveErr := runLessonSave("Issue to Promote"); saveErr != nil {
		t.Errorf("runLessonSave() error = %v", saveErr)
	}

	verifyLessonCreated(t, cwd, "Issue to Promote")
}

// createTestIssue creates a test issue in session memory.
func createTestIssue(t *testing.T, cwd, sessionID string) {
	t.Helper()
	sessionStore := storage.NewFileSessionStorage(cwd, sessionID)
	issue := entities.Issue{
		Title:     "Issue to Promote",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		FixSteps:  []string{"Fix step 1"},
		Files:     []string{"test.go"},
		Commands:  []string{"go test"},
	}
	session, err := sessionStore.Load()
	if err != nil {
		t.Fatalf("failed to load session: %v", err)
	}
	if addErr := session.AddIssue(issue); addErr != nil {
		t.Fatalf("failed to add issue: %v", addErr)
	}
	if saveErr := sessionStore.Save(session); saveErr != nil {
		t.Fatalf("failed to save session: %v", saveErr)
	}
}

// verifyLessonCreated verifies that a lesson with the given title exists.
func verifyLessonCreated(t *testing.T, cwd, title string) {
	t.Helper()
	lessonStore := storage.NewFileLessonStorage(cwd)
	lessons, listErr := lessonStore.List()
	if listErr != nil {
		t.Fatalf("failed to list lessons: %v", listErr)
	}

	for _, l := range lessons {
		if l.Title == title {
			return
		}
	}
	t.Errorf("lesson %q was not created", title)
}

// TestCreateLessonStorage tests the createLessonStorage function.
func TestCreateLessonStorage(t *testing.T) {
	store, err := createLessonStorage()
	if err != nil {
		t.Fatalf("createLessonStorage() error = %v", err)
	}
	if store == nil {
		t.Error("createLessonStorage() returned nil store")
	}
}

// TestCreateSessionStorage tests the createSessionStorage function.
func TestCreateSessionStorage(t *testing.T) {
	store, err := createSessionStorage()
	if err != nil {
		t.Fatalf("createSessionStorage() error = %v", err)
	}
	if store == nil {
		t.Error("createSessionStorage() returned nil store")
	}
}

// TestLessonCmdStructure tests that the lesson command has expected subcommands.
func TestLessonCmdStructure(t *testing.T) {
	subcommands := lessonCmd.Commands()
	expectedCmds := map[string]bool{
		"list": false, "save": false, "add": false, "remove": false, "check": false,
	}

	for _, cmd := range subcommands {
		if _, ok := expectedCmds[cmd.Name()]; ok {
			expectedCmds[cmd.Name()] = true
		}
	}

	for name, found := range expectedCmds {
		if !found {
			t.Errorf("expected subcommand %q not found", name)
		}
	}
}

// TestLessonCmdUsage tests the lesson command usage strings.
func TestLessonCmdUsage(t *testing.T) {
	if lessonListCmd.Use != "list" || lessonListCmd.Short == "" {
		t.Error("lessonListCmd has invalid Use or Short")
	}
	if lessonSaveCmd.Use != "save <title>" || lessonSaveCmd.Short == "" {
		t.Error("lessonSaveCmd has invalid Use or Short")
	}
	if lessonAddCmd.Use != "add" || lessonAddCmd.Short == "" {
		t.Error("lessonAddCmd has invalid Use or Short")
	}
	if lessonRemoveCmd.Use != "remove <title>" || lessonRemoveCmd.Short == "" {
		t.Error("lessonRemoveCmd has invalid Use or Short")
	}
	if lessonCheckCmd.Use != "check" || lessonCheckCmd.Short == "" {
		t.Error("lessonCheckCmd has invalid Use or Short")
	}
}

// TestTruncateStringBoundary tests truncateString at exact boundaries.
func TestTruncateStringBoundary(t *testing.T) {
	t.Run("exactly at boundary", func(t *testing.T) {
		if result := truncateString("12345", 5); result != "12345" {
			t.Errorf("truncateString('12345', 5) = %q, want '12345'", result)
		}
	})

	t.Run("one over boundary", func(t *testing.T) {
		if result := truncateString("123456", 5); result != "12..." {
			t.Errorf("truncateString('123456', 5) = %q, want '12...'", result)
		}
	})
}
