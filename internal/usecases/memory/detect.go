// Package memory provides use cases for operational memory management.
package memory

import (
	"context"
	"sort"
	"strings"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// DetectInput contains the input for the Detect use case.
type DetectInput struct {
	Query string
}

// DetectOutput contains the output from the Detect use case.
type DetectOutput struct {
	Results []DetectResult
}

// DetectResult represents a search result with source information.
type DetectResult struct {
	Title     string
	Symptom   string
	RootCause string
	Fix       []string
	Files     []string
	Commands  []string
	Source    string  // "session" or "repo"
	Score     float64 // Relevance score (higher is more relevant)
}

// DetectUseCase searches for matching issues across session and repo.
type DetectUseCase struct {
	sessionStorage ports.SessionStorage
	lessonStorage  ports.LessonStorage
}

// NewDetectUseCase creates a new DetectUseCase.
// Both storages can be nil if only one layer should be searched.
func NewDetectUseCase(session ports.SessionStorage, lesson ports.LessonStorage) *DetectUseCase {
	return &DetectUseCase{
		sessionStorage: session,
		lessonStorage:  lesson,
	}
}

// Execute searches for matching issues in both session and repo.
// Returns results ranked by relevance score (highest first).
func (uc *DetectUseCase) Execute(_ context.Context, input DetectInput) (*DetectOutput, error) {
	if input.Query == "" {
		return &DetectOutput{Results: nil}, nil
	}

	var results []DetectResult

	sessionResults, err := uc.searchSession(input.Query)
	if err != nil {
		return nil, err
	}
	results = append(results, sessionResults...)

	repoResults, err := uc.searchRepo(input.Query)
	if err != nil {
		return nil, err
	}
	results = append(results, repoResults...)

	uc.sortByRelevance(results)

	return &DetectOutput{Results: results}, nil
}

// searchSession searches session memory for matching issues.
func (uc *DetectUseCase) searchSession(query string) ([]DetectResult, error) {
	if uc.sessionStorage == nil {
		return nil, nil
	}

	session, err := uc.sessionStorage.Load()
	if err != nil {
		return nil, err
	}

	queryLower := strings.ToLower(query)
	var results []DetectResult

	for idx := range session.Issues {
		score := uc.scoreIssue(&session.Issues[idx], queryLower)
		if score > 0 {
			results = append(results, uc.issueToResult(&session.Issues[idx], score))
		}
	}

	return results, nil
}

// searchRepo searches repo lessons for matching lessons.
func (uc *DetectUseCase) searchRepo(query string) ([]DetectResult, error) {
	if uc.lessonStorage == nil {
		return nil, nil
	}

	lessons, err := uc.lessonStorage.List()
	if err != nil {
		return nil, err
	}

	queryLower := strings.ToLower(query)
	var results []DetectResult

	for idx := range lessons {
		score := uc.scoreLesson(&lessons[idx], queryLower)
		if score > 0 {
			results = append(results, uc.lessonToResult(&lessons[idx], score))
		}
	}

	return results, nil
}

// scoreIssue calculates a relevance score for an issue.
// Scoring weights: title (3.0), symptom (2.0), files (1.5), commands (1.0).
func (uc *DetectUseCase) scoreIssue(issue *entities.Issue, queryLower string) float64 {
	var score float64
	score += uc.scoreField(issue.Title, queryLower, 3.0)
	score += uc.scoreField(issue.Symptom, queryLower, 2.0)
	score += uc.scoreSlice(issue.Files, queryLower, 1.5)
	score += uc.scoreSlice(issue.Commands, queryLower, 1.0)
	return score
}

// scoreLesson calculates a relevance score for a lesson.
// Scoring weights: title (3.0), symptom (2.0), rootCause (1.5), fix (1.0), files (1.5).
func (uc *DetectUseCase) scoreLesson(lesson *entities.Lesson, queryLower string) float64 {
	var score float64
	score += uc.scoreField(lesson.Title, queryLower, 3.0)
	score += uc.scoreField(lesson.Symptom, queryLower, 2.0)
	score += uc.scoreField(lesson.RootCause, queryLower, 1.5)
	score += uc.scoreSlice(lesson.Fix, queryLower, 1.0)
	score += uc.scoreSlice(lesson.Files, queryLower, 1.5)
	return score
}

// scoreField scores a single field against the query.
func (uc *DetectUseCase) scoreField(field, queryLower string, weight float64) float64 {
	if strings.Contains(strings.ToLower(field), queryLower) {
		return weight
	}
	return 0
}

// scoreSlice scores a slice of strings against the query.
func (uc *DetectUseCase) scoreSlice(items []string, queryLower string, weight float64) float64 {
	var score float64
	for _, item := range items {
		if strings.Contains(strings.ToLower(item), queryLower) {
			score += weight
		}
	}
	return score
}

// issueToResult converts an Issue to a DetectResult.
func (uc *DetectUseCase) issueToResult(issue *entities.Issue, score float64) DetectResult {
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
func (uc *DetectUseCase) lessonToResult(lesson *entities.Lesson, score float64) DetectResult {
	return DetectResult{
		Title:     lesson.Title,
		Symptom:   lesson.Symptom,
		RootCause: lesson.RootCause,
		Fix:       copySlice(lesson.Fix),
		Files:     copySlice(lesson.Files),
		Commands:  nil,
		Source:    "repo",
		Score:     score,
	}
}

// sortByRelevance sorts results by score in descending order.
func (uc *DetectUseCase) sortByRelevance(results []DetectResult) {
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
