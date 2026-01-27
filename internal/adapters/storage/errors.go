// Package storage provides file-based storage adapters for the lesson and session ports.
package storage

import "github.com/actualyze-ai/kdo/internal/entities"

// DuplicateError is an alias for entities.DuplicateError for backward compatibility.
type DuplicateError = entities.DuplicateError

// ParseError is an alias for entities.ParseError for backward compatibility.
type ParseError = entities.ParseError
