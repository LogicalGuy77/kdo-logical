package memory

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewDetector(t *testing.T) {
	t.Parallel()

	t.Run("creates detector with both stores", func(t *testing.T) {
		t.Parallel()

		tmpDir := t.TempDir()
		sessionStore := NewFileSessionStore(tmpDir, "test-session")
		lessonStore := NewFileLessonStore(tmpDir)

		detector := NewDetector(sessionStore, lessonStore)

		if detector == nil {
			t.Fatal("expected detector to be created")
		}

		if detector.sessionStore != sessionStore {
			t.Error("expected session store to be set")
		}

		if detector.lessonStore != lessonStore {
			t.Error("expected lesson store to be set")
		}
	})

	t.Run("creates detector with nil stores", func(t *testing.T) {
		t.Parallel()

		detector := NewDetector(nil, nil)

		if detector == nil {
			t.Fatal("expected detector to be created")
		}
	})
}

func TestDetector_Detect_EmptyQuery(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := NewFileSessionStore(tmpDir, "test-session")
	lessonStore := NewFileLessonStore(tmpDir)
	detector := NewDetector(sessionStore, lessonStore)

	results, err := detector.Detect("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if results != nil {
		t.Errorf("expected nil results for empty query, got %v", results)
	}
}

func TestDetector_Detect_SessionOnly(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := NewFileSessionStore(tmpDir, "test-session")
	detector := NewDetector(sessionStore, nil)

	issue := createTestIssue("Docker build fails on M1", "exec format error when running container")
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("failed to remember issue: %v", err)
	}

	results, err := detector.Detect("docker")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertSingleResult(t, results, "session", issue.Title)
}

func TestDetector_Detect_RepoOnly(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	lessonStore := NewFileLessonStore(tmpDir)
	detector := NewDetector(nil, lessonStore)

	lesson := createTestLesson("Database connection timeout", "Connection refused error")
	if err := lessonStore.Add(lesson); err != nil {
		t.Fatalf("failed to add lesson: %v", err)
	}

	results, err := detector.Detect("database")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertSingleResult(t, results, "repo", lesson.Title)

	if results[0].Commands != nil {
		t.Errorf("expected nil commands for repo result, got %v", results[0].Commands)
	}
}

func TestDetector_Detect_BothStores(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := NewFileSessionStore(tmpDir, "test-session")
	lessonStore := NewFileLessonStore(tmpDir)
	detector := NewDetector(sessionStore, lessonStore)

	issue := createTestIssue("Build error with dependencies", "Module not found")
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("failed to remember issue: %v", err)
	}

	lesson := createTestLesson("Build fails on CI", "Build timeout")
	if err := lessonStore.Add(lesson); err != nil {
		t.Fatalf("failed to add lesson: %v", err)
	}

	results, err := detector.Detect("build")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertBothSourcesPresent(t, results)
}

func TestDetector_Detect_CaseInsensitive(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := NewFileSessionStore(tmpDir, "test-session")
	detector := NewDetector(sessionStore, nil)

	issue := createTestIssueWithSymptom("Docker Build Fails", "EXEC FORMAT ERROR")
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("failed to remember issue: %v", err)
	}

	queries := []string{"docker", "DOCKER", "Docker", "exec", "EXEC"}
	for _, query := range queries {
		results, err := detector.Detect(query)
		if err != nil {
			t.Fatalf("unexpected error for query %q: %v", query, err)
		}

		if len(results) != 1 {
			t.Errorf("expected 1 result for query %q, got %d", query, len(results))
		}
	}
}

func TestDetector_Detect_RelevanceRanking(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := NewFileSessionStore(tmpDir, "test-session")
	detector := NewDetector(sessionStore, nil)

	issues := createRankingTestIssues()
	for _, issue := range issues {
		if err := sessionStore.Remember(issue); err != nil {
			t.Fatalf("failed to remember issue: %v", err)
		}
	}

	results, err := detector.Detect("test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertRankingOrder(t, results, issues)
}

func TestDetector_Detect_MatchesMultipleFields(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := NewFileSessionStore(tmpDir, "test-session")
	detector := NewDetector(sessionStore, nil)

	issue := createMultiFieldIssue()
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("failed to remember issue: %v", err)
	}

	results, err := detector.Detect("docker")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	// Score: Title (3.0) + Symptom (2.0) + Files (1.5 * 2) + Commands (1.0 * 2)
	expectedScore := 3.0 + 2.0 + 1.5*2 + 1.0*2
	if results[0].Score != expectedScore {
		t.Errorf("expected score %f, got %f", expectedScore, results[0].Score)
	}
}

func TestDetector_Detect_NoMatches(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := NewFileSessionStore(tmpDir, "test-session")
	lessonStore := NewFileLessonStore(tmpDir)
	detector := NewDetector(sessionStore, lessonStore)

	issue := createTestIssue("Docker build fails", "exec format error")
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("failed to remember issue: %v", err)
	}

	results, err := detector.Detect("kubernetes")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestDetector_Detect_LessonFields(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	lessonStore := NewFileLessonStore(tmpDir)
	detector := NewDetector(nil, lessonStore)

	lessons := createLessonFieldTestData()
	for _, lesson := range lessons {
		if err := lessonStore.Add(lesson); err != nil {
			t.Fatalf("failed to add lesson: %v", err)
		}
	}

	results, err := detector.Detect("config")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	// lesson with rootCause match should rank higher
	if results[0].Title != lessons[0].Title {
		t.Errorf("expected first result to be %q, got %q", lessons[0].Title, results[0].Title)
	}
}

func TestDetector_Detect_PreservesData(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := NewFileSessionStore(tmpDir, "test-session")
	lessonStore := NewFileLessonStore(tmpDir)
	detector := NewDetector(sessionStore, lessonStore)

	issue, lesson := createPreservationTestData()
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("failed to remember issue: %v", err)
	}

	if err := lessonStore.Add(lesson); err != nil {
		t.Fatalf("failed to add lesson: %v", err)
	}

	results, err := detector.Detect("test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertDataPreserved(t, results, issue, lesson)
}

func TestDetector_Detect_EmptyStores(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := NewFileSessionStore(tmpDir, "test-session")
	lessonStore := NewFileLessonStore(tmpDir)
	detector := NewDetector(sessionStore, lessonStore)

	results, err := detector.Detect("anything")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected 0 results from empty stores, got %d", len(results))
	}
}

func TestDetector_Detect_SessionStoreError(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := NewFileSessionStore(tmpDir, "test-session")

	writeInvalidSessionFile(t, sessionStore.Path())

	detector := NewDetector(sessionStore, nil)

	_, err := detector.Detect("test")
	if err == nil {
		t.Error("expected error for invalid session file")
	}
}

func TestDetector_Detect_LessonStoreError(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	lessonStore := NewFileLessonStore(tmpDir)

	writeInvalidLessonsFile(t, lessonStore.Path())

	detector := NewDetector(nil, lessonStore)

	_, err := detector.Detect("test")
	if err == nil {
		t.Error("expected error for invalid lessons file")
	}
}

func TestCopySlice(t *testing.T) {
	t.Parallel()

	t.Run("nil slice returns nil", func(t *testing.T) {
		t.Parallel()

		if result := copySlice(nil); result != nil {
			t.Errorf("expected nil, got %v", result)
		}
	})

	t.Run("empty slice returns empty", func(t *testing.T) {
		t.Parallel()

		if result := copySlice([]string{}); len(result) != 0 {
			t.Errorf("expected empty slice, got %v", result)
		}
	})

	t.Run("creates independent copy", func(t *testing.T) {
		t.Parallel()

		original := []string{"a", "b", "c"}
		result := copySlice(original)

		assertSliceEqual(t, original, result)

		result[0] = "modified"
		if original[0] == "modified" {
			t.Error("modifying copy affected original")
		}
	})
}

// Test helper functions

func createTestIssue(title, symptom string) Issue {
	return Issue{
		Title:     title,
		Symptom:   symptom,
		RootCause: "Test root cause",
		FixSteps:  []string{"Fix step"},
		Files:     []string{"test.go"},
		Commands:  []string{"go test"},
	}
}

func createTestIssueWithSymptom(title, symptom string) Issue {
	return Issue{
		Title:     title,
		Symptom:   symptom,
		RootCause: "Architecture mismatch",
		FixSteps:  []string{"Fix it"},
		Files:     []string{"Dockerfile"},
		Commands:  []string{"DOCKER BUILD"},
	}
}

func createTestLesson(title, symptom string) Lesson {
	return Lesson{
		Title:     title,
		Symptom:   symptom,
		RootCause: "Test root cause",
		Fix:       []string{"Fix step"},
		Files:     []string{"test.go"},
	}
}

func createRankingTestIssues() []Issue {
	return []Issue{
		{
			Title:     "Test failure in CI",
			Symptom:   "Some error",
			RootCause: "Unknown",
			FixSteps:  []string{"Fix it"},
		},
		{
			Title:     "CI pipeline broken",
			Symptom:   "Test timeout error",
			RootCause: "Unknown",
			FixSteps:  []string{"Fix it"},
		},
		{
			Title:     "Something else",
			Symptom:   "Some error",
			RootCause: "Unknown",
			FixSteps:  []string{"Fix it"},
			Files:     []string{"test_file.go"},
		},
	}
}

func createMultiFieldIssue() Issue {
	return Issue{
		Title:     "Docker build fails",
		Symptom:   "Docker daemon not responding",
		RootCause: "Docker service stopped",
		FixSteps:  []string{"Restart docker"},
		Files:     []string{"Dockerfile", "docker-compose.yml"},
		Commands:  []string{"docker build", "docker-compose up"},
	}
}

func createLessonFieldTestData() []Lesson {
	return []Lesson{
		{
			Title:     "Application startup failure",
			Symptom:   "App crashes on start",
			RootCause: "Missing config file",
			Fix:       []string{"Create config.yaml"},
			Files:     []string{"main.go"},
		},
		{
			Title:     "Environment setup",
			Symptom:   "Variables not loaded",
			RootCause: "Missing .env file",
			Fix:       []string{"Copy config template", "Edit config values"},
			Files:     []string{".env.example"},
		},
	}
}

func createPreservationTestData() (Issue, Lesson) {
	issue := Issue{
		Title:     "Test issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go", "file2.go"},
		Commands:  []string{"cmd1", "cmd2"},
	}

	lesson := Lesson{
		Title:     "Test lesson",
		Symptom:   "Lesson symptom",
		RootCause: "Lesson root cause",
		Fix:       []string{"Fix 1", "Fix 2"},
		Files:     []string{"lesson1.go"},
	}

	return issue, lesson
}

func assertSingleResult(t *testing.T, results []DetectResult, expectedSource, expectedTitle string) {
	t.Helper()

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if results[0].Source != expectedSource {
		t.Errorf("expected source %q, got %q", expectedSource, results[0].Source)
	}

	if results[0].Title != expectedTitle {
		t.Errorf("expected title %q, got %q", expectedTitle, results[0].Title)
	}
}

func assertBothSourcesPresent(t *testing.T, results []DetectResult) {
	t.Helper()

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	sources := make(map[string]bool)
	for i := range results {
		sources[results[i].Source] = true
	}

	if !sources["session"] {
		t.Error("expected session result")
	}

	if !sources["repo"] {
		t.Error("expected repo result")
	}
}

func assertRankingOrder(t *testing.T, results []DetectResult, issues []Issue) {
	t.Helper()

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	// Title match > Symptom match > Files match
	if results[0].Title != issues[0].Title {
		t.Errorf("expected first result to be %q (title match), got %q", issues[0].Title, results[0].Title)
	}

	if results[1].Title != issues[1].Title {
		t.Errorf("expected second result to be %q (symptom match), got %q", issues[1].Title, results[1].Title)
	}

	if results[2].Title != issues[2].Title {
		t.Errorf("expected third result to be %q (files match), got %q", issues[2].Title, results[2].Title)
	}

	for i := 1; i < len(results); i++ {
		if results[i].Score > results[i-1].Score {
			t.Errorf("results not sorted by score: %f > %f", results[i].Score, results[i-1].Score)
		}
	}
}

func assertDataPreserved(t *testing.T, results []DetectResult, issue Issue, lesson Lesson) {
	t.Helper()

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	for i := range results {
		if results[i].Source == "session" {
			assertSessionDataPreserved(t, &results[i], issue)
		} else if results[i].Source == "repo" {
			assertRepoDataPreserved(t, &results[i], lesson)
		}
	}
}

func assertSessionDataPreserved(t *testing.T, result *DetectResult, issue Issue) {
	t.Helper()

	if result.Title != issue.Title {
		t.Errorf("expected title %q, got %q", issue.Title, result.Title)
	}

	if len(result.Fix) != len(issue.FixSteps) {
		t.Errorf("expected %d fix steps, got %d", len(issue.FixSteps), len(result.Fix))
	}

	if len(result.Commands) != len(issue.Commands) {
		t.Errorf("expected %d commands, got %d", len(issue.Commands), len(result.Commands))
	}
}

func assertRepoDataPreserved(t *testing.T, result *DetectResult, lesson Lesson) {
	t.Helper()

	if result.Title != lesson.Title {
		t.Errorf("expected title %q, got %q", lesson.Title, result.Title)
	}

	if len(result.Fix) != len(lesson.Fix) {
		t.Errorf("expected %d fix steps, got %d", len(lesson.Fix), len(result.Fix))
	}
}

func assertSliceEqual(t *testing.T, expected, actual []string) {
	t.Helper()

	if len(actual) != len(expected) {
		t.Errorf("expected length %d, got %d", len(expected), len(actual))
		return
	}

	for i := range expected {
		if actual[i] != expected[i] {
			t.Errorf("expected %q at index %d, got %q", expected[i], i, actual[i])
		}
	}
}

func writeInvalidSessionFile(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}

	if err := os.WriteFile(path, []byte("invalid json"), 0o600); err != nil {
		t.Fatalf("failed to write invalid json: %v", err)
	}
}

func writeInvalidLessonsFile(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}

	invalidContent := "# Lessons Learned\n\n## Title\n\n**Invalid**: Missing required sections"
	if err := os.WriteFile(path, []byte(invalidContent), 0o644); err != nil {
		t.Fatalf("failed to write invalid markdown: %v", err)
	}
}
