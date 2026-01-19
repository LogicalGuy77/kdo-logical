package memory

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestComputeRepoKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    string
		wantLen int
	}{
		{name: "simple path", path: "/home/user/project", wantLen: 16},
		{name: "empty path", path: "", wantLen: 16},
		{name: "path with special chars", path: "/home/user/my-project_v2.0", wantLen: 16},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := ComputeRepoKey(tt.path)

			if len(got) != tt.wantLen {
				t.Errorf("ComputeRepoKey() length = %d, want %d", len(got), tt.wantLen)
			}

			if !isHexString(got) {
				t.Errorf("ComputeRepoKey() = %q, want hex string", got)
			}
		})
	}
}

func TestComputeRepoKeyDeterministic(t *testing.T) {
	t.Parallel()

	path := "/home/user/project"
	key1 := ComputeRepoKey(path)
	key2 := ComputeRepoKey(path)

	if key1 != key2 {
		t.Errorf("ComputeRepoKey() not deterministic: %q != %q", key1, key2)
	}
}

func TestComputeRepoKeyUniqueness(t *testing.T) {
	t.Parallel()

	path1 := "/home/user/project1"
	path2 := "/home/user/project2"

	key1 := ComputeRepoKey(path1)
	key2 := ComputeRepoKey(path2)

	if key1 == key2 {
		t.Errorf("ComputeRepoKey() produced same key for different paths: %q", key1)
	}
}

func TestSessionStoragePath(t *testing.T) {
	t.Parallel()

	runStoragePathTest(t, "/custom/state", "abc123", "session-1",
		[]string{"/custom/state", "kdo", "operational-memory", "abc123", "session-1.json"})

	runStoragePathTest(t, "", "def456", "session-2",
		[]string{".local", "state", "kdo", "operational-memory", "def456", "session-2.json"})
}

func runStoragePathTest(t *testing.T, xdgState, repoKey, sessionID string, wantParts []string) {
	t.Helper()

	origXDG := os.Getenv("XDG_STATE_HOME")
	t.Cleanup(func() { _ = os.Setenv("XDG_STATE_HOME", origXDG) })

	_ = os.Setenv("XDG_STATE_HOME", xdgState)

	got := SessionStoragePath(repoKey, sessionID)

	for _, part := range wantParts {
		if !strings.Contains(got, part) {
			t.Errorf("SessionStoragePath() = %q, want to contain %q", got, part)
		}
	}
}

func TestFileSessionStoreRemember(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	issue := validTestIssue()

	if err := store.Remember(issue); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	issues, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(issues) != 1 {
		t.Errorf("List() returned %d issues, want 1", len(issues))
	}

	if issues[0].Title != issue.Title {
		t.Errorf("List()[0].Title = %q, want %q", issues[0].Title, issue.Title)
	}
}

func TestFileSessionStoreRememberValidation(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	issue := Issue{
		Title:     strings.Repeat("a", MaxTitleLength+1),
		Symptom:   "test symptom",
		RootCause: "test cause",
		FixSteps:  []string{"step 1"},
	}

	err := store.Remember(issue)
	if err == nil {
		t.Error("Remember() expected validation error, got nil")
	}

	if _, ok := err.(*ErrValidation); !ok {
		t.Errorf("Remember() error type = %T, want *ErrValidation", err)
	}
}

func TestFileSessionStoreRememberUpsert(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	issue1 := validTestIssue()
	issue1.Symptom = "original symptom"

	if err := store.Remember(issue1); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	issue2 := validTestIssue()
	issue2.Symptom = "updated symptom"

	if err := store.Remember(issue2); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	issues, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(issues) != 1 {
		t.Errorf("List() returned %d issues, want 1 (upsert)", len(issues))
	}

	if issues[0].Symptom != "updated symptom" {
		t.Errorf("List()[0].Symptom = %q, want %q", issues[0].Symptom, "updated symptom")
	}
}

func TestFileSessionStoreRememberCapacity(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	for i := range MaxSessionIssues {
		issue := validTestIssue()
		issue.Title = "Issue " + itoa(i+1)

		if err := store.Remember(issue); err != nil {
			t.Fatalf("Remember() error = %v at issue %d", err, i)
		}
	}

	issue := validTestIssue()
	issue.Title = "One too many"

	err := store.Remember(issue)
	if err == nil {
		t.Error("Remember() expected capacity error, got nil")
	}

	if _, ok := err.(*ErrCapacity); !ok {
		t.Errorf("Remember() error type = %T, want *ErrCapacity", err)
	}
}

func TestFileSessionStoreList(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	issues, listErr := store.List()
	if listErr != nil {
		t.Fatalf("List() error = %v", listErr)
	}

	if len(issues) != 0 {
		t.Errorf("List() returned %d issues, want 0", len(issues))
	}

	for i := range 3 {
		issue := validTestIssue()
		issue.Title = "Issue " + itoa(i+1)

		if rememberErr := store.Remember(issue); rememberErr != nil {
			t.Fatalf("Remember() error = %v", rememberErr)
		}
	}

	issues, listErr = store.List()
	if listErr != nil {
		t.Fatalf("List() error = %v", listErr)
	}

	if len(issues) != 3 {
		t.Errorf("List() returned %d issues, want 3", len(issues))
	}
}

func TestFileSessionStoreForget(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	issue := validTestIssue()
	if err := store.Remember(issue); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	if err := store.Forget(issue.Title); err != nil {
		t.Fatalf("Forget() error = %v", err)
	}

	issues, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(issues) != 0 {
		t.Errorf("List() returned %d issues after Forget, want 0", len(issues))
	}
}

func TestFileSessionStoreForgetNotFound(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	err := store.Forget("nonexistent")
	if err == nil {
		t.Error("Forget() expected not found error, got nil")
	}

	if _, ok := err.(*ErrNotFound); !ok {
		t.Errorf("Forget() error type = %T, want *ErrNotFound", err)
	}
}

func TestFileSessionStoreCount(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	count, countErr := store.Count()
	if countErr != nil {
		t.Fatalf("Count() error = %v", countErr)
	}

	if count != 0 {
		t.Errorf("Count() = %d, want 0", count)
	}

	for i := range 5 {
		issue := validTestIssue()
		issue.Title = "Issue " + itoa(i+1)

		if rememberErr := store.Remember(issue); rememberErr != nil {
			t.Fatalf("Remember() error = %v", rememberErr)
		}
	}

	count, countErr = store.Count()
	if countErr != nil {
		t.Fatalf("Count() error = %v", countErr)
	}

	if count != 5 {
		t.Errorf("Count() = %d, want 5", count)
	}
}

func TestFileSessionStoreMalformedJSON(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	if err := os.MkdirAll(filepath.Dir(store.Path()), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	if err := os.WriteFile(store.Path(), []byte("{invalid json"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := store.List()
	if err == nil {
		t.Error("List() expected parse error, got nil")
	}

	if !strings.Contains(err.Error(), "parse error") {
		t.Errorf("List() error = %v, want error containing 'parse error'", err)
	}
}

func TestFileSessionStoreAtomicWrite(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	issue := validTestIssue()
	if err := store.Remember(issue); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	content, err := os.ReadFile(store.Path())
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	var data SessionData
	if err := json.Unmarshal(content, &data); err != nil {
		t.Errorf("File content is not valid JSON: %v", err)
	}

	if len(data.Issues) != 1 {
		t.Errorf("File contains %d issues, want 1", len(data.Issues))
	}
}

func TestFileSessionStorePreservesCreatedAt(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	issue := validTestIssue()
	if err := store.Remember(issue); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	issues, listErr := store.List()
	if listErr != nil {
		t.Fatalf("List() error = %v", listErr)
	}

	createdAt := issues[0].CreatedAt

	issue.Symptom = "updated"
	if rememberErr := store.Remember(issue); rememberErr != nil {
		t.Fatalf("Remember() error = %v", rememberErr)
	}

	issues, listErr = store.List()
	if listErr != nil {
		t.Fatalf("List() error = %v", listErr)
	}

	if !issues[0].CreatedAt.Equal(createdAt) {
		t.Errorf("CreatedAt changed after update: %v != %v", issues[0].CreatedAt, createdAt)
	}

	if issues[0].UpdatedAt.Equal(createdAt) {
		t.Error("UpdatedAt should be different from CreatedAt after update")
	}
}

func TestFileSessionStoreEmptyJSONFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	if err := os.MkdirAll(filepath.Dir(store.Path()), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	// Write empty file
	if err := os.WriteFile(store.Path(), []byte(""), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := store.List()
	if err == nil {
		t.Error("List() expected parse error for empty file, got nil")
	}

	if _, ok := err.(*ErrParse); !ok {
		// Check if it's wrapped
		if !strings.Contains(err.Error(), "parse error") {
			t.Errorf("List() error = %v, want error containing 'parse error'", err)
		}
	}
}

func TestFileSessionStorePartialJSON(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	if err := os.MkdirAll(filepath.Dir(store.Path()), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	// Write truncated JSON (missing closing brace)
	truncatedJSON := `{"sessionID": "test", "issues": [`
	if err := os.WriteFile(store.Path(), []byte(truncatedJSON), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := store.List()
	if err == nil {
		t.Error("List() expected parse error for truncated JSON, got nil")
	}

	if !strings.Contains(err.Error(), "parse error") {
		t.Errorf("List() error = %v, want error containing 'parse error'", err)
	}
}

func TestFileSessionStoreWrongJSONStructure(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	if err := os.MkdirAll(filepath.Dir(store.Path()), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	// Write valid JSON but wrong structure (array instead of object)
	wrongStructure := `["item1", "item2"]`
	if err := os.WriteFile(store.Path(), []byte(wrongStructure), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := store.List()
	if err == nil {
		t.Error("List() expected parse error for wrong structure, got nil")
	}

	if !strings.Contains(err.Error(), "parse error") {
		t.Errorf("List() error = %v, want error containing 'parse error'", err)
	}
}

func TestFileSessionStoreJSONWithExtraFields(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	if err := os.MkdirAll(filepath.Dir(store.Path()), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	// Write JSON with extra unknown fields - should be handled gracefully
	jsonWithExtras := `{
		"sessionID": "test-session",
		"repoKey": "abc123",
		"unknownField": "should be ignored",
		"createdAt": "2024-01-01T00:00:00Z",
		"updatedAt": "2024-01-01T00:00:00Z",
		"issues": []
	}`
	if err := os.WriteFile(store.Path(), []byte(jsonWithExtras), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	// Should succeed - extra fields are ignored
	issues, err := store.List()
	if err != nil {
		t.Errorf("List() error = %v, want nil (extra fields should be ignored)", err)
	}

	if len(issues) != 0 {
		t.Errorf("List() returned %d issues, want 0", len(issues))
	}
}

func TestFileSessionStoreConcurrentRemember(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	const numGoroutines = 10
	successCount := runConcurrentRemember(store, numGoroutines)

	// At least one operation should succeed
	if successCount == 0 {
		t.Error("Concurrent Remember() all operations failed")
	}

	// Verify data integrity - file should be valid JSON
	issues, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v, file may be corrupted", err)
	}

	// Should have at least one issue (atomic writes prevent corruption)
	if len(issues) == 0 {
		t.Error("List() returned 0 issues, expected at least 1")
	}

	// Verify each issue has valid data
	for _, issue := range issues {
		if issue.Title == "" {
			t.Error("Found issue with empty title - data corruption")
		}
	}
}

// runConcurrentRemember executes concurrent Remember operations and returns success count.
func runConcurrentRemember(store *FileSessionStore, numGoroutines int) int {
	errChan := make(chan error, numGoroutines)

	// Note: The current implementation uses atomic file writes but doesn't
	// synchronize concurrent access. This verifies no panics and valid JSON.
	for i := range numGoroutines {
		go func(idx int) {
			issue := validTestIssue()
			issue.Title = "Concurrent Issue " + itoa(idx+1)
			errChan <- store.Remember(issue)
		}(i)
	}

	var successCount int
	for range numGoroutines {
		if err := <-errChan; err == nil {
			successCount++
		}
	}

	return successCount
}

func TestFileSessionStoreConcurrentList(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	// Add some initial issues
	addTestIssues(t, store, 5)

	const numGoroutines = 20
	errors, counts := runConcurrentList(store, numGoroutines)

	// All List operations should succeed
	if len(errors) > 0 {
		t.Errorf("Concurrent List() had %d errors: %v", len(errors), errors)
	}

	// All should return the same count
	for _, count := range counts {
		if count != 5 {
			t.Errorf("Concurrent List() returned %d issues, want 5", count)
		}
	}
}

// addTestIssues adds n test issues to the store.
func addTestIssues(t *testing.T, store *FileSessionStore, n int) {
	t.Helper()

	for i := range n {
		issue := validTestIssue()
		issue.Title = "Issue " + itoa(i+1)

		if err := store.Remember(issue); err != nil {
			t.Fatalf("Remember() error = %v", err)
		}
	}
}

// runConcurrentList executes concurrent List operations and returns errors and counts.
func runConcurrentList(store *FileSessionStore, numGoroutines int) (errs []error, counts []int) {
	errChan := make(chan error, numGoroutines)
	resultChan := make(chan int, numGoroutines)

	for range numGoroutines {
		go func() {
			issues, err := store.List()
			if err != nil {
				errChan <- err
				resultChan <- 0
			} else {
				errChan <- nil
				resultChan <- len(issues)
			}
		}()
	}

	for range numGoroutines {
		if err := <-errChan; err != nil {
			errs = append(errs, err)
		}

		counts = append(counts, <-resultChan)
	}

	return errs, counts
}

func TestFileSessionStoreEmptyWorktreePath(t *testing.T) {
	// Not parallel - this test modifies environment variables
	tmpDir := t.TempDir()

	// Create store with empty worktree path using direct construction
	repoKey := ComputeRepoKey("")
	sessionID := "test-session"
	path := filepath.Join(tmpDir, "kdo", "operational-memory", repoKey, sessionID+".json")

	store := &FileSessionStore{
		sessionID: sessionID,
		repoKey:   repoKey,
		path:      path,
	}

	// Should still work - empty path produces a valid hash
	if store.RepoKey() == "" {
		t.Error("RepoKey() should not be empty even with empty worktree path")
	}

	if len(store.RepoKey()) != 16 {
		t.Errorf("RepoKey() length = %d, want 16", len(store.RepoKey()))
	}

	// Operations should still work
	issue := validTestIssue()
	if err := store.Remember(issue); err != nil {
		t.Errorf("Remember() error = %v", err)
	}

	issues, err := store.List()
	if err != nil {
		t.Errorf("List() error = %v", err)
	}

	if len(issues) != 1 {
		t.Errorf("List() returned %d issues, want 1", len(issues))
	}
}

func TestFileSessionStoreEmptySessionID(t *testing.T) {
	// Not parallel - uses direct path construction
	tmpDir := t.TempDir()

	// Create store with empty session ID using direct construction
	repoKey := ComputeRepoKey("/test/repo")
	sessionID := ""
	path := filepath.Join(tmpDir, "kdo", "operational-memory", repoKey, sessionID+".json")

	store := &FileSessionStore{
		sessionID: sessionID,
		repoKey:   repoKey,
		path:      path,
	}

	// Should still work - creates file with .json extension
	if store.SessionID() != "" {
		t.Errorf("SessionID() = %q, want empty string", store.SessionID())
	}

	// Path should end with .json
	if !strings.HasSuffix(store.Path(), ".json") {
		t.Errorf("Path() = %q, want suffix .json", store.Path())
	}

	// Operations should still work
	issue := validTestIssue()
	if err := store.Remember(issue); err != nil {
		t.Errorf("Remember() error = %v", err)
	}

	issues, err := store.List()
	if err != nil {
		t.Errorf("List() error = %v", err)
	}

	if len(issues) != 1 {
		t.Errorf("List() returned %d issues, want 1", len(issues))
	}
}

func TestFileSessionStoreFileNotFoundCreatesNew(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	// Verify file doesn't exist
	if _, err := os.Stat(store.Path()); !os.IsNotExist(err) {
		t.Fatalf("Expected file to not exist initially")
	}

	// List should return empty slice, not error
	issues, err := store.List()
	if err != nil {
		t.Errorf("List() error = %v, want nil for non-existent file", err)
	}

	if len(issues) != 0 {
		t.Errorf("List() returned %d issues, want 0", len(issues))
	}

	// Count should return 0, not error
	count, err := store.Count()
	if err != nil {
		t.Errorf("Count() error = %v, want nil for non-existent file", err)
	}

	if count != 0 {
		t.Errorf("Count() = %d, want 0", count)
	}
}

func TestFileSessionStoreNullJSONValues(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	if err := os.MkdirAll(filepath.Dir(store.Path()), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	// Write JSON with null values for arrays
	jsonWithNulls := `{
		"sessionID": "test-session",
		"repoKey": "abc123",
		"createdAt": "2024-01-01T00:00:00Z",
		"updatedAt": "2024-01-01T00:00:00Z",
		"issues": null
	}`
	if err := os.WriteFile(store.Path(), []byte(jsonWithNulls), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	// Should handle null issues array gracefully
	issues, err := store.List()
	if err != nil {
		t.Errorf("List() error = %v, want nil (null issues should be handled)", err)
	}

	if issues == nil {
		t.Error("List() returned nil slice, want empty slice")
	}
}

func TestFileSessionStoreJSONWithMissingFields(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	store := newTestSessionStore(t, tmpDir)

	if err := os.MkdirAll(filepath.Dir(store.Path()), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	// Write minimal valid JSON (missing optional fields)
	minimalJSON := `{"issues": []}`
	if err := os.WriteFile(store.Path(), []byte(minimalJSON), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	// Should succeed - missing fields get zero values
	issues, err := store.List()
	if err != nil {
		t.Errorf("List() error = %v, want nil (missing fields should use defaults)", err)
	}

	if len(issues) != 0 {
		t.Errorf("List() returned %d issues, want 0", len(issues))
	}
}

// Helper functions

// newTestSessionStore creates a FileSessionStore for testing that uses
// the provided tmpDir directly, avoiding environment variable race conditions.
func newTestSessionStore(t *testing.T, tmpDir string) *FileSessionStore {
	t.Helper()

	// Create store with a path directly in tmpDir to avoid XDG_STATE_HOME races
	repoKey := ComputeRepoKey("/test/repo")
	sessionID := "test-session"
	path := filepath.Join(tmpDir, "kdo", "operational-memory", repoKey, sessionID+".json")

	return &FileSessionStore{
		sessionID: sessionID,
		repoKey:   repoKey,
		path:      path,
	}
}

func validTestIssue() Issue {
	return Issue{
		Title:     "Test Issue",
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go", "file2.go"},
		Commands:  []string{"go test"},
	}
}

func isHexString(s string) bool {
	for _, ch := range s {
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f')) {
			return false
		}
	}

	return true
}

// =============================================================================
// Promote() Tests for Task 7.2
// Validates: Requirements 5.1, 5.2, 5.3
// =============================================================================

// TestFileSessionStorePromote tests basic promotion from session to repo.
func TestFileSessionStorePromote(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := newTestSessionStore(t, tmpDir)
	lessonStore := NewFileLessonStore(tmpDir)

	issue := validTestIssue()
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	if err := sessionStore.Promote(issue.Title, lessonStore, false); err != nil {
		t.Fatalf("Promote() error = %v", err)
	}

	// Verify lesson was added to repo
	lessons, err := lessonStore.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 1 {
		t.Errorf("List() returned %d lessons, want 1", len(lessons))
	}

	if lessons[0].Title != issue.Title {
		t.Errorf("Lesson title = %q, want %q", lessons[0].Title, issue.Title)
	}
}

// TestFileSessionStorePromotePreservesData tests that promotion preserves all data.
// Validates: Requirement 5.2
func TestFileSessionStorePromotePreservesData(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := newTestSessionStore(t, tmpDir)
	lessonStore := NewFileLessonStore(tmpDir)

	issue := createDetailedTestIssue()
	rememberAndPromote(t, sessionStore, lessonStore, issue, false)

	lesson := getFirstLesson(t, lessonStore)
	verifyLessonMatchesIssue(t, lesson, issue)
}

// createDetailedTestIssue creates an issue with all fields populated.
func createDetailedTestIssue() Issue {
	return Issue{
		Title:     "Test Issue for Promotion",
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1", "Step 2", "Step 3"},
		Files:     []string{"file1.go", "file2.go"},
		Commands:  []string{"go test", "go build"},
	}
}

// rememberAndPromote adds an issue to session and promotes it.
func rememberAndPromote(t *testing.T, sessionStore *FileSessionStore, lessonStore *FileLessonStore, issue Issue, remove bool) {
	t.Helper()

	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	if err := sessionStore.Promote(issue.Title, lessonStore, remove); err != nil {
		t.Fatalf("Promote() error = %v", err)
	}
}

// getFirstLesson retrieves the first lesson from the store.
func getFirstLesson(t *testing.T, lessonStore *FileLessonStore) Lesson {
	t.Helper()

	lessons, err := lessonStore.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 1 {
		t.Fatalf("List() returned %d lessons, want 1", len(lessons))
	}

	return lessons[0]
}

// verifyLessonMatchesIssue checks that a lesson contains the issue's data.
func verifyLessonMatchesIssue(t *testing.T, lesson Lesson, issue Issue) {
	t.Helper()

	if lesson.Title != issue.Title {
		t.Errorf("Title = %q, want %q", lesson.Title, issue.Title)
	}

	if lesson.Symptom != issue.Symptom {
		t.Errorf("Symptom = %q, want %q", lesson.Symptom, issue.Symptom)
	}

	if lesson.RootCause != issue.RootCause {
		t.Errorf("RootCause = %q, want %q", lesson.RootCause, issue.RootCause)
	}

	if !stringSlicesEqual(lesson.Fix, issue.FixSteps) {
		t.Errorf("Fix = %v, want %v", lesson.Fix, issue.FixSteps)
	}

	if !stringSlicesEqual(lesson.Files, issue.Files) {
		t.Errorf("Files = %v, want %v", lesson.Files, issue.Files)
	}
}

// TestFileSessionStorePromoteRemovesFromSession tests optional removal from session.
// Validates: Requirement 5.3
func TestFileSessionStorePromoteRemovesFromSession(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := newTestSessionStore(t, tmpDir)
	lessonStore := NewFileLessonStore(tmpDir)

	issue := validTestIssue()
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	// Promote with removeFromSession = true
	if err := sessionStore.Promote(issue.Title, lessonStore, true); err != nil {
		t.Fatalf("Promote() error = %v", err)
	}

	// Verify issue was removed from session
	issues, err := sessionStore.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(issues) != 0 {
		t.Errorf("Session still has %d issues, want 0", len(issues))
	}

	// Verify lesson was added to repo
	lessons, err := lessonStore.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 1 {
		t.Errorf("Repo has %d lessons, want 1", len(lessons))
	}
}

// TestFileSessionStorePromoteKeepsInSession tests that issue remains in session
// when removeFromSession is false.
func TestFileSessionStorePromoteKeepsInSession(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := newTestSessionStore(t, tmpDir)
	lessonStore := NewFileLessonStore(tmpDir)

	issue := validTestIssue()
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	// Promote with removeFromSession = false
	if err := sessionStore.Promote(issue.Title, lessonStore, false); err != nil {
		t.Fatalf("Promote() error = %v", err)
	}

	// Verify issue is still in session
	issues, err := sessionStore.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(issues) != 1 {
		t.Errorf("Session has %d issues, want 1", len(issues))
	}

	// Verify lesson was also added to repo
	lessons, err := lessonStore.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 1 {
		t.Errorf("Repo has %d lessons, want 1", len(lessons))
	}
}

// TestFileSessionStorePromoteNotFound tests promotion of non-existent issue.
func TestFileSessionStorePromoteNotFound(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := newTestSessionStore(t, tmpDir)
	lessonStore := NewFileLessonStore(tmpDir)

	err := sessionStore.Promote("nonexistent", lessonStore, false)
	if err == nil {
		t.Fatal("Promote() should return error for non-existent issue")
	}

	if _, ok := err.(*ErrNotFound); !ok {
		t.Errorf("Promote() error type = %T, want *ErrNotFound", err)
	}
}

// TestFileSessionStorePromoteDuplicateLesson tests promotion when lesson already exists.
func TestFileSessionStorePromoteDuplicateLesson(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := newTestSessionStore(t, tmpDir)
	lessonStore := NewFileLessonStore(tmpDir)

	issue := validTestIssue()
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	// First promotion should succeed
	if err := sessionStore.Promote(issue.Title, lessonStore, false); err != nil {
		t.Fatalf("First Promote() error = %v", err)
	}

	// Second promotion should fail with duplicate error
	err := sessionStore.Promote(issue.Title, lessonStore, false)
	if err == nil {
		t.Fatal("Second Promote() should return error for duplicate lesson")
	}

	if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("Error should mention duplicate, got: %v", err)
	}
}

// TestFileSessionStorePromoteRepoCapacity tests promotion when repo is at capacity.
func TestFileSessionStorePromoteRepoCapacity(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := newTestSessionStore(t, tmpDir)
	lessonStore := NewFileLessonStore(tmpDir)

	// Fill up the lesson store
	for i := 0; i < MaxRepoLessons; i++ {
		lesson := Lesson{
			Title:     "Existing Lesson " + itoa(i+1),
			Symptom:   "symptom",
			RootCause: "cause",
			Fix:       []string{"fix"},
		}

		if err := lessonStore.Add(lesson); err != nil {
			t.Fatalf("Add() error = %v at lesson %d", err, i)
		}
	}

	// Add an issue to session
	issue := validTestIssue()
	if err := sessionStore.Remember(issue); err != nil {
		t.Fatalf("Remember() error = %v", err)
	}

	// Promotion should fail due to capacity
	err := sessionStore.Promote(issue.Title, lessonStore, false)
	if err == nil {
		t.Fatal("Promote() should return error when repo is at capacity")
	}

	if !strings.Contains(err.Error(), "capacity") {
		t.Errorf("Error should mention capacity, got: %v", err)
	}
}

// TestFileSessionStorePromoteEmptySession tests promotion from empty session.
func TestFileSessionStorePromoteEmptySession(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := newTestSessionStore(t, tmpDir)
	lessonStore := NewFileLessonStore(tmpDir)

	err := sessionStore.Promote("any title", lessonStore, false)
	if err == nil {
		t.Fatal("Promote() should return error for empty session")
	}

	if _, ok := err.(*ErrNotFound); !ok {
		t.Errorf("Promote() error type = %T, want *ErrNotFound", err)
	}
}

// TestFileSessionStorePromoteMultipleIssues tests promoting one of multiple issues.
func TestFileSessionStorePromoteMultipleIssues(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := newTestSessionStore(t, tmpDir)
	lessonStore := NewFileLessonStore(tmpDir)

	addMultipleTestIssues(t, sessionStore, 3)

	if err := sessionStore.Promote("Issue 2", lessonStore, true); err != nil {
		t.Fatalf("Promote() error = %v", err)
	}

	verifySessionIssueCount(t, sessionStore, 2)
	verifyRemainingIssues(t, sessionStore, []string{"Issue 1", "Issue 3"})
	verifyPromotedLesson(t, lessonStore, "Issue 2")
}

// addMultipleTestIssues adds n test issues with numbered titles.
func addMultipleTestIssues(t *testing.T, store *FileSessionStore, n int) {
	t.Helper()

	for i := range n {
		issue := validTestIssue()
		issue.Title = "Issue " + itoa(i+1)

		if err := store.Remember(issue); err != nil {
			t.Fatalf("Remember() error = %v", err)
		}
	}
}

// verifySessionIssueCount checks the session has the expected number of issues.
func verifySessionIssueCount(t *testing.T, store *FileSessionStore, expected int) {
	t.Helper()

	issues, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(issues) != expected {
		t.Errorf("Session has %d issues, want %d", len(issues), expected)
	}
}

// verifyRemainingIssues checks that the session contains issues with the expected titles.
func verifyRemainingIssues(t *testing.T, store *FileSessionStore, expectedTitles []string) {
	t.Helper()

	issues, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	titles := make([]string, len(issues))
	for i := range issues {
		titles[i] = issues[i].Title
	}

	for _, expected := range expectedTitles {
		if !contains(titles, expected) {
			t.Errorf("Expected issue %q not found in %v", expected, titles)
		}
	}
}

// verifyPromotedLesson checks that the lesson store contains a lesson with the expected title.
func verifyPromotedLesson(t *testing.T, store *FileLessonStore, expectedTitle string) {
	t.Helper()

	lessons, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(lessons) != 1 {
		t.Errorf("Repo has %d lessons, want 1", len(lessons))
	}

	if lessons[0].Title != expectedTitle {
		t.Errorf("Lesson title = %q, want %q", lessons[0].Title, expectedTitle)
	}
}

// TestFileSessionStorePromoteDoesNotShareSlices tests that promoted lesson
// doesn't share underlying arrays with the original issue.
func TestFileSessionStorePromoteDoesNotShareSlices(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	sessionStore := newTestSessionStore(t, tmpDir)
	lessonStore := NewFileLessonStore(tmpDir)

	issue := createSliceTestIssue()
	rememberAndPromote(t, sessionStore, lessonStore, issue, false)

	// Modify the original issue's slices
	issue.FixSteps[0] = "modified step"
	issue.Files[0] = "modified.go"

	lesson := getFirstLesson(t, lessonStore)
	verifySliceIndependence(t, lesson)
}

// createSliceTestIssue creates an issue for testing slice independence.
func createSliceTestIssue() Issue {
	return Issue{
		Title:     "Slice Independence Test",
		Symptom:   "test symptom",
		RootCause: "test cause",
		FixSteps:  []string{"step 1", "step 2"},
		Files:     []string{"file1.go", "file2.go"},
		Commands:  []string{"cmd1"},
	}
}

// verifySliceIndependence checks that lesson slices weren't modified.
func verifySliceIndependence(t *testing.T, lesson Lesson) {
	t.Helper()

	if lesson.Fix[0] == "modified step" {
		t.Error("Lesson Fix shares underlying array with Issue FixSteps")
	}

	if lesson.Files[0] == "modified.go" {
		t.Error("Lesson Files shares underlying array with Issue Files")
	}
}

// contains checks if a string slice contains a specific string.
func contains(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}

	return false
}
