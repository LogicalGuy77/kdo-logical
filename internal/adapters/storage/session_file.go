// Package storage provides file-based storage adapters for the lesson and session ports.
package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// sessionData represents the JSON structure for session memory storage.
// This is an internal type used for serialization only.
type sessionData struct {
	SessionID string      `json:"sessionID"`
	RepoKey   string      `json:"repoKey"`
	CreatedAt time.Time   `json:"createdAt"`
	UpdatedAt time.Time   `json:"updatedAt"`
	Issues    []issueData `json:"issues"`
}

// issueData represents the JSON structure for an issue.
type issueData struct {
	Title     string    `json:"title"`
	Symptom   string    `json:"symptom"`
	RootCause string    `json:"rootCause"`
	FixSteps  []string  `json:"fixSteps"`
	Files     []string  `json:"files"`
	Commands  []string  `json:"commands"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// FileSessionStorage implements ports.SessionStorage using file-based storage.
// Sessions are stored in JSON format at ~/.local/state/kdo/operational-memory/<repoKey>/<sessionID>.json.
type FileSessionStorage struct {
	sessionID string
	repoKey   string
	path      string
}

// NewFileSessionStorage creates a new FileSessionStorage.
// The worktreePath is used to compute a unique repo key.
// The sessionID identifies the specific session.
func NewFileSessionStorage(worktreePath, sessionID string) *FileSessionStorage {
	repoKey := ComputeRepoKey(worktreePath)
	path := SessionStoragePath(repoKey, sessionID)

	return &FileSessionStorage{
		sessionID: sessionID,
		repoKey:   repoKey,
		path:      path,
	}
}

// SessionStoragePath returns the path for session memory storage.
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

// Load retrieves the session data from storage.
// Returns a new empty session if no session exists.
// Returns an error if the storage operation fails.
func (s *FileSessionStorage) Load() (*entities.Session, error) {
	data, err := s.loadData()
	if err != nil {
		return nil, fmt.Errorf("loading session data: %w", err)
	}

	return s.toEntity(data), nil
}

// Save persists the session data to storage.
// Creates the storage directory if it does not exist.
// Overwrites any existing session data.
// Returns an error if the storage operation fails.
func (s *FileSessionStorage) Save(session *entities.Session) error {
	data := s.toData(session)

	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling session data: %w", err)
	}

	if err := s.ensureDir(); err != nil {
		return err
	}

	return atomicWrite(s.path, content, 0o600)
}

// Path returns the storage path for this session store.
func (s *FileSessionStorage) Path() string {
	return s.path
}

// SessionID returns the session ID for this store.
func (s *FileSessionStorage) SessionID() string {
	return s.sessionID
}

// RepoKey returns the repo key for this store.
func (s *FileSessionStorage) RepoKey() string {
	return s.repoKey
}

// loadData reads the session data from disk.
// Returns a new empty sessionData if the file doesn't exist.
func (s *FileSessionStorage) loadData() (*sessionData, error) {
	content, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return s.newSessionData(), nil
		}

		return nil, fmt.Errorf("reading session file: %w", err)
	}

	var data sessionData
	if err := json.Unmarshal(content, &data); err != nil {
		return nil, &ParseError{
			Source:  "session JSON",
			Message: err.Error(),
		}
	}

	return &data, nil
}

// newSessionData creates a new empty sessionData.
func (s *FileSessionStorage) newSessionData() *sessionData {
	now := time.Now()

	return &sessionData{
		SessionID: s.sessionID,
		RepoKey:   s.repoKey,
		CreatedAt: now,
		UpdatedAt: now,
		Issues:    []issueData{},
	}
}

// toEntity converts sessionData to a domain Session entity.
func (s *FileSessionStorage) toEntity(data *sessionData) *entities.Session {
	issues := make([]entities.Issue, len(data.Issues))
	for i := range data.Issues {
		issues[i] = s.issueToEntity(&data.Issues[i])
	}

	return &entities.Session{
		ID:        data.SessionID,
		RepoKey:   data.RepoKey,
		Issues:    issues,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
	}
}

// issueToEntity converts issueData to a domain Issue entity.
func (s *FileSessionStorage) issueToEntity(data *issueData) entities.Issue {
	return entities.Issue{
		Title:     data.Title,
		Symptom:   data.Symptom,
		RootCause: data.RootCause,
		FixSteps:  copyStrings(data.FixSteps),
		Files:     copyStrings(data.Files),
		Commands:  copyStrings(data.Commands),
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
	}
}

// toData converts a domain Session entity to sessionData.
func (s *FileSessionStorage) toData(session *entities.Session) *sessionData {
	issues := make([]issueData, len(session.Issues))
	for i := range session.Issues {
		issues[i] = s.issueToData(&session.Issues[i])
	}

	return &sessionData{
		SessionID: session.ID,
		RepoKey:   session.RepoKey,
		CreatedAt: session.CreatedAt,
		UpdatedAt: session.UpdatedAt,
		Issues:    issues,
	}
}

// issueToData converts a domain Issue entity to issueData.
func (s *FileSessionStorage) issueToData(issue *entities.Issue) issueData {
	return issueData{
		Title:     issue.Title,
		Symptom:   issue.Symptom,
		RootCause: issue.RootCause,
		FixSteps:  copyStrings(issue.FixSteps),
		Files:     copyStrings(issue.Files),
		Commands:  copyStrings(issue.Commands),
		CreatedAt: issue.CreatedAt,
		UpdatedAt: issue.UpdatedAt,
	}
}

// copyStrings creates a copy of a string slice.
func copyStrings(src []string) []string {
	if src == nil {
		return nil
	}

	dst := make([]string, len(src))
	copy(dst, src)

	return dst
}

// ensureDir creates the directory for the session file if it doesn't exist.
func (s *FileSessionStorage) ensureDir() error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating session directory: %w", err)
	}

	return nil
}

// Ensure interface compliance at compile time.
var _ ports.SessionStorage = (*FileSessionStorage)(nil)
