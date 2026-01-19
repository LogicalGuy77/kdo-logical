// Package memory provides operational memory storage for AI agents.
package memory

import (
	"sort"
	"strings"
)

// DetectResult represents a search result with source information.
// Results can come from either session memory (Issues) or repo lessons (Lessons).
type DetectResult struct {
	Title     string
	Symptom   string
	RootCause string
	Fix       []string
	Files     []string
	Commands  []string // Only populated for session issues
	Source    string   // "session" or "repo"
	Score     float64  // Relevance score (higher is more relevant)
}

// Detector searches for matching issues across session and repo.
// It provides unified search across both storage layers with relevance ranking.
type Detector struct {
	sessionStore *FileSessionStore
	lessonStore  *FileLessonStore
}

// NewDetector creates a new Detector.
// Both stores can be nil if only one layer should be searched.
func NewDetector(sessionStore *FileSessionStore, lessonStore *FileLessonStore) *Detector {
	return &Detector{
		sessionStore: sessionStore,
		lessonStore:  lessonStore,
	}
}

// Detect searches for matching issues in both session and repo.
// Returns results ranked by relevance score (highest first).
// Matching is case-insensitive against title, symptom, files, commands (for issues),
// and rootCause, fix steps (for lessons).
func (d *Detector) Detect(query string) ([]DetectResult, error) {
	if query == "" {
		return nil, nil
	}

	var results []DetectResult

	sessionResults, err := d.searchSession(query)
	if err != nil {
		return nil, err
	}

	results = append(results, sessionResults...)

	repoResults, err := d.searchRepo(query)
	if err != nil {
		return nil, err
	}

	results = append(results, repoResults...)

	d.sortByRelevance(results)

	return results, nil
}

// searchSession searches session memory for matching issues.
func (d *Detector) searchSession(query string) ([]DetectResult, error) {
	if d.sessionStore == nil {
		return nil, nil
	}

	issues, err := d.sessionStore.List()
	if err != nil {
		return nil, err
	}

	queryLower := strings.ToLower(query)
	var results []DetectResult

	for idx := range issues {
		score := d.scoreIssue(&issues[idx], queryLower)
		if score > 0 {
			results = append(results, d.issueToResult(&issues[idx], score))
		}
	}

	return results, nil
}

// searchRepo searches repo lessons for matching lessons.
func (d *Detector) searchRepo(query string) ([]DetectResult, error) {
	if d.lessonStore == nil {
		return nil, nil
	}

	lessons, err := d.lessonStore.List()
	if err != nil {
		return nil, err
	}

	queryLower := strings.ToLower(query)
	var results []DetectResult

	for idx := range lessons {
		score := d.scoreLesson(&lessons[idx], queryLower)
		if score > 0 {
			results = append(results, d.lessonToResult(&lessons[idx], score))
		}
	}

	return results, nil
}

// scoreIssue calculates a relevance score for an issue.
// Higher scores indicate better matches.
// Scoring weights: title (3.0), symptom (2.0), files (1.5), commands (1.0).
func (d *Detector) scoreIssue(issue *Issue, queryLower string) float64 {
	var score float64

	score += d.scoreField(issue.Title, queryLower, 3.0)
	score += d.scoreField(issue.Symptom, queryLower, 2.0)
	score += d.scoreSlice(issue.Files, queryLower, 1.5)
	score += d.scoreSlice(issue.Commands, queryLower, 1.0)

	return score
}

// scoreLesson calculates a relevance score for a lesson.
// Higher scores indicate better matches.
// Scoring weights: title (3.0), symptom (2.0), rootCause (1.5), fix (1.0), files (1.5).
func (d *Detector) scoreLesson(lesson *Lesson, queryLower string) float64 {
	var score float64

	score += d.scoreField(lesson.Title, queryLower, 3.0)
	score += d.scoreField(lesson.Symptom, queryLower, 2.0)
	score += d.scoreField(lesson.RootCause, queryLower, 1.5)
	score += d.scoreSlice(lesson.Fix, queryLower, 1.0)
	score += d.scoreSlice(lesson.Files, queryLower, 1.5)

	return score
}

// scoreField scores a single field against the query.
// Returns weight if the field contains the query, 0 otherwise.
func (d *Detector) scoreField(field, queryLower string, weight float64) float64 {
	if strings.Contains(strings.ToLower(field), queryLower) {
		return weight
	}

	return 0
}

// scoreSlice scores a slice of strings against the query.
// Returns weight for each item that contains the query.
func (d *Detector) scoreSlice(items []string, queryLower string, weight float64) float64 {
	var score float64

	for _, item := range items {
		if strings.Contains(strings.ToLower(item), queryLower) {
			score += weight
		}
	}

	return score
}

// issueToResult converts an Issue to a DetectResult.
func (d *Detector) issueToResult(issue *Issue, score float64) DetectResult {
	return DetectResult{
		Title:     issue.Title,
		Symptom:   issue.Symptom,
		RootCause: issue.RootCause,
		Fix:       copySlice(issue.FixSteps),
		Files:     copySlice(issue.Files),
		Commands:  copySlice(issue.Commands),
		Source:    "session",
		Score:     score,
	}
}

// lessonToResult converts a Lesson to a DetectResult.
func (d *Detector) lessonToResult(lesson *Lesson, score float64) DetectResult {
	return DetectResult{
		Title:     lesson.Title,
		Symptom:   lesson.Symptom,
		RootCause: lesson.RootCause,
		Fix:       copySlice(lesson.Fix),
		Files:     copySlice(lesson.Files),
		Commands:  nil, // Lessons don't have commands
		Source:    "repo",
		Score:     score,
	}
}

// sortByRelevance sorts results by score in descending order.
func (d *Detector) sortByRelevance(results []DetectResult) {
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
}

// copySlice creates a copy of a string slice.
func copySlice(s []string) []string {
	if s == nil {
		return nil
	}

	result := make([]string, len(s))
	copy(result, s)

	return result
}
