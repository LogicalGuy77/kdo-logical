package memory

import (
	"strings"
	"testing"
)

func TestToMarkdown_BasicLesson(t *testing.T) {
	t.Parallel()

	lesson := Lesson{
		Title:     "Docker build fails on M1",
		Symptom:   "exec format error when running container",
		RootCause: "Base image doesn't support ARM64",
		Fix:       []string{"Add --platform linux/amd64 to build command", "Or use multi-arch base image"},
		Files:     []string{"Dockerfile", "docker-compose.yml"},
	}

	md := lesson.ToMarkdown()

	assertContains(t, md, "## Docker build fails on M1", "title as H2")
	assertContains(t, md, "**Symptom**: exec format error when running container", "symptom section")
	assertContains(t, md, "**Root Cause**: Base image doesn't support ARM64", "root cause section")
	assertContains(t, md, "**Fix**:", "fix section header")
	assertContains(t, md, "1. Add --platform linux/amd64 to build command", "first fix step")
	assertContains(t, md, "2. Or use multi-arch base image", "second fix step")
	assertContains(t, md, "**Files**: `Dockerfile`, `docker-compose.yml`", "files section")
}

// assertContains is a test helper that checks if a string contains a substring.
func assertContains(t *testing.T, s, substr, desc string) {
	t.Helper()

	if !strings.Contains(s, substr) {
		t.Errorf("expected %s: %q not found in output", desc, substr)
	}
}

func TestToMarkdown_NoFiles(t *testing.T) {
	t.Parallel()

	lesson := Lesson{
		Title:     "Test lesson",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Fix step"},
		Files:     nil,
	}

	md := lesson.ToMarkdown()

	if strings.Contains(md, "**Files**") {
		t.Error("expected no files section when files is empty")
	}
}

func TestFromMarkdown_BasicLesson(t *testing.T) {
	t.Parallel()

	md := `## Docker build fails on M1

**Symptom**: exec format error when running container

**Root Cause**: Base image doesn't support ARM64

**Fix**:
1. Add --platform linux/amd64 to build command
2. Or use multi-arch base image

**Files**: ` + "`Dockerfile`, `docker-compose.yml`"

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqual(t, "Docker build fails on M1", lesson.Title, "title")
	assertEqual(t, "exec format error when running container", lesson.Symptom, "symptom")
	assertEqual(t, "Base image doesn't support ARM64", lesson.RootCause, "root cause")
	assertLen(t, lesson.Fix, 2, "fix steps")
	assertEqual(t, "Add --platform linux/amd64 to build command", lesson.Fix[0], "first fix step")
	assertLen(t, lesson.Files, 2, "files")
	assertEqual(t, "Dockerfile", lesson.Files[0], "first file")
}

// assertEqual is a test helper that checks string equality.
func assertEqual(t *testing.T, expected, actual, desc string) {
	t.Helper()

	if expected != actual {
		t.Errorf("expected %s %q, got %q", desc, expected, actual)
	}
}

// assertLen is a test helper that checks slice length.
func assertLen(t *testing.T, slice []string, expected int, desc string) {
	t.Helper()

	if len(slice) != expected {
		t.Fatalf("expected %d %s, got %d", expected, desc, len(slice))
	}
}

func TestFromMarkdown_EmptySection(t *testing.T) {
	t.Parallel()

	_, err := FromMarkdown("")
	if err == nil {
		t.Error("expected error for empty section")
	}

	parseErr, ok := err.(*ErrParse)
	if !ok {
		t.Errorf("expected ErrParse, got %T", err)
	}

	if parseErr.Message != "empty section" {
		t.Errorf("expected 'empty section' message, got %q", parseErr.Message)
	}
}

func TestFromMarkdown_MissingTitle(t *testing.T) {
	t.Parallel()

	md := `**Symptom**: test
**Root Cause**: test
**Fix**:
1. test`

	_, err := FromMarkdown(md)
	if err == nil {
		t.Error("expected error for missing title")
	}

	if !strings.Contains(err.Error(), "missing title") {
		t.Errorf("expected 'missing title' in error, got %q", err.Error())
	}
}

func TestFromMarkdown_MissingSymptom(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Root Cause**: test

**Fix**:
1. test`

	_, err := FromMarkdown(md)
	if err == nil {
		t.Error("expected error for missing symptom")
	}

	if !strings.Contains(err.Error(), "Symptom") {
		t.Errorf("expected 'Symptom' in error, got %q", err.Error())
	}
}

func TestFromMarkdown_NoFiles(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause

**Fix**:
1. test fix`

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(lesson.Files) != 0 {
		t.Errorf("expected no files, got %v", lesson.Files)
	}
}

func TestRoundTrip_BasicLesson(t *testing.T) {
	t.Parallel()

	original := Lesson{
		Title:     "Docker build fails on M1",
		Symptom:   "exec format error when running container",
		RootCause: "Base image doesn't support ARM64",
		Fix:       []string{"Add --platform linux/amd64 to build command", "Or use multi-arch base image"},
		Files:     []string{"Dockerfile", "docker-compose.yml"},
	}

	md := original.ToMarkdown()
	parsed, err := FromMarkdown(md)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !original.Equal(*parsed) {
		t.Errorf("round-trip failed:\noriginal: %+v\nparsed: %+v", original, parsed)
	}
}

func TestRoundTrip_NoFiles(t *testing.T) {
	t.Parallel()

	original := Lesson{
		Title:     "Test lesson",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Fix step one", "Fix step two"},
		Files:     nil,
	}

	md := original.ToMarkdown()
	parsed, err := FromMarkdown(md)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !original.Equal(*parsed) {
		t.Errorf("round-trip failed:\noriginal: %+v\nparsed: %+v", original, parsed)
	}
}

func TestParseLessonsFile_MultipleLessons(t *testing.T) {
	t.Parallel()

	content := buildMultipleLessonsContent()

	lessons, err := ParseLessonsFile(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(lessons) != 2 {
		t.Fatalf("expected 2 lessons, got %d", len(lessons))
	}

	assertEqual(t, "Docker build fails on M1", lessons[0].Title, "first lesson title")
	assertEqual(t, "Tests require DATABASE_URL", lessons[1].Title, "second lesson title")
}

// buildMultipleLessonsContent creates test content with multiple lessons.
func buildMultipleLessonsContent() string {
	return `# Lessons Learned

> Repository-specific operational knowledge. Auto-consulted by AI agents.
> Maximum 25 lessons to prevent context bloat.

## Docker build fails on M1

**Symptom**: exec format error when running container

**Root Cause**: Base image doesn't support ARM64

**Fix**:
1. Add --platform linux/amd64 to build command
2. Or use multi-arch base image

**Files**: ` + "`Dockerfile`, `docker-compose.yml`" + `

---

## Tests require DATABASE_URL

**Symptom**: Tests fail with connection refused error

**Root Cause**: Database URL not set in test environment

**Fix**:
1. Set DATABASE_URL environment variable
2. Or use test container with docker-compose

**Files**: ` + "`.env.test`, `docker-compose.test.yml`"
}

func TestParseLessonsFile_EmptyContent(t *testing.T) {
	t.Parallel()

	lessons, err := ParseLessonsFile("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if lessons != nil {
		t.Errorf("expected nil lessons for empty content, got %v", lessons)
	}
}

func TestParseLessonsFile_HeaderOnly(t *testing.T) {
	t.Parallel()

	content := `# Lessons Learned

> Repository-specific operational knowledge. Auto-consulted by AI agents.
> Maximum 25 lessons to prevent context bloat.

`

	lessons, err := ParseLessonsFile(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(lessons) != 0 {
		t.Errorf("expected 0 lessons for header-only content, got %d", len(lessons))
	}
}

func TestFormatLessonsFile_MultipleLessons(t *testing.T) {
	t.Parallel()

	lessons := []Lesson{
		{
			Title:     "First lesson",
			Symptom:   "First symptom",
			RootCause: "First root cause",
			Fix:       []string{"First fix"},
			Files:     []string{"file1.go"},
		},
		{
			Title:     "Second lesson",
			Symptom:   "Second symptom",
			RootCause: "Second root cause",
			Fix:       []string{"Second fix"},
			Files:     []string{"file2.go"},
		},
	}

	content := FormatLessonsFile(lessons)

	// Verify header
	if !strings.HasPrefix(content, "# Lessons Learned") {
		t.Error("expected file to start with header")
	}

	// Verify separator between lessons
	if !strings.Contains(content, "---") {
		t.Error("expected separator between lessons")
	}

	// Verify both lessons are present
	if !strings.Contains(content, "## First lesson") {
		t.Error("expected first lesson")
	}

	if !strings.Contains(content, "## Second lesson") {
		t.Error("expected second lesson")
	}
}

func TestFormatLessonsFile_EmptyLessons(t *testing.T) {
	t.Parallel()

	content := FormatLessonsFile([]Lesson{})

	if !strings.HasPrefix(content, "# Lessons Learned") {
		t.Error("expected file to start with header even with no lessons")
	}
}

func TestFormatAndParseLessonsFile_RoundTrip(t *testing.T) {
	t.Parallel()

	original := []Lesson{
		{
			Title:     "Docker build fails on M1",
			Symptom:   "exec format error when running container",
			RootCause: "Base image doesn't support ARM64",
			Fix:       []string{"Add --platform linux/amd64 to build command", "Or use multi-arch base image"},
			Files:     []string{"Dockerfile", "docker-compose.yml"},
		},
		{
			Title:     "Tests require DATABASE_URL",
			Symptom:   "Tests fail with connection refused error",
			RootCause: "Database URL not set in test environment",
			Fix:       []string{"Set DATABASE_URL environment variable", "Or use test container with docker-compose"},
			Files:     []string{".env.test", "docker-compose.test.yml"},
		},
	}

	content := FormatLessonsFile(original)
	parsed, err := ParseLessonsFile(content)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(parsed) != len(original) {
		t.Fatalf("expected %d lessons, got %d", len(original), len(parsed))
	}

	for i := range original {
		if !original[i].Equal(parsed[i]) {
			t.Errorf("lesson %d mismatch:\noriginal: %+v\nparsed: %+v", i, original[i], parsed[i])
		}
	}
}

// =============================================================================
// Edge Case Tests for Markdown Parsing (Task 3.3)
// Validates: Requirement 9.1 - Handle malformed Markdown gracefully
// =============================================================================

func TestFromMarkdown_MalformedMissingRootCause(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Fix**:
1. test fix`

	_, err := FromMarkdown(md)
	if err == nil {
		t.Error("expected error for missing root cause")
	}

	if !strings.Contains(err.Error(), "Root Cause") {
		t.Errorf("expected 'Root Cause' in error, got %q", err.Error())
	}
}

func TestFromMarkdown_MalformedMissingFix(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause`

	_, err := FromMarkdown(md)
	if err == nil {
		t.Error("expected error for missing fix section")
	}

	if !strings.Contains(err.Error(), "fix") {
		t.Errorf("expected 'fix' in error, got %q", err.Error())
	}
}

func TestFromMarkdown_InvalidFixStepFormat_NotNumbered(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause

**Fix**:
- First fix step using bullet
- Second fix step using bullet`

	_, err := FromMarkdown(md)
	if err == nil {
		t.Error("expected error for non-numbered fix steps")
	}

	if !strings.Contains(err.Error(), "fix") {
		t.Errorf("expected 'fix' in error, got %q", err.Error())
	}
}

func TestFromMarkdown_InvalidFixStepFormat_PlainText(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause

**Fix**:
Just some plain text without numbering`

	_, err := FromMarkdown(md)
	if err == nil {
		t.Error("expected error for plain text fix steps")
	}
}

func TestFromMarkdown_SpecialCharactersInTitle(t *testing.T) {
	t.Parallel()

	md := `## Docker build fails with "exec format error" on M1 (ARM64)

**Symptom**: Container crashes with error code -1

**Root Cause**: Base image doesn't support ARM64

**Fix**:
1. Add --platform linux/amd64 to build command`

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `Docker build fails with "exec format error" on M1 (ARM64)`
	if lesson.Title != expected {
		t.Errorf("expected title %q, got %q", expected, lesson.Title)
	}
}

func TestFromMarkdown_SpecialCharactersInSymptom(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: Error: "connection refused" at localhost:5432 (PostgreSQL)

**Root Cause**: Database not running

**Fix**:
1. Start the database`

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `Error: "connection refused" at localhost:5432 (PostgreSQL)`
	if lesson.Symptom != expected {
		t.Errorf("expected symptom %q, got %q", expected, lesson.Symptom)
	}
}

func TestFromMarkdown_SpecialCharactersInRootCause(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: Test symptom

**Root Cause**: Missing $PATH variable & incorrect ~/.bashrc config

**Fix**:
1. Fix the config`

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `Missing $PATH variable & incorrect ~/.bashrc config`
	if lesson.RootCause != expected {
		t.Errorf("expected root cause %q, got %q", expected, lesson.RootCause)
	}
}

func TestFromMarkdown_EmptyFixStepsSection(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause

**Fix**:

**Files**: ` + "`test.go`"

	_, err := FromMarkdown(md)
	if err == nil {
		t.Error("expected error for empty fix steps section")
	}

	if !strings.Contains(err.Error(), "fix") {
		t.Errorf("expected 'fix' in error, got %q", err.Error())
	}
}

func TestFromMarkdown_WhitespaceOnlyContent(t *testing.T) {
	t.Parallel()

	md := "   \n\t\n   \n"

	_, err := FromMarkdown(md)
	if err == nil {
		t.Error("expected error for whitespace-only content")
	}

	parseErr, ok := err.(*ErrParse)
	if !ok {
		t.Errorf("expected ErrParse, got %T", err)
	}

	if parseErr.Message != "empty section" {
		t.Errorf("expected 'empty section' message, got %q", parseErr.Message)
	}
}

func TestParseLessonsFile_MultipleSeparatorsInRow(t *testing.T) {
	t.Parallel()

	content := buildMultipleSeparatorsContent()

	lessons, err := ParseLessonsFile(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(lessons) != 2 {
		t.Fatalf("expected 2 lessons, got %d", len(lessons))
	}

	assertEqual(t, "First Lesson", lessons[0].Title, "first lesson title")
	assertEqual(t, "Second Lesson", lessons[1].Title, "second lesson title")
}

// buildMultipleSeparatorsContent creates test content with multiple separators in a row.
func buildMultipleSeparatorsContent() string {
	return `# Lessons Learned

> Repository-specific operational knowledge.

## First Lesson

**Symptom**: first symptom

**Root Cause**: first root cause

**Fix**:
1. First fix

---

---

---

## Second Lesson

**Symptom**: second symptom

**Root Cause**: second root cause

**Fix**:
1. Second fix`
}

func TestFromMarkdown_ExtraUnknownSections(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause

**Context**: This is extra context that should be ignored

**Fix**:
1. First fix step

**Notes**: Additional notes that should be ignored

**Files**: ` + "`test.go`"

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertEqual(t, "Test Title", lesson.Title, "title")
	assertEqual(t, "test symptom", lesson.Symptom, "symptom")
	assertEqual(t, "test root cause", lesson.RootCause, "root cause")
	assertLen(t, lesson.Fix, 1, "fix steps")
	assertLen(t, lesson.Files, 1, "files")
}

func TestFromMarkdown_FilesWithSpecialCharacters(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause

**Fix**:
1. Fix step

**Files**: ` + "`src/components/Button.tsx`, `config/settings.json`, `.env.local`, `path/to/file-with-dashes.go`"

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedFiles := []string{
		"src/components/Button.tsx",
		"config/settings.json",
		".env.local",
		"path/to/file-with-dashes.go",
	}

	if len(lesson.Files) != len(expectedFiles) {
		t.Fatalf("expected %d files, got %d", len(expectedFiles), len(lesson.Files))
	}

	for i, expected := range expectedFiles {
		if lesson.Files[i] != expected {
			t.Errorf("file %d: expected %q, got %q", i, expected, lesson.Files[i])
		}
	}
}

func TestFromMarkdown_FilesWithSpacesInPath(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause

**Fix**:
1. Fix step

**Files**: ` + "`My Documents/file.txt`, `path with spaces/config.yml`"

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedFiles := []string{
		"My Documents/file.txt",
		"path with spaces/config.yml",
	}

	if len(lesson.Files) != len(expectedFiles) {
		t.Fatalf("expected %d files, got %d", len(expectedFiles), len(lesson.Files))
	}

	for i, expected := range expectedFiles {
		if lesson.Files[i] != expected {
			t.Errorf("file %d: expected %q, got %q", i, expected, lesson.Files[i])
		}
	}
}

func TestParseLessonsFile_MalformedLessonInMiddle(t *testing.T) {
	t.Parallel()

	content := `# Lessons Learned

## Valid First Lesson

**Symptom**: first symptom

**Root Cause**: first root cause

**Fix**:
1. First fix

---

## Malformed Lesson Missing Symptom

**Root Cause**: some root cause

**Fix**:
1. Some fix`

	_, err := ParseLessonsFile(content)
	if err == nil {
		t.Error("expected error for malformed lesson in file")
	}

	if !strings.Contains(err.Error(), "Symptom") {
		t.Errorf("expected error to mention 'Symptom', got %q", err.Error())
	}
}

func TestFromMarkdown_TitleWithMarkdownFormatting(t *testing.T) {
	t.Parallel()

	md := `## Test with **bold** and _italic_ formatting

**Symptom**: test symptom

**Root Cause**: test root cause

**Fix**:
1. Fix step`

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "Test with **bold** and _italic_ formatting"
	if lesson.Title != expected {
		t.Errorf("expected title %q, got %q", expected, lesson.Title)
	}
}

func TestFromMarkdown_FixStepsWithSpecialCharacters(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause

**Fix**:
1. Run ` + "`docker build --platform linux/amd64 .`" + `
2. Set ENV_VAR="value with spaces"
3. Check ~/.config/settings.json`

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(lesson.Fix) != 3 {
		t.Fatalf("expected 3 fix steps, got %d", len(lesson.Fix))
	}

	expectedSteps := []string{
		"Run `docker build --platform linux/amd64 .`",
		`Set ENV_VAR="value with spaces"`,
		"Check ~/.config/settings.json",
	}

	for i, expected := range expectedSteps {
		if lesson.Fix[i] != expected {
			t.Errorf("fix step %d: expected %q, got %q", i+1, expected, lesson.Fix[i])
		}
	}
}

func TestFromMarkdown_MultiDigitFixStepNumbers(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause

**Fix**:
10. Step ten
11. Step eleven
12. Step twelve`

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(lesson.Fix) != 3 {
		t.Fatalf("expected 3 fix steps, got %d", len(lesson.Fix))
	}

	expectedSteps := []string{"Step ten", "Step eleven", "Step twelve"}
	for i, expected := range expectedSteps {
		if lesson.Fix[i] != expected {
			t.Errorf("fix step %d: expected %q, got %q", i, expected, lesson.Fix[i])
		}
	}
}

func TestParseLessonsFile_OnlyWhitespaceAndSeparators(t *testing.T) {
	t.Parallel()

	content := `# Lessons Learned

> Repository-specific operational knowledge.

---

   

---

`

	lessons, err := ParseLessonsFile(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(lessons) != 0 {
		t.Errorf("expected 0 lessons for whitespace-only content, got %d", len(lessons))
	}
}

func TestFromMarkdown_UnicodeCharacters(t *testing.T) {
	t.Parallel()

	md := `## 日本語タイトル with émojis 🚀

**Symptom**: Erreur: échec de la base de données

**Root Cause**: Причина: неверные учетные данные

**Fix**:
1. 修复步骤一
2. Étape deux: vérifier les paramètres`

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if lesson.Title != "日本語タイトル with émojis 🚀" {
		t.Errorf("unexpected title: %q", lesson.Title)
	}

	if lesson.Symptom != "Erreur: échec de la base de données" {
		t.Errorf("unexpected symptom: %q", lesson.Symptom)
	}

	if lesson.RootCause != "Причина: неверные учетные данные" {
		t.Errorf("unexpected root cause: %q", lesson.RootCause)
	}

	if len(lesson.Fix) != 2 {
		t.Fatalf("expected 2 fix steps, got %d", len(lesson.Fix))
	}
}

func TestFromMarkdown_TrailingWhitespaceInFields(t *testing.T) {
	t.Parallel()

	md := `## Test Title   

**Symptom**: test symptom   

**Root Cause**: test root cause   

**Fix**:
1. Fix step one   
2. Fix step two   `

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Title should be trimmed
	if lesson.Title != "Test Title" {
		t.Errorf("expected trimmed title 'Test Title', got %q", lesson.Title)
	}

	// Symptom should be trimmed
	if lesson.Symptom != "test symptom" {
		t.Errorf("expected trimmed symptom 'test symptom', got %q", lesson.Symptom)
	}
}

func TestFromMarkdown_EmptyFilesSection(t *testing.T) {
	t.Parallel()

	md := `## Test Title

**Symptom**: test symptom

**Root Cause**: test root cause

**Fix**:
1. Fix step

**Files**: `

	lesson, err := FromMarkdown(md)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(lesson.Files) != 0 {
		t.Errorf("expected empty files, got %v", lesson.Files)
	}
}
