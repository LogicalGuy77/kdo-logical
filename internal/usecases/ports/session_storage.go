// Package ports defines interfaces for external dependencies.
// Port interfaces use only domain types from the entities package,
// ensuring the use cases layer remains independent of infrastructure concerns.
package ports

import "github.com/actualyze-ai/kdo/internal/entities"

// SessionStorage defines operations for ephemeral session storage.
// This port abstracts the underlying storage mechanism (file system, database, etc.)
// from the use cases layer, enabling sessions to be stored and retrieved
// without coupling to specific storage implementations.
//
// Sessions are ephemeral containers for debugging issues that persist
// across AI agent context compactions. Unlike lessons, sessions are
// user-specific and stored in ~/.local/state/kdo/operational-memory/.
//
// Storage path format: ~/.local/state/kdo/operational-memory/<repoKey>/<sessionID>.json
type SessionStorage interface {
	// Load retrieves the session data from storage.
	// Returns a new empty session if no session exists.
	// Returns an error if the storage operation fails.
	Load() (*entities.Session, error)

	// Save persists the session data to storage.
	// Creates the storage directory if it does not exist.
	// Overwrites any existing session data.
	// Returns an error if the session validation fails or if the storage operation fails.
	Save(session *entities.Session) error
}
