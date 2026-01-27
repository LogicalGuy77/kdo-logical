package storage

import (
	"strings"
	"testing"

	"github.com/actualyze-ai/kdo/internal/entities"
)

func TestLessonToMarkdown(t *testing.T) {
	t.Parallel()

	lesson := &entities.Lesson{
		Title:     "Test Lesson",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go", "file2.go"},
	}

	result := LessonToMarkdown(lesson)

	checks := []string{
		"## Test Lesson",
		"**Symptom**: Test symptom",
		"**Root Cause**: Test root cause",
		"**Fix**:",
		"1. Step 1",
		"2. Step 2",
		"**Files**: `file1.go`, `file2.go`",
	}

	for _, check := range checks {
		if !strings.Contains(result, check) {
			t.Errorf("LessonToMarkdown() missing %q", check)
		}
	}
}

func TestLessonToMarkdown_NoFiles(t *testing.T) {
	t.Parallel()

	lesson := &entities.Lesson{
		Title:     "No Files Lesson",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1"},
		Files:     nil,
	}

	result := LessonToMarkdown(lesson)

	if strings.Contains(result, "**Files**") {
		t.Error("LessonToMarkdown() should not include Files section when empty")
	}
}

func TestFormatLessonsFile(t *testing.T) {
	t.Parallel()

	lessons := []entities.Lesson{
		{
			Title:     "Lesson One",
			Symptom:   "Symptom one",
			RootCause: "Cause one",
			Fix:       []string{"Fix one"},
		},
		{
			Title:     "Lesson Two",
			Symptom:   "Symptom two",
			RootCause: "Cause two",
			Fix:       []string{"Fix two"},
		},
	}

	result := FormatLessonsFile(lessons)

	if !strings.HasPrefix(result, LessonsFileHeader) {
		t.Error("FormatLessonsFile() should start with header")
	}

	if !strings.Contains(result, "## Lesson One") {
		t.Error("FormatLessonsFile() missing first lesson")
	}

	if !strings.Contains(result, "## Lesson Two") {
		t.Error("FormatLessonsFile() missing second lesson")
	}

	if !strings.Contains(result, "---") {
		t.Error("FormatLessonsFile() missing separator")
	}
}

func TestFormatLessonsFile_Empty(t *testing.T) {
	t.Parallel()

	result := FormatLessonsFile(nil)

	if result != LessonsFileHeader {
		t.Errorf("FormatLessonsFile(nil) = %q, want header only", result)
	}
}

func TestParseLessonsFile(t *testing.T) {
	t.Parallel()

	content := createTestLessonContent()

	lessons, err := ParseLessonsFile(content)
	if err != nil {
		t.Fatalf("ParseLessonsFile() error = %v", err)
	}

	if len(lessons) != 1 {
		t.Fatalf("ParseLessonsFile() returned %d lessons, want 1", len(lessons))
	}

	verifyParsedLesson(t, lessons[0])
}

// createTestLessonContent creates test markdown content for parsing.
func createTestLessonContent() string {
	return `# Lessons Learned

> Repository-specific operational knowledge.

## Test Lesson

**Symptom**: Test symptom

**Root Cause**: Test root cause

**Fix**:
1. Step one
2. Step two

**Files**: ` + "`file.go`"
}

// verifyParsedLesson verifies the parsed lesson fields.
func verifyParsedLesson(t *testing.T, lesson entities.Lesson) {
	t.Helper()

	if lesson.Title != "Test Lesson" {
		t.Errorf("Title = %q, want %q", lesson.Title, "Test Lesson")
	}

	if lesson.Symptom != "Test symptom" {
		t.Errorf("Symptom = %q, want %q", lesson.Symptom, "Test symptom")
	}

	if lesson.RootCause != "Test root cause" {
		t.Errorf("RootCause = %q, want %q", lesson.RootCause, "Test root cause")
	}

	if len(lesson.Fix) != 2 {
		t.Errorf("Fix has %d steps, want 2", len(lesson.Fix))
	}

	if len(lesson.Files) != 1 || lesson.Files[0] != "file.go" {
		t.Errorf("Files = %v, want [file.go]", lesson.Files)
	}
}

func TestParseLessonsFile_Empty(t *testing.T) {
	t.Parallel()

	lessons, err := ParseLessonsFile("")
	if err != nil {
		t.Fatalf("ParseLessonsFile() error = %v", err)
	}

	if lessons != nil {
		t.Errorf("ParseLessonsFile(\"\") = %v, want nil", lessons)
	}
}

func TestParseLessonsFile_MultipleLessons(t *testing.T) {
	t.Parallel()

	content := createMultipleLessonsContent()

	lessons, err := ParseLessonsFile(content)
	if err != nil {
		t.Fatalf("ParseLessonsFile() error = %v", err)
	}

	if len(lessons) != 2 {
		t.Fatalf("ParseLessonsFile() returned %d lessons, want 2", len(lessons))
	}

	if lessons[0].Title != "Lesson One" {
		t.Errorf("First lesson title = %q, want %q", lessons[0].Title, "Lesson One")
	}

	if lessons[1].Title != "Lesson Two" {
		t.Errorf("Second lesson title = %q, want %q", lessons[1].Title, "Lesson Two")
	}
}

// createMultipleLessonsContent creates test content with multiple lessons.
func createMultipleLessonsContent() string {
	return `# Lessons Learned

## Lesson One

**Symptom**: Symptom one

**Root Cause**: Cause one

**Fix**:
1. Fix one

---

## Lesson Two

**Symptom**: Symptom two

**Root Cause**: Cause two

**Fix**:
1. Fix two
`
}

func TestParseLessonsFile_MissingTitle(t *testing.T) {
	t.Parallel()

	// Content without any ## marker - should be skipped entirely
	content := `# Lessons Learned

**Symptom**: Test symptom

**Root Cause**: Test root cause

**Fix**:
1. Step one
`

	lessons, err := ParseLessonsFile(content)
	if err != nil {
		t.Fatalf("ParseLessonsFile() error = %v", err)
	}

	// Content without ## is skipped, so no lessons should be returned
	if len(lessons) != 0 {
		t.Errorf("ParseLessonsFile() returned %d lessons, want 0 (no ## marker)", len(lessons))
	}
}

func TestParseLessonsFile_MissingSymptom(t *testing.T) {
	t.Parallel()

	content := `# Lessons Learned

## Test Lesson

**Root Cause**: Test root cause

**Fix**:
1. Step one
`

	_, err := ParseLessonsFile(content)
	if err == nil {
		t.Fatal("ParseLessonsFile() expected error for missing symptom")
	}
}

func TestParseLessonsFile_MissingFix(t *testing.T) {
	t.Parallel()

	content := `# Lessons Learned

## Test Lesson

**Symptom**: Test symptom

**Root Cause**: Test root cause
`

	_, err := ParseLessonsFile(content)
	if err == nil {
		t.Fatal("ParseLessonsFile() expected error for missing fix")
	}
}

func TestRoundTrip(t *testing.T) {
	t.Parallel()

	original := []entities.Lesson{
		{
			Title:     "Round Trip Test",
			Symptom:   "Test symptom with special chars: <>&",
			RootCause: "Test root cause",
			Fix:       []string{"Step 1", "Step 2", "Step 3"},
			Files:     []string{"file1.go", "path/to/file2.go"},
		},
	}

	formatted := FormatLessonsFile(original)
	parsed, err := ParseLessonsFile(formatted)

	if err != nil {
		t.Fatalf("ParseLessonsFile() error = %v", err)
	}

	if len(parsed) != len(original) {
		t.Fatalf("Round trip: got %d lessons, want %d", len(parsed), len(original))
	}

	if !original[0].Equal(&parsed[0]) {
		t.Errorf("Round trip: lessons not equal\nOriginal: %+v\nParsed: %+v", original[0], parsed[0])
	}
}

func TestItoa(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input int
		want  string
	}{
		{0, "0"},
		{1, "1"},
		{10, "10"},
		{123, "123"},
		{-1, "-1"},
		{-123, "-123"},
	}

	for _, tt := range tests {
		result := itoa(tt.input)
		if result != tt.want {
			t.Errorf("itoa(%d) = %q, want %q", tt.input, result, tt.want)
		}
	}
}

func TestIsNumberedItem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  bool
	}{
		{"1. Step", true},
		{"10. Step", true},
		{"123. Step", true},
		{"Step", false},
		{"", false},
		{"a. Step", false},
		{". Step", false},
		{"1 Step", false},
	}

	for _, tt := range tests {
		result := isNumberedItem(tt.input)
		if result != tt.want {
			t.Errorf("isNumberedItem(%q) = %v, want %v", tt.input, result, tt.want)
		}
	}
}

func TestExtractBacktickItems(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  []string
	}{
		{"`file.go`", []string{"file.go"}},
		{"`file1.go`, `file2.go`", []string{"file1.go", "file2.go"}},
		{"no backticks", nil},
		{"", nil},
		{"`a`, `b`, `c`", []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		result := extractBacktickItems(tt.input)

		if len(result) != len(tt.want) {
			t.Errorf("extractBacktickItems(%q) = %v, want %v", tt.input, result, tt.want)
			continue
		}

		for i := range result {
			if result[i] != tt.want[i] {
				t.Errorf("extractBacktickItems(%q)[%d] = %q, want %q", tt.input, i, result[i], tt.want[i])
			}
		}
	}
}
