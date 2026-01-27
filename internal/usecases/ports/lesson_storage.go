// Package ports defines interfaces for external dependencies.
// Port interfaces use only domain types from the entities package,
// ensuring the use cases layer remains independent of infrastructure concerns.
package ports

import "github.com/actualyze-ai/kdo/internal/entities"

// LessonStorage defines operations for persistent lesson storage.
// This port abstracts the underlying storage mechanism (file system, database, etc.)
// from the use cases layer, enabling lessons to be stored and retrieved
// without coupling to specific storage implementations.
//
// Lessons are version-controlled knowledge records shared with the team
// via the .kdo/lessons-learned.md file.
type LessonStorage interface {
	// Add creates a new lesson in storage.
	// Returns an error if a lesson with the same title already exists,
	// if storage capacity is exceeded, or if the storage operation fails.
	Add(lesson entities.Lesson) error

	// List returns all lessons from storage.
	// Returns an empty slice if no lessons exist.
	// Returns an error if the storage operation fails.
	List() ([]entities.Lesson, error)

	// Remove deletes a lesson by title.
	// Returns a NotFoundError if no lesson with the given title exists.
	// Returns an error if the storage operation fails.
	Remove(title string) error

	// Find searches lessons by query string.
	// The query is matched against lesson titles, symptoms, and root causes.
	// Returns an empty slice if no lessons match the query.
	// Returns an error if the storage operation fails.
	Find(query string) ([]entities.Lesson, error)

	// Stats returns storage statistics.
	// Returns an error if the storage operation fails.
	Stats() (StorageStats, error)
}

// StorageStats contains statistics about the lesson storage.
// This struct is defined in the ports package because it represents
// storage-specific metadata rather than a domain concept.
type StorageStats struct {
	// LessonCount is the current number of lessons in storage.
	LessonCount int

	// MaxLessons is the maximum number of lessons allowed in storage.
	MaxLessons int

	// TotalWordCount is the approximate total word count across all lessons.
	TotalWordCount int

	// FileSizeBytes is the current size of the storage file in bytes.
	// This is 0 for non-file-based storage implementations.
	FileSizeBytes int64

	// MaxFileSizeBytes is the maximum allowed file size in bytes.
	// This is 0 for non-file-based storage implementations.
	MaxFileSizeBytes int64
}

// IsFull returns true if the storage has reached its maximum lesson capacity.
func (s StorageStats) IsFull() bool {
	return s.LessonCount >= s.MaxLessons
}

// RemainingCapacity returns the number of additional lessons that can be stored.
func (s StorageStats) RemainingCapacity() int {
	remaining := s.MaxLessons - s.LessonCount
	if remaining < 0 {
		return 0
	}

	return remaining
}

// UsagePercent returns the storage usage as a percentage (0-100).
func (s StorageStats) UsagePercent() int {
	if s.MaxLessons == 0 {
		return 0
	}

	percent := (s.LessonCount * 100) / s.MaxLessons
	if percent > 100 {
		return 100
	}

	return percent
}
