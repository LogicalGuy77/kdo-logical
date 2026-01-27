// Package mcp provides the Model Context Protocol server implementation.
package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	mcplib "github.com/mark3labs/mcp-go/mcp"

	"github.com/actualyze-ai/kdo/internal/entities"
)

// TestNewMemoryHandlers verifies that NewMemoryHandlers creates valid handlers.
func TestNewMemoryHandlers(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	if handlers == nil {
		t.Fatal("NewMemoryHandlers returned nil")
	}

	if handlers.sessionStorage == nil {
		t.Error("sessionStorage is nil")
	}

	if handlers.lessonStorage == nil {
		t.Error("lessonStorage is nil")
	}

	if handlers.detectUseCase == nil {
		t.Error("detectUseCase is nil")
	}
}

// TestHandleRememberIssueValid tests remember_issue with valid input.
func TestHandleRememberIssueValid(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	args := map[string]any{
		"title":     "Test Issue",
		"symptom":   "Test symptom",
		"rootCause": "Test root cause",
		"fixSteps":  []any{"Step 1", "Step 2"},
		"files":     []any{"file1.go", "file2.go"},
		"commands":  []any{"go test"},
	}

	request := createCallToolRequest("remember_issue", args)
	result, err := handlers.HandleRememberIssue(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IsError {
		t.Errorf("expected success, got error: %v", getResultText(result))
	}
}

// TestHandleRememberIssueMissingTitle tests remember_issue with missing title.
func TestHandleRememberIssueMissingTitle(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	args := map[string]any{
		"symptom":   "Test symptom",
		"rootCause": "Test root cause",
		"fixSteps":  []any{"Step 1"},
	}

	request := createCallToolRequest("remember_issue", args)
	result, err := handlers.HandleRememberIssue(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.IsError {
		t.Errorf("expected error result, got success")
	}
}

// TestHandleRememberIssueMissingSymptom tests remember_issue with missing symptom.
func TestHandleRememberIssueMissingSymptom(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	args := map[string]any{
		"title":     "Test Issue",
		"rootCause": "Test root cause",
		"fixSteps":  []any{"Step 1"},
	}

	request := createCallToolRequest("remember_issue", args)
	result, err := handlers.HandleRememberIssue(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.IsError {
		t.Errorf("expected error result, got success")
	}
}

// TestHandleRememberIssueMissingRootCause tests remember_issue with missing rootCause.
func TestHandleRememberIssueMissingRootCause(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	args := map[string]any{
		"title":    "Test Issue",
		"symptom":  "Test symptom",
		"fixSteps": []any{"Step 1"},
	}

	request := createCallToolRequest("remember_issue", args)
	result, err := handlers.HandleRememberIssue(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.IsError {
		t.Errorf("expected error result, got success")
	}
}

// TestHandleListIssues tests the list_issues handler.
func TestHandleListIssues(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	addTestIssue(t, handlers)

	request := createCallToolRequest("list_issues", nil)
	result, err := handlers.HandleListIssues(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IsError {
		t.Fatalf("expected success, got error: %v", getResultText(result))
	}

	var listResult listIssuesResult
	if err := json.Unmarshal([]byte(getResultText(result)), &listResult); err != nil {
		t.Fatalf("failed to parse result: %v", err)
	}

	if listResult.Count != 1 {
		t.Errorf("expected count 1, got %d", listResult.Count)
	}
}

// TestHandleForgetIssue tests the forget_issue handler.
func TestHandleForgetIssue(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	addTestIssue(t, handlers)

	request := createCallToolRequest("forget_issue", map[string]any{"title": "Test Issue"})
	result, err := handlers.HandleForgetIssue(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IsError {
		t.Fatalf("expected success, got error: %v", getResultText(result))
	}

	session, err := handlers.sessionStorage.Load()
	if err != nil {
		t.Fatalf("failed to load session: %v", err)
	}

	if session.IssueCount() != 0 {
		t.Errorf("expected 0 issues, got %d", session.IssueCount())
	}
}

// TestHandleForgetIssueNotFound tests forget_issue with non-existent issue.
func TestHandleForgetIssueNotFound(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	request := createCallToolRequest("forget_issue", map[string]any{"title": "Non-existent"})
	result, err := handlers.HandleForgetIssue(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.IsError {
		t.Error("expected error result for non-existent issue")
	}
}

// TestHandleDetectIssues tests the detect_issues handler.
func TestHandleDetectIssues(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	issue := entities.Issue{
		Title:     "Docker Build Fails",
		Symptom:   "exec format error",
		RootCause: "ARM64 incompatibility",
		FixSteps:  []string{"Add --platform flag"},
	}

	session, err := handlers.sessionStorage.Load()
	if err != nil {
		t.Fatalf("failed to load session: %v", err)
	}

	if addErr := session.AddIssue(issue); addErr != nil {
		t.Fatalf("failed to add issue: %v", addErr)
	}

	if saveErr := handlers.sessionStorage.Save(session); saveErr != nil {
		t.Fatalf("failed to save session: %v", saveErr)
	}

	request := createCallToolRequest("detect_issues", map[string]any{"query": "docker"})
	result, err := handlers.HandleDetectIssues(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IsError {
		t.Fatalf("expected success, got error: %v", getResultText(result))
	}

	var detectResult detectIssuesResult
	if err := json.Unmarshal([]byte(getResultText(result)), &detectResult); err != nil {
		t.Fatalf("failed to parse result: %v", err)
	}

	if detectResult.Count != 1 {
		t.Errorf("expected count 1, got %d", detectResult.Count)
	}
}

// TestHandleAddLesson tests the add_lesson handler.
func TestHandleAddLesson(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")
	createKdoDir(t, tmpDir)

	request := createCallToolRequest("add_lesson", map[string]any{
		"title":     "Test Lesson",
		"symptom":   "Test symptom",
		"rootCause": "Test root cause",
		"fix":       []any{"Step 1", "Step 2"},
		"files":     []any{"file1.go"},
	})
	result, err := handlers.HandleAddLesson(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IsError {
		t.Fatalf("expected success, got error: %v", getResultText(result))
	}

	lessons, err := handlers.lessonStorage.List()
	if err != nil {
		t.Fatalf("failed to list lessons: %v", err)
	}

	if len(lessons) != 1 {
		t.Errorf("expected 1 lesson, got %d", len(lessons))
	}
}

// TestHandlePromoteLesson tests the promote_lesson handler.
func TestHandlePromoteLesson(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")
	createKdoDir(t, tmpDir)
	addTestIssue(t, handlers)

	request := createCallToolRequest("promote_lesson", map[string]any{
		"title":             "Test Issue",
		"removeFromSession": true,
	})
	result, err := handlers.HandlePromoteLesson(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IsError {
		t.Fatalf("expected success, got error: %v", getResultText(result))
	}

	verifyPromotionResult(t, handlers)
}

// TestHandleListLessons tests the list_lessons handler.
func TestHandleListLessons(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")
	createKdoDir(t, tmpDir)
	addTestLesson(t, handlers)

	request := createCallToolRequest("list_lessons", nil)
	result, err := handlers.HandleListLessons(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IsError {
		t.Fatalf("expected success, got error: %v", getResultText(result))
	}

	var listResult listLessonsResult
	if err := json.Unmarshal([]byte(getResultText(result)), &listResult); err != nil {
		t.Fatalf("failed to parse result: %v", err)
	}

	if listResult.Count != 1 {
		t.Errorf("expected count 1, got %d", listResult.Count)
	}
}

// TestHandleRemoveLesson tests the remove_lesson handler.
func TestHandleRemoveLesson(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")
	createKdoDir(t, tmpDir)
	addTestLesson(t, handlers)

	request := createCallToolRequest("remove_lesson", map[string]any{"title": "Test Lesson"})
	result, err := handlers.HandleRemoveLesson(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IsError {
		t.Fatalf("expected success, got error: %v", getResultText(result))
	}

	lessons, err := handlers.lessonStorage.List()
	if err != nil {
		t.Fatalf("failed to list lessons: %v", err)
	}

	if len(lessons) != 0 {
		t.Errorf("expected 0 lessons, got %d", len(lessons))
	}
}

// TestHandleCheckLessons tests the check_lessons handler.
func TestHandleCheckLessons(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")
	createKdoDir(t, tmpDir)
	addTestLesson(t, handlers)

	request := createCallToolRequest("check_lessons", nil)
	result, err := handlers.HandleCheckLessons(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.IsError {
		t.Fatalf("expected success, got error: %v", getResultText(result))
	}

	var checkResult checkLessonsResult
	if err := json.Unmarshal([]byte(getResultText(result)), &checkResult); err != nil {
		t.Fatalf("failed to parse result: %v", err)
	}

	if checkResult.Count != 1 {
		t.Errorf("expected count 1, got %d", checkResult.Count)
	}

	if checkResult.MaxLessons != entities.MaxRepoLessons {
		t.Errorf("expected maxLessons %d, got %d", entities.MaxRepoLessons, checkResult.MaxLessons)
	}
}

// TestCreateHandler tests the createHandler method.
func TestCreateHandler(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	toolNames := []string{
		"remember_issue", "list_issues", "forget_issue", "detect_issues",
		"add_lesson", "promote_lesson", "list_lessons", "remove_lesson", "check_lessons",
	}

	for _, name := range toolNames {
		handler := handlers.createHandler(name)
		if handler == nil {
			t.Errorf("createHandler(%q) returned nil", name)
		}
	}
}

// TestCreateHandlerUnknown tests createHandler with unknown tool name.
func TestCreateHandlerUnknown(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	handlers := NewMemoryHandlers(tmpDir, "test-session")

	handler := handlers.createHandler("unknown_tool")
	if handler == nil {
		t.Fatal("createHandler returned nil for unknown tool")
	}

	request := createCallToolRequest("unknown_tool", nil)
	result, err := handler(context.TODO(), request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.IsError {
		t.Error("expected error result for unknown tool")
	}
}

// Helper functions

func createCallToolRequest(name string, args map[string]any) mcplib.CallToolRequest {
	return mcplib.CallToolRequest{
		Params: mcplib.CallToolParams{
			Name:      name,
			Arguments: args,
		},
	}
}

func getResultText(result *mcplib.CallToolResult) string {
	if len(result.Content) == 0 {
		return ""
	}

	if textContent, ok := result.Content[0].(mcplib.TextContent); ok {
		return textContent.Text
	}

	return ""
}

func createKdoDir(t *testing.T, tmpDir string) {
	t.Helper()

	kdoDir := filepath.Join(tmpDir, ".kdo")
	if err := os.MkdirAll(kdoDir, 0o755); err != nil {
		t.Fatalf("failed to create .kdo directory: %v", err)
	}
}

func addTestIssue(t *testing.T, handlers *MemoryHandlers) {
	t.Helper()

	issue := entities.Issue{
		Title:     "Test Issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1"},
		Files:     []string{"file1.go"},
	}

	session, err := handlers.sessionStorage.Load()
	if err != nil {
		t.Fatalf("failed to load session: %v", err)
	}

	if err := session.AddIssue(issue); err != nil {
		t.Fatalf("failed to add issue: %v", err)
	}

	if err := handlers.sessionStorage.Save(session); err != nil {
		t.Fatalf("failed to save session: %v", err)
	}
}

func addTestLesson(t *testing.T, handlers *MemoryHandlers) {
	t.Helper()

	lesson := entities.Lesson{
		Title:     "Test Lesson",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1"},
	}

	if err := handlers.lessonStorage.Add(lesson); err != nil {
		t.Fatalf("failed to add lesson: %v", err)
	}
}

func verifyPromotionResult(t *testing.T, handlers *MemoryHandlers) {
	t.Helper()

	lessons, err := handlers.lessonStorage.List()
	if err != nil {
		t.Fatalf("failed to list lessons: %v", err)
	}

	if len(lessons) != 1 {
		t.Errorf("expected 1 lesson, got %d", len(lessons))
	}

	session, err := handlers.sessionStorage.Load()
	if err != nil {
		t.Fatalf("failed to load session: %v", err)
	}

	if session.IssueCount() != 0 {
		t.Errorf("expected 0 issues after promotion, got %d", session.IssueCount())
	}
}
