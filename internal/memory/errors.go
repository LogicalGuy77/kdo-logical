// Package memory provides operational memory storage for AI agents.
package memory

import "fmt"

// ErrValidation indicates a field validation failure.
type ErrValidation struct {
	Field   string
	Message string
}

func (e *ErrValidation) Error() string {
	return fmt.Sprintf("validation error: %s: %s", e.Field, e.Message)
}

// ErrCapacity indicates a storage limit has been reached.
type ErrCapacity struct {
	Store   string
	Current int
	Maximum int
}

func (e *ErrCapacity) Error() string {
	return fmt.Sprintf("%s capacity reached: %d/%d", e.Store, e.Current, e.Maximum)
}

// ErrDuplicate indicates a duplicate entry.
type ErrDuplicate struct {
	Title string
}

func (e *ErrDuplicate) Error() string {
	return fmt.Sprintf("lesson with title %q already exists", e.Title)
}

// ErrNotFound indicates an entry was not found.
type ErrNotFound struct {
	Title string
}

func (e *ErrNotFound) Error() string {
	return fmt.Sprintf("issue or lesson with title %q not found", e.Title)
}

// ErrParse indicates a parsing failure.
type ErrParse struct {
	Source  string
	Message string
}

func (e *ErrParse) Error() string {
	return fmt.Sprintf("parse error in %s: %s", e.Source, e.Message)
}
