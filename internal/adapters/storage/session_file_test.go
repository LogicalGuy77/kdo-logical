package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/actualyze-ai/kdo/internal/entities"
)

func TestNewFileSessionStorage(t *testing.T) {
	t.Parallel()

	storage := NewFileSessionStorage("/repo/path", "test-session")

	if storage.SessionID() != "test-session" {
		t.Errorf("SessionID() = %q, want %q", storage.SessionID(), "test-session")
	}

	expectedRepoKey := ComputeRepoKey("/repo/path")
	if storage.RepoKey() != expectedRepoKey {
		t.Errorf("RepoKey() = %q, want %q", storage.RepoKey(), expectedRepoKey)
	}
}

func TestComputeRepoKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		path     string
		wantLen  int
		wantSame bool
	}{
		{"returns 16 chars", "/some/path", 16, false},
		{"same path same key", "/same/path", 16, true},
		{"different paths different keys", "/different/path", 16, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := ComputeRepoKey(tt.path)

			if len(key) != tt.wantLen {
				t.Errorf("ComputeRepoKey() length = %d, want %d", len(key), tt.wantLen)
			}
		})
	}

	// Verify same path produces same key
	key1 := ComputeRepoKey("/same/path")
	key2 := ComputeRepoKey("/same/path")

	if key1 != key2 {
		t.Errorf("Same path produced different keys: %q vs %q", key1, key2)
	}

	// Verify different paths produce different keys
	key3 := ComputeRepoKey("/different/path")
	if key1 == key3 {
		t.Errorf("Different paths produced same key: %q", key1)
	}
}

func TestSessionStoragePath(t *testing.T) {
	t.Parallel()

	// Set XDG_STATE_HOME for predictable test
	originalXDG := os.Getenv("XDG_STATE_HOME")
	t.Cleanup(func() {
		if originalXDG != "" {
			_ = os.Setenv("XDG_STATE_HOME", originalXDG)
		} else {
			_ = os.Unsetenv("XDG_STATE_HOME")
		}
	})

	_ = os.Setenv("XDG_STATE_HOME", "/tmp/state")

	path := SessionStoragePath("abc123", "session-1")
	expected := "/tmp/state/kdo/operational-memory/abc123/session-1.json"

	if path != expected {
		t.Errorf("SessionStoragePath() = %q, want %q", path, expected)
	}
}

func TestFileSessionStorage_Load_NewSession(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := newTestSessionStorage(t, tmpDir, "new-session")

	session, err := storage.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if session.ID != "new-session" {
		t.Errorf("ID = %q, want %q", session.ID, "new-session")
	}

	if len(session.Issues) != 0 {
		t.Errorf("Issues count = %d, want 0", len(session.Issues))
	}
}

func TestFileSessionStorage_SaveAndLoad(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := newTestSessionStorage(t, tmpDir, "save-test")

	session := createTestSession("save-test", storage.RepoKey())
	session.Issues = []entities.Issue{validIssue("Test Issue")}

	if err := storage.Save(session); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := storage.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if loaded.ID != session.ID {
		t.Errorf("ID = %q, want %q", loaded.ID, session.ID)
	}

	if len(loaded.Issues) != 1 {
		t.Errorf("Issues count = %d, want 1", len(loaded.Issues))
	}

	if loaded.Issues[0].Title != "Test Issue" {
		t.Errorf("Issue title = %q, want %q", loaded.Issues[0].Title, "Test Issue")
	}
}

func TestFileSessionStorage_Save_CreatesDirectory(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	nestedPath := filepath.Join(tmpDir, "nested", "repo")
	storage := newTestSessionStorage(t, nestedPath, "dir-test")

	session := createTestSession("dir-test", storage.RepoKey())

	err := storage.Save(session)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(storage.Path()); os.IsNotExist(err) {
		t.Errorf("Session file was not created at %s", storage.Path())
	}
}

func TestFileSessionStorage_Load_InvalidJSON(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := newTestSessionStorage(t, tmpDir, "invalid-json")

	// Create directory and write invalid JSON
	dir := filepath.Dir(storage.Path())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	if err := os.WriteFile(storage.Path(), []byte("invalid json"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := storage.Load()
	if err == nil {
		t.Fatal("Load() expected error for invalid JSON")
	}

	var parseErr *ParseError
	if !errors.As(err, &parseErr) {
		t.Errorf("Load() error should contain *ParseError, got %T: %v", err, err)
	}
}

func TestFileSessionStorage_Persistence(t *testing.T) {
	// Not parallel - modifies XDG_STATE_HOME environment variable

	tmpDir := t.TempDir()

	// Set XDG_STATE_HOME once for the entire test
	originalXDG := os.Getenv("XDG_STATE_HOME")
	_ = os.Setenv("XDG_STATE_HOME", tmpDir)
	t.Cleanup(func() {
		if originalXDG != "" {
			_ = os.Setenv("XDG_STATE_HOME", originalXDG)
		} else {
			_ = os.Unsetenv("XDG_STATE_HOME")
		}
	})

	// Create first storage instance and save
	storage1 := NewFileSessionStorage(tmpDir, "persist-test")
	session := createTestSession("persist-test", storage1.RepoKey())
	session.Issues = []entities.Issue{
		validIssue("Issue One"),
		validIssue("Issue Two"),
	}

	if err := storage1.Save(session); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Create new storage instance and verify data persists
	storage2 := NewFileSessionStorage(tmpDir, "persist-test")
	loaded, err := storage2.Load()

	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(loaded.Issues) != 2 {
		t.Errorf("Issues count = %d, want 2", len(loaded.Issues))
	}
}

func TestFileSessionStorage_IssueFieldsPreserved(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := newTestSessionStorage(t, tmpDir, "fields-test")

	now := time.Now().Truncate(time.Second)
	issue := entities.Issue{
		Title:     "Complete Issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go", "file2.go"},
		Commands:  []string{"go test", "go build"},
		CreatedAt: now,
		UpdatedAt: now,
	}

	session := createTestSession("fields-test", storage.RepoKey())
	session.Issues = []entities.Issue{issue}

	if err := storage.Save(session); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := storage.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	loadedIssue := loaded.Issues[0]
	assertIssueFieldsMatch(t, issue, loadedIssue)
}

func TestFileSessionStorage_EmptySlicesPreserved(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	storage := newTestSessionStorage(t, tmpDir, "empty-test")

	session := createTestSession("empty-test", storage.RepoKey())
	session.Issues = []entities.Issue{}

	if err := storage.Save(session); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := storage.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if loaded.Issues == nil {
		t.Error("Issues should be empty slice, not nil")
	}

	if len(loaded.Issues) != 0 {
		t.Errorf("Issues count = %d, want 0", len(loaded.Issues))
	}
}

// newTestSessionStorage creates a FileSessionStorage for testing.
// It overrides the XDG_STATE_HOME to use the temp directory.
func newTestSessionStorage(t *testing.T, tmpDir, sessionID string) *FileSessionStorage {
	t.Helper()

	// Override XDG_STATE_HOME for this test
	originalXDG := os.Getenv("XDG_STATE_HOME")
	_ = os.Setenv("XDG_STATE_HOME", tmpDir)
	t.Cleanup(func() {
		if originalXDG != "" {
			_ = os.Setenv("XDG_STATE_HOME", originalXDG)
		} else {
			_ = os.Unsetenv("XDG_STATE_HOME")
		}
	})

	return NewFileSessionStorage(tmpDir, sessionID)
}

// createTestSession creates a test session with the given ID and repo key.
func createTestSession(id, repoKey string) *entities.Session {
	now := time.Now()

	return &entities.Session{
		ID:        id,
		RepoKey:   repoKey,
		Issues:    []entities.Issue{},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// validIssue creates a valid issue for testing.
func validIssue(title string) entities.Issue {
	now := time.Now()

	return entities.Issue{
		Title:     title,
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1", "Step 2"},
		Files:     []string{"file.go"},
		Commands:  []string{"go test"},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// assertIssueFieldsMatch verifies all issue fields match.
func assertIssueFieldsMatch(t *testing.T, expected, actual entities.Issue) {
	t.Helper()

	if actual.Title != expected.Title {
		t.Errorf("Title = %q, want %q", actual.Title, expected.Title)
	}

	if actual.Symptom != expected.Symptom {
		t.Errorf("Symptom = %q, want %q", actual.Symptom, expected.Symptom)
	}

	if actual.RootCause != expected.RootCause {
		t.Errorf("RootCause = %q, want %q", actual.RootCause, expected.RootCause)
	}

	assertStringSlicesEqual(t, "FixSteps", expected.FixSteps, actual.FixSteps)
	assertStringSlicesEqual(t, "Files", expected.Files, actual.Files)
	assertStringSlicesEqual(t, "Commands", expected.Commands, actual.Commands)
}

// assertStringSlicesEqual verifies two string slices are equal.
func assertStringSlicesEqual(t *testing.T, name string, expected, actual []string) {
	t.Helper()

	if len(actual) != len(expected) {
		t.Errorf("%s length = %d, want %d", name, len(actual), len(expected))
		return
	}

	for i := range expected {
		if actual[i] != expected[i] {
			t.Errorf("%s[%d] = %q, want %q", name, i, actual[i], expected[i])
		}
	}
}
