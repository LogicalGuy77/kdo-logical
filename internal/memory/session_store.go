// Package memory provides operational memory storage for AI agents.
package memory

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// SessionData represents the JSON structure for session memory storage.
type SessionData struct {
	SessionID string    `json:"sessionID"`
	RepoKey   string    `json:"repoKey"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Issues    []Issue   `json:"issues"`
}

// LessonStore manages persistent repo lessons.
// This interface is defined here for the Promote method signature.
// Full implementation will be in lesson_store.go (task 6).
type LessonStore interface {
	// Add creates a new lesson in the repo.
	Add(lesson Lesson) error

	// List returns all lessons from the repo.
	List() ([]Lesson, error)

	// Remove deletes a lesson by title.
	Remove(title string) error

	// Check validates the lessons file and returns stats.
	Check() (Stats, error)

	// Find searches lessons by query.
	Find(query string) ([]Lesson, error)
}

// Stats contains lesson file statistics.
type Stats struct {
	Count          int
	TotalSize      int
	RemainingSlots int
	RemainingBytes int
}

// SessionStore manages ephemeral session memory.
type SessionStore interface {
	// Remember stores an issue in session memory.
	Remember(issue Issue) error

	// List returns all issues in the current session.
	List() ([]Issue, error)

	// Forget removes an issue by title.
	Forget(title string) error

	// Detect searches for matching issues across session and repo.
	Detect(query string) ([]Issue, error)

	// Promote moves a session issue to repo lessons.
	// If removeFromSession is true, the issue is removed from session after promotion.
	Promote(title string, lessonStore LessonStore, removeFromSession bool) error

	// Count returns the current number of issues.
	Count() (int, error)
}

// FileSessionStore implements SessionStore using file-based storage.
type FileSessionStore struct {
	sessionID string
	repoKey   string
	path      string
}

// NewFileSessionStore creates a new FileSessionStore.
func NewFileSessionStore(worktreePath, sessionID string) *FileSessionStore {
	repoKey := ComputeRepoKey(worktreePath)
	path := SessionStoragePath(repoKey, sessionID)

	return &FileSessionStore{
		sessionID: sessionID,
		repoKey:   repoKey,
		path:      path,
	}
}

// SessionStoragePath returns the path for session memory.
// Format: ~/.local/state/kdo/operational-memory/<repoKey>/<sessionID>.json
func SessionStoragePath(repoKey, sessionID string) string {
	stateDir := os.Getenv("XDG_STATE_HOME")
	if stateDir == "" {
		home, _ := os.UserHomeDir()
		stateDir = filepath.Join(home, ".local", "state")
	}

	return filepath.Join(stateDir, "kdo", "operational-memory", repoKey, sessionID+".json")
}

// ComputeRepoKey generates a unique key for the repository.
// Uses first 16 characters of SHA256 hash of worktree path.
func ComputeRepoKey(worktreePath string) string {
	hash := sha256.Sum256([]byte(worktreePath))
	return hex.EncodeToString(hash[:])[:16]
}

// Remember stores an issue in session memory.
// If an issue with the same title exists, it updates the existing issue.
// Returns ErrCapacity if the session has reached MaxSessionIssues.
func (s *FileSessionStore) Remember(issue Issue) error {
	if err := issue.Validate(); err != nil {
		return err
	}

	data, err := s.load()
	if err != nil {
		return fmt.Errorf("loading session data: %w", err)
	}

	now := time.Now()
	existingIdx := s.findIssueIndex(data.Issues, issue.Title)

	if existingIdx >= 0 {
		return s.updateExistingIssue(data, existingIdx, issue, now)
	}

	return s.addNewIssue(data, issue, now)
}

// updateExistingIssue updates an existing issue in the session.
func (s *FileSessionStore) updateExistingIssue(data *SessionData, idx int, issue Issue, now time.Time) error {
	issue.CreatedAt = data.Issues[idx].CreatedAt
	issue.UpdatedAt = now
	data.Issues[idx] = issue
	data.UpdatedAt = now

	return s.save(data)
}

// addNewIssue adds a new issue to the session.
func (s *FileSessionStore) addNewIssue(data *SessionData, issue Issue, now time.Time) error {
	if len(data.Issues) >= MaxSessionIssues {
		return &ErrCapacity{
			Store:   "session memory",
			Current: len(data.Issues),
			Maximum: MaxSessionIssues,
		}
	}

	issue.CreatedAt = now
	issue.UpdatedAt = now
	data.Issues = append(data.Issues, issue)
	data.UpdatedAt = now

	return s.save(data)
}

// findIssueIndex returns the index of an issue with the given title, or -1 if not found.
func (s *FileSessionStore) findIssueIndex(issues []Issue, title string) int {
	for idx := range issues {
		if issues[idx].Title == title {
			return idx
		}
	}

	return -1
}

// List returns all issues in the current session.
func (s *FileSessionStore) List() ([]Issue, error) {
	data, err := s.load()
	if err != nil {
		return nil, fmt.Errorf("loading session data: %w", err)
	}

	// Return a copy to prevent external modification
	issues := make([]Issue, len(data.Issues))
	copy(issues, data.Issues)

	return issues, nil
}

// Forget removes an issue by title.
// Returns ErrNotFound if no issue with the given title exists.
func (s *FileSessionStore) Forget(title string) error {
	data, err := s.load()
	if err != nil {
		return fmt.Errorf("loading session data: %w", err)
	}

	idx := s.findIssueIndex(data.Issues, title)
	if idx < 0 {
		return &ErrNotFound{Title: title}
	}

	data.Issues = append(data.Issues[:idx], data.Issues[idx+1:]...)
	data.UpdatedAt = time.Now()

	return s.save(data)
}

// Detect searches for matching issues across session and repo.
// Note: This is a placeholder implementation. Full implementation in task 7.
func (s *FileSessionStore) Detect(_ string) ([]Issue, error) {
	// Placeholder - will be implemented in task 7
	return nil, nil
}

// Promote moves a session issue to repo lessons.
// If removeFromSession is true, the issue is removed from session after promotion.
// Returns ErrNotFound if no issue with the given title exists.
func (s *FileSessionStore) Promote(title string, lessonStore LessonStore, removeFromSession bool) error {
	issue, err := s.findIssueByTitle(title)
	if err != nil {
		return err
	}

	lesson := s.issueToLesson(issue)

	if err := lessonStore.Add(lesson); err != nil {
		return fmt.Errorf("adding lesson to repo: %w", err)
	}

	if removeFromSession {
		if err := s.Forget(title); err != nil {
			return fmt.Errorf("removing issue from session: %w", err)
		}
	}

	return nil
}

// findIssueByTitle finds an issue by title in the session.
// Returns ErrNotFound if no issue with the given title exists.
func (s *FileSessionStore) findIssueByTitle(title string) (*Issue, error) {
	data, err := s.load()
	if err != nil {
		return nil, fmt.Errorf("loading session data: %w", err)
	}

	idx := s.findIssueIndex(data.Issues, title)
	if idx < 0 {
		return nil, &ErrNotFound{Title: title}
	}

	return &data.Issues[idx], nil
}

// issueToLesson converts an Issue to a Lesson.
// Maps FixSteps to Fix and drops Commands and timestamps.
func (s *FileSessionStore) issueToLesson(issue *Issue) Lesson {
	// Copy fix steps to avoid sharing underlying array
	fix := make([]string, len(issue.FixSteps))
	copy(fix, issue.FixSteps)

	// Copy files to avoid sharing underlying array
	files := make([]string, len(issue.Files))
	copy(files, issue.Files)

	return Lesson{
		Title:     issue.Title,
		Symptom:   issue.Symptom,
		RootCause: issue.RootCause,
		Fix:       fix,
		Files:     files,
	}
}

// Count returns the current number of issues.
func (s *FileSessionStore) Count() (int, error) {
	data, err := s.load()
	if err != nil {
		return 0, fmt.Errorf("loading session data: %w", err)
	}

	return len(data.Issues), nil
}

// load reads the session data from disk.
// Returns an empty SessionData if the file doesn't exist.
func (s *FileSessionStore) load() (*SessionData, error) {
	content, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return s.newSessionData(), nil
		}

		return nil, fmt.Errorf("reading session file: %w", err)
	}

	var data SessionData
	if err := json.Unmarshal(content, &data); err != nil {
		return nil, &ErrParse{
			Source:  "session JSON",
			Message: err.Error(),
		}
	}

	return &data, nil
}

// newSessionData creates a new empty SessionData.
func (s *FileSessionStore) newSessionData() *SessionData {
	now := time.Now()

	return &SessionData{
		SessionID: s.sessionID,
		RepoKey:   s.repoKey,
		CreatedAt: now,
		UpdatedAt: now,
		Issues:    []Issue{},
	}
}

// save writes the session data to disk atomically.
func (s *FileSessionStore) save(data *SessionData) error {
	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling session data: %w", err)
	}

	if err := s.ensureDir(); err != nil {
		return err
	}

	return atomicWrite(s.path, content, 0o600)
}

// ensureDir creates the directory for the session file if it doesn't exist.
func (s *FileSessionStore) ensureDir() error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating session directory: %w", err)
	}

	return nil
}

// atomicWrite writes data to a file atomically using a temp file and rename.
func atomicWrite(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)

	tmp, createErr := os.CreateTemp(dir, ".tmp-*")
	if createErr != nil {
		return fmt.Errorf("creating temp file: %w", createErr)
	}

	tmpPath := tmp.Name()
	success := false

	defer func() {
		if !success {
			_ = os.Remove(tmpPath)
		}
	}()

	if writeErr := writeAndSync(tmp, data); writeErr != nil {
		return writeErr
	}

	if chmodErr := os.Chmod(tmpPath, perm); chmodErr != nil {
		return fmt.Errorf("setting file permissions: %w", chmodErr)
	}

	if renameErr := os.Rename(tmpPath, path); renameErr != nil {
		return fmt.Errorf("renaming temp file: %w", renameErr)
	}

	success = true

	return nil
}

// writeAndSync writes data to a file and syncs it to disk.
func writeAndSync(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("writing temp file: %w", err)
	}

	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("syncing temp file: %w", err)
	}

	if err := f.Close(); err != nil {
		return fmt.Errorf("closing temp file: %w", err)
	}

	return nil
}

// Path returns the storage path for this session store.
// Useful for testing and debugging.
func (s *FileSessionStore) Path() string {
	return s.path
}

// SessionID returns the session ID for this store.
func (s *FileSessionStore) SessionID() string {
	return s.sessionID
}

// RepoKey returns the repo key for this store.
func (s *FileSessionStore) RepoKey() string {
	return s.repoKey
}
