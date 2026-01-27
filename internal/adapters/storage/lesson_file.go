// Package storage provides file-based storage adapters for the lesson and session ports.
// This package handles all file I/O operations and format conversions.
package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// RepoLessonsPath returns the relative path for repo lessons.
const RepoLessonsPath = ".kdo/lessons-learned.md"

// FileLessonStorage implements ports.LessonStorage using file-based storage.
// Lessons are stored in .kdo/lessons-learned.md in Markdown format.
type FileLessonStorage struct {
	path string
}

// NewFileLessonStorage creates a new FileLessonStorage.
// The repoRoot should be the absolute path to the repository root.
func NewFileLessonStorage(repoRoot string) *FileLessonStorage {
	return &FileLessonStorage{
		path: filepath.Join(repoRoot, RepoLessonsPath),
	}
}

// Add creates a new lesson in storage.
// Returns an error if a lesson with the same title already exists,
// if storage capacity is exceeded, or if the storage operation fails.
func (s *FileLessonStorage) Add(lesson entities.Lesson) error {
	if err := lesson.Validate(); err != nil {
		return fmt.Errorf("validating lesson: %w", err)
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

// List returns all lessons from storage.
// Returns an empty slice if no lessons exist.
func (s *FileLessonStorage) List() ([]entities.Lesson, error) {
	lessons, err := s.load()
	if err != nil {
		return nil, fmt.Errorf("loading lessons: %w", err)
	}

	result := make([]entities.Lesson, len(lessons))
	copy(result, lessons)

	return result, nil
}

// Remove deletes a lesson by title.
// Returns a NotFoundError if no lesson with the given title exists.
func (s *FileLessonStorage) Remove(title string) error {
	lessons, err := s.load()
	if err != nil {
		return fmt.Errorf("loading lessons: %w", err)
	}

	idx := s.findIndex(lessons, title)
	if idx < 0 {
		return &entities.NotFoundError{Title: title}
	}

	lessons = append(lessons[:idx], lessons[idx+1:]...)

	return s.save(lessons)
}

// Find searches lessons by query string.
// The query is matched against lesson titles, symptoms, and root causes.
func (s *FileLessonStorage) Find(query string) ([]entities.Lesson, error) {
	lessons, err := s.load()
	if err != nil {
		return nil, fmt.Errorf("loading lessons: %w", err)
	}

	if query == "" {
		return lessons, nil
	}

	return s.filterByQuery(lessons, strings.ToLower(query)), nil
}

// Stats returns storage statistics.
func (s *FileLessonStorage) Stats() (ports.StorageStats, error) {
	lessons, err := s.load()
	if err != nil {
		return ports.StorageStats{}, fmt.Errorf("loading lessons: %w", err)
	}

	content := FormatLessonsFile(lessons)
	totalWords := s.countTotalWords(lessons)

	return ports.StorageStats{
		LessonCount:      len(lessons),
		MaxLessons:       entities.MaxRepoLessons,
		TotalWordCount:   totalWords,
		FileSizeBytes:    int64(len(content)),
		MaxFileSizeBytes: entities.MaxLessonsFileSize,
	}, nil
}

// Path returns the storage path for this lesson store.
func (s *FileLessonStorage) Path() string {
	return s.path
}

// checkDuplicate returns an error if a lesson with the given title exists.
func (s *FileLessonStorage) checkDuplicate(lessons []entities.Lesson, title string) error {
	for idx := range lessons {
		if lessons[idx].Title == title {
			return &DuplicateError{Title: title}
		}
	}

	return nil
}

// checkCapacity returns an error if the lesson count has reached the maximum.
func (s *FileLessonStorage) checkCapacity(lessons []entities.Lesson) error {
	if len(lessons) >= entities.MaxRepoLessons {
		return &entities.CapacityError{
			Store:   "repo lessons",
			Current: len(lessons),
			Maximum: entities.MaxRepoLessons,
		}
	}

	return nil
}

// checkFileSize returns an error if the formatted lessons would exceed the size limit.
func (s *FileLessonStorage) checkFileSize(lessons []entities.Lesson) error {
	content := FormatLessonsFile(lessons)
	if len(content) > entities.MaxLessonsFileSize {
		return &entities.ValidationError{
			Field:   "file size",
			Message: fmt.Sprintf("would exceed maximum of %d bytes", entities.MaxLessonsFileSize),
		}
	}

	return nil
}

// findIndex returns the index of a lesson with the given title, or -1 if not found.
func (s *FileLessonStorage) findIndex(lessons []entities.Lesson, title string) int {
	for idx := range lessons {
		if lessons[idx].Title == title {
			return idx
		}
	}

	return -1
}

// filterByQuery returns lessons that match the query string.
func (s *FileLessonStorage) filterByQuery(lessons []entities.Lesson, queryLower string) []entities.Lesson {
	var matches []entities.Lesson

	for idx := range lessons {
		if s.lessonMatches(&lessons[idx], queryLower) {
			matches = append(matches, lessons[idx])
		}
	}

	return matches
}

// lessonMatches checks if a lesson matches the query string.
func (s *FileLessonStorage) lessonMatches(lesson *entities.Lesson, queryLower string) bool {
	if strings.Contains(strings.ToLower(lesson.Title), queryLower) {
		return true
	}

	if strings.Contains(strings.ToLower(lesson.Symptom), queryLower) {
		return true
	}

	if strings.Contains(strings.ToLower(lesson.RootCause), queryLower) {
		return true
	}

	return s.matchesFixOrFiles(lesson, queryLower)
}

// matchesFixOrFiles checks if fix steps or files match the query.
func (s *FileLessonStorage) matchesFixOrFiles(lesson *entities.Lesson, queryLower string) bool {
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

// countTotalWords counts the total words across all lessons.
func (s *FileLessonStorage) countTotalWords(lessons []entities.Lesson) int {
	total := 0
	for idx := range lessons {
		total += lessons[idx].WordCount()
	}

	return total
}

// load reads the lessons from disk.
// Returns an empty slice if the file doesn't exist.
func (s *FileLessonStorage) load() ([]entities.Lesson, error) {
	content, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("reading lessons file: %w", err)
	}

	return ParseLessonsFile(string(content))
}

// save writes the lessons to disk atomically.
func (s *FileLessonStorage) save(lessons []entities.Lesson) error {
	content := FormatLessonsFile(lessons)

	if err := s.ensureDir(); err != nil {
		return err
	}

	return atomicWrite(s.path, []byte(content), 0o644)
}

// ensureDir creates the directory for the lessons file if it doesn't exist.
func (s *FileLessonStorage) ensureDir() error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating lessons directory: %w", err)
	}

	return nil
}

// Ensure interface compliance at compile time.
var _ ports.LessonStorage = (*FileLessonStorage)(nil)
