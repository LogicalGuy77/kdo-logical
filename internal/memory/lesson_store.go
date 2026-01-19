// Package memory provides operational memory storage for AI agents.
package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RepoLessonsPath returns the path for repo lessons.
// Format: .kdo/lessons-learned.md (relative to repo root)
func RepoLessonsPath() string {
	return ".kdo/lessons-learned.md"
}

// FileLessonStore implements LessonStore using file-based storage.
// Lessons are stored in .kdo/lessons-learned.md in Markdown format.
type FileLessonStore struct {
	path string
}

// NewFileLessonStore creates a new FileLessonStore.
// The path should be the absolute path to the lessons-learned.md file.
func NewFileLessonStore(repoRoot string) *FileLessonStore {
	return &FileLessonStore{
		path: filepath.Join(repoRoot, RepoLessonsPath()),
	}
}

// Add creates a new lesson in the repo.
// Returns ErrDuplicate if a lesson with the same title already exists.
// Returns ErrCapacity if the repo has reached MaxRepoLessons.
// Returns ErrValidation if adding the lesson would exceed MaxLessonsFileSize.
func (s *FileLessonStore) Add(lesson Lesson) error {
	if err := lesson.Validate(); err != nil {
		return err
	}

	lessons, err := s.load()
	if err != nil {
		return fmt.Errorf("loading lessons: %w", err)
	}

	if err := s.checkDuplicate(lessons, lesson.Title); err != nil {
		return err
	}

	if err := s.checkCapacity(lessons); err != nil {
		return err
	}

	lessons = append(lessons, lesson)

	if err := s.checkFileSize(lessons); err != nil {
		return err
	}

	return s.save(lessons)
}

// checkDuplicate returns an error if a lesson with the given title exists.
func (s *FileLessonStore) checkDuplicate(lessons []Lesson, title string) error {
	for idx := range lessons {
		if lessons[idx].Title == title {
			return &ErrDuplicate{Title: title}
		}
	}

	return nil
}

// checkCapacity returns an error if the lesson count has reached the maximum.
func (s *FileLessonStore) checkCapacity(lessons []Lesson) error {
	if len(lessons) >= MaxRepoLessons {
		return &ErrCapacity{
			Store:   "repo lessons",
			Current: len(lessons),
			Maximum: MaxRepoLessons,
		}
	}

	return nil
}

// checkFileSize returns an error if the formatted lessons would exceed the size limit.
func (s *FileLessonStore) checkFileSize(lessons []Lesson) error {
	content := FormatLessonsFile(lessons)
	if len(content) > MaxLessonsFileSize {
		return &ErrValidation{
			Field:   "file size",
			Message: fmt.Sprintf("would exceed maximum of %d bytes (current: %d)", MaxLessonsFileSize, len(content)),
		}
	}

	return nil
}

// List returns all lessons from the repo.
func (s *FileLessonStore) List() ([]Lesson, error) {
	lessons, err := s.load()
	if err != nil {
		return nil, fmt.Errorf("loading lessons: %w", err)
	}

	// Return a copy to prevent external modification
	result := make([]Lesson, len(lessons))
	copy(result, lessons)

	return result, nil
}

// Remove deletes a lesson by title.
// Returns ErrNotFound if no lesson with the given title exists.
func (s *FileLessonStore) Remove(title string) error {
	lessons, err := s.load()
	if err != nil {
		return fmt.Errorf("loading lessons: %w", err)
	}

	idx := s.findLessonIndex(lessons, title)
	if idx < 0 {
		return &ErrNotFound{Title: title}
	}

	lessons = append(lessons[:idx], lessons[idx+1:]...)

	return s.save(lessons)
}

// findLessonIndex returns the index of a lesson with the given title, or -1 if not found.
func (s *FileLessonStore) findLessonIndex(lessons []Lesson, title string) int {
	for idx := range lessons {
		if lessons[idx].Title == title {
			return idx
		}
	}

	return -1
}

// Check validates the lessons file and returns stats.
func (s *FileLessonStore) Check() (Stats, error) {
	lessons, err := s.load()
	if err != nil {
		return Stats{}, fmt.Errorf("loading lessons: %w", err)
	}

	content := FormatLessonsFile(lessons)
	totalSize := len(content)

	return Stats{
		Count:          len(lessons),
		TotalSize:      totalSize,
		RemainingSlots: MaxRepoLessons - len(lessons),
		RemainingBytes: MaxLessonsFileSize - totalSize,
	}, nil
}

// Find searches lessons by query.
// Searches in title, symptom, rootCause, fix steps, and files.
// Returns all lessons that contain the query string (case-insensitive).
func (s *FileLessonStore) Find(query string) ([]Lesson, error) {
	lessons, err := s.load()
	if err != nil {
		return nil, fmt.Errorf("loading lessons: %w", err)
	}

	if query == "" {
		return lessons, nil
	}

	queryLower := strings.ToLower(query)
	var matches []Lesson

	for idx := range lessons {
		if s.lessonMatches(&lessons[idx], queryLower) {
			matches = append(matches, lessons[idx])
		}
	}

	return matches, nil
}

// lessonMatches checks if a lesson matches the query string.
func (s *FileLessonStore) lessonMatches(lesson *Lesson, queryLower string) bool {
	if strings.Contains(strings.ToLower(lesson.Title), queryLower) {
		return true
	}

	if strings.Contains(strings.ToLower(lesson.Symptom), queryLower) {
		return true
	}

	if strings.Contains(strings.ToLower(lesson.RootCause), queryLower) {
		return true
	}

	for _, step := range lesson.Fix {
		if strings.Contains(strings.ToLower(step), queryLower) {
			return true
		}
	}

	for _, file := range lesson.Files {
		if strings.Contains(strings.ToLower(file), queryLower) {
			return true
		}
	}

	return false
}

// load reads the lessons from disk.
// Returns an empty slice if the file doesn't exist.
func (s *FileLessonStore) load() ([]Lesson, error) {
	content, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("reading lessons file: %w", err)
	}

	lessons, err := ParseLessonsFile(string(content))
	if err != nil {
		return nil, err
	}

	return lessons, nil
}

// save writes the lessons to disk atomically.
func (s *FileLessonStore) save(lessons []Lesson) error {
	content := FormatLessonsFile(lessons)

	if err := s.ensureDir(); err != nil {
		return err
	}

	return atomicWrite(s.path, []byte(content), 0o644)
}

// ensureDir creates the directory for the lessons file if it doesn't exist.
func (s *FileLessonStore) ensureDir() error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating lessons directory: %w", err)
	}

	return nil
}

// Path returns the storage path for this lesson store.
// Useful for testing and debugging.
func (s *FileLessonStore) Path() string {
	return s.path
}
