//go:build property

// Package storage provides file-based storage adapters for the lesson and session ports.
// This file contains property-based tests for storage adapter round-trip operations.
package storage

import (
	"reflect"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"github.com/actualyze-ai/kdo/internal/entities"
)

// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
// For any valid Lesson entity, formatting to Markdown and parsing back produces an equivalent entity.
// For any valid Session entity, serializing to JSON and deserializing back produces an equivalent entity.
// Data integrity is preserved through storage operations.
//
// **Validates: Requirements 4.5, 4.6**

// TestLessonMarkdownRoundTripProperty tests that Lesson entities survive
// Markdown formatting and parsing without data loss.
func TestLessonMarkdownRoundTripProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Single lesson round-trip preserves Title
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("single lesson round-trip preserves Title", prop.ForAll(
		func(lesson entities.Lesson) bool {
			markdown := LessonToMarkdown(&lesson)
			parsed, err := parseLessonFromMarkdown(markdown)
			if err != nil {
				return false
			}

			return parsed.Title == lesson.Title
		},
		genValidLesson(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Single lesson round-trip preserves Symptom
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("single lesson round-trip preserves Symptom", prop.ForAll(
		func(lesson entities.Lesson) bool {
			markdown := LessonToMarkdown(&lesson)
			parsed, err := parseLessonFromMarkdown(markdown)
			if err != nil {
				return false
			}

			return parsed.Symptom == lesson.Symptom
		},
		genValidLesson(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Single lesson round-trip preserves RootCause
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("single lesson round-trip preserves RootCause", prop.ForAll(
		func(lesson entities.Lesson) bool {
			markdown := LessonToMarkdown(&lesson)
			parsed, err := parseLessonFromMarkdown(markdown)
			if err != nil {
				return false
			}

			return parsed.RootCause == lesson.RootCause
		},
		genValidLesson(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Single lesson round-trip preserves Fix steps count
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("single lesson round-trip preserves Fix steps count", prop.ForAll(
		func(lesson entities.Lesson) bool {
			markdown := LessonToMarkdown(&lesson)
			parsed, err := parseLessonFromMarkdown(markdown)
			if err != nil {
				return false
			}

			return len(parsed.Fix) == len(lesson.Fix)
		},
		genValidLesson(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Single lesson round-trip preserves Fix steps content
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("single lesson round-trip preserves Fix steps content", prop.ForAll(
		func(lesson entities.Lesson) bool {
			markdown := LessonToMarkdown(&lesson)
			parsed, err := parseLessonFromMarkdown(markdown)
			if err != nil {
				return false
			}

			for i, step := range lesson.Fix {
				if parsed.Fix[i] != step {
					return false
				}
			}

			return true
		},
		genValidLesson(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Single lesson round-trip preserves Files count
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("single lesson round-trip preserves Files count", prop.ForAll(
		func(lesson entities.Lesson) bool {
			markdown := LessonToMarkdown(&lesson)
			parsed, err := parseLessonFromMarkdown(markdown)
			if err != nil {
				return false
			}

			return len(parsed.Files) == len(lesson.Files)
		},
		genValidLesson(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Single lesson round-trip preserves Files content
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("single lesson round-trip preserves Files content", prop.ForAll(
		func(lesson entities.Lesson) bool {
			markdown := LessonToMarkdown(&lesson)
			parsed, err := parseLessonFromMarkdown(markdown)
			if err != nil {
				return false
			}

			for i, file := range lesson.Files {
				if parsed.Files[i] != file {
					return false
				}
			}

			return true
		},
		genValidLesson(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Single lesson round-trip produces equivalent entity
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("single lesson round-trip produces equivalent entity", prop.ForAll(
		func(lesson entities.Lesson) bool {
			markdown := LessonToMarkdown(&lesson)
			parsed, err := parseLessonFromMarkdown(markdown)
			if err != nil {
				return false
			}

			return lesson.Equal(parsed)
		},
		genValidLesson(),
	))

	properties.TestingRun(t)
}

// TestLessonsFileRoundTripProperty tests that multiple lessons survive
// file formatting and parsing without data loss.
func TestLessonsFileRoundTripProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Multiple lessons round-trip preserves count
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("multiple lessons round-trip preserves count", prop.ForAll(
		func(lessons []entities.Lesson) bool {
			content := FormatLessonsFile(lessons)
			parsed, err := ParseLessonsFile(content)
			if err != nil {
				return false
			}

			return len(parsed) == len(lessons)
		},
		genValidLessonSlice(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Multiple lessons round-trip preserves order
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("multiple lessons round-trip preserves order", prop.ForAll(
		func(lessons []entities.Lesson) bool {
			content := FormatLessonsFile(lessons)
			parsed, err := ParseLessonsFile(content)
			if err != nil {
				return false
			}

			for i, lesson := range lessons {
				if parsed[i].Title != lesson.Title {
					return false
				}
			}

			return true
		},
		genValidLessonSlice(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Multiple lessons round-trip produces equivalent entities
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("multiple lessons round-trip produces equivalent entities", prop.ForAll(
		func(lessons []entities.Lesson) bool {
			content := FormatLessonsFile(lessons)
			parsed, err := ParseLessonsFile(content)
			if err != nil {
				return false
			}

			for i, lesson := range lessons {
				if !lesson.Equal(&parsed[i]) {
					return false
				}
			}

			return true
		},
		genValidLessonSlice(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Empty lessons file round-trip produces empty slice
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("empty lessons file round-trip produces empty slice", prop.ForAll(
		func(_ bool) bool {
			content := FormatLessonsFile(nil)
			parsed, err := ParseLessonsFile(content)
			if err != nil {
				return false
			}

			return len(parsed) == 0
		},
		gen.Bool(),
	))

	properties.TestingRun(t)
}

// TestSessionJSONRoundTripProperty tests that Session entities survive
// JSON serialization and deserialization without data loss.
func TestSessionJSONRoundTripProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Session round-trip preserves ID
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("session round-trip preserves ID", prop.ForAll(
		func(session entities.Session) bool {
			storage := &FileSessionStorage{
				sessionID: session.ID,
				repoKey:   session.RepoKey,
			}

			data := storage.toData(&session)
			restored := storage.toEntity(data)

			return restored.ID == session.ID
		},
		genValidSession(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Session round-trip preserves RepoKey
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("session round-trip preserves RepoKey", prop.ForAll(
		func(session entities.Session) bool {
			storage := &FileSessionStorage{
				sessionID: session.ID,
				repoKey:   session.RepoKey,
			}

			data := storage.toData(&session)
			restored := storage.toEntity(data)

			return restored.RepoKey == session.RepoKey
		},
		genValidSession(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Session round-trip preserves CreatedAt timestamp
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("session round-trip preserves CreatedAt timestamp", prop.ForAll(
		func(session entities.Session) bool {
			storage := &FileSessionStorage{
				sessionID: session.ID,
				repoKey:   session.RepoKey,
			}

			data := storage.toData(&session)
			restored := storage.toEntity(data)

			return restored.CreatedAt.Equal(session.CreatedAt)
		},
		genValidSession(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Session round-trip preserves UpdatedAt timestamp
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("session round-trip preserves UpdatedAt timestamp", prop.ForAll(
		func(session entities.Session) bool {
			storage := &FileSessionStorage{
				sessionID: session.ID,
				repoKey:   session.RepoKey,
			}

			data := storage.toData(&session)
			restored := storage.toEntity(data)

			return restored.UpdatedAt.Equal(session.UpdatedAt)
		},
		genValidSession(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Session round-trip preserves Issues count
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("session round-trip preserves Issues count", prop.ForAll(
		func(session entities.Session) bool {
			storage := &FileSessionStorage{
				sessionID: session.ID,
				repoKey:   session.RepoKey,
			}

			data := storage.toData(&session)
			restored := storage.toEntity(data)

			return len(restored.Issues) == len(session.Issues)
		},
		genValidSession(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Session round-trip produces equivalent entity
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("session round-trip produces equivalent entity", prop.ForAll(
		func(session entities.Session) bool {
			storage := &FileSessionStorage{
				sessionID: session.ID,
				repoKey:   session.RepoKey,
			}

			data := storage.toData(&session)
			restored := storage.toEntity(data)

			return session.Equal(restored)
		},
		genValidSession(),
	))

	properties.TestingRun(t)
}

// TestIssueJSONRoundTripProperty tests that Issue entities survive
// JSON serialization and deserialization without data loss.
func TestIssueJSONRoundTripProperty(t *testing.T) {
	t.Parallel()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Issue round-trip preserves Title
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("issue round-trip preserves Title", prop.ForAll(
		func(issue entities.Issue) bool {
			storage := &FileSessionStorage{}

			data := storage.issueToData(&issue)
			restored := storage.issueToEntity(&data)

			return restored.Title == issue.Title
		},
		genValidIssue(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Issue round-trip preserves Symptom
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("issue round-trip preserves Symptom", prop.ForAll(
		func(issue entities.Issue) bool {
			storage := &FileSessionStorage{}

			data := storage.issueToData(&issue)
			restored := storage.issueToEntity(&data)

			return restored.Symptom == issue.Symptom
		},
		genValidIssue(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Issue round-trip preserves RootCause
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("issue round-trip preserves RootCause", prop.ForAll(
		func(issue entities.Issue) bool {
			storage := &FileSessionStorage{}

			data := storage.issueToData(&issue)
			restored := storage.issueToEntity(&data)

			return restored.RootCause == issue.RootCause
		},
		genValidIssue(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Issue round-trip preserves FixSteps
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("issue round-trip preserves FixSteps", prop.ForAll(
		func(issue entities.Issue) bool {
			storage := &FileSessionStorage{}

			data := storage.issueToData(&issue)
			restored := storage.issueToEntity(&data)

			if len(restored.FixSteps) != len(issue.FixSteps) {
				return false
			}

			for i, step := range issue.FixSteps {
				if restored.FixSteps[i] != step {
					return false
				}
			}

			return true
		},
		genValidIssue(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Issue round-trip preserves Files
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("issue round-trip preserves Files", prop.ForAll(
		func(issue entities.Issue) bool {
			storage := &FileSessionStorage{}

			data := storage.issueToData(&issue)
			restored := storage.issueToEntity(&data)

			if len(restored.Files) != len(issue.Files) {
				return false
			}

			for i, file := range issue.Files {
				if restored.Files[i] != file {
					return false
				}
			}

			return true
		},
		genValidIssue(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Issue round-trip preserves Commands
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("issue round-trip preserves Commands", prop.ForAll(
		func(issue entities.Issue) bool {
			storage := &FileSessionStorage{}

			data := storage.issueToData(&issue)
			restored := storage.issueToEntity(&data)

			if len(restored.Commands) != len(issue.Commands) {
				return false
			}

			for i, cmd := range issue.Commands {
				if restored.Commands[i] != cmd {
					return false
				}
			}

			return true
		},
		genValidIssue(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Issue round-trip preserves timestamps
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("issue round-trip preserves timestamps", prop.ForAll(
		func(issue entities.Issue) bool {
			storage := &FileSessionStorage{}

			data := storage.issueToData(&issue)
			restored := storage.issueToEntity(&data)

			return restored.CreatedAt.Equal(issue.CreatedAt) &&
				restored.UpdatedAt.Equal(issue.UpdatedAt)
		},
		genValidIssue(),
	))

	// Feature: clean-12factor-refactor, Property 5: Adapter Mapping Round-Trip
	// Property: Issue round-trip produces equivalent entity
	// **Validates: Requirements 4.5, 4.6**
	properties.Property("issue round-trip produces equivalent entity", prop.ForAll(
		func(issue entities.Issue) bool {
			storage := &FileSessionStorage{}

			data := storage.issueToData(&issue)
			restored := storage.issueToEntity(&data)

			return issue.Equal(&restored)
		},
		genValidIssue(),
	))

	properties.TestingRun(t)
}

// Generator functions for property-based testing

// genValidLesson generates valid Lesson entities that pass validation.
func genValidLesson() gopter.Gen {
	return gopter.CombineGens(
		genBoundedAlphaNumString(1, 50),                  // Title
		genBoundedAlphaNumString(1, 100),                 // Symptom
		genBoundedAlphaNumString(1, 100),                 // RootCause
		genFixSteps(),                                    // Fix
		gen.SliceOfN(3, genBoundedAlphaNumString(1, 30)), // Files
	).Map(func(vals []interface{}) entities.Lesson {
		files := vals[4].([]string)
		if files == nil {
			files = []string{}
		}

		return entities.Lesson{
			Title:     vals[0].(string),
			Symptom:   vals[1].(string),
			RootCause: vals[2].(string),
			Fix:       vals[3].([]string),
			Files:     files,
		}
	})
}

// genValidLessonSlice generates slices of valid Lesson entities.
func genValidLessonSlice() gopter.Gen {
	return gen.SliceOfN(5, genValidLesson()).Map(func(lessons []entities.Lesson) []entities.Lesson {
		// Ensure unique titles to avoid parsing ambiguity
		for i := range lessons {
			lessons[i].Title = lessons[i].Title + "_" + itoa(i)
		}
		return lessons
	})
}

// genValidIssue generates valid Issue entities that pass validation.
func genValidIssue() gopter.Gen {
	return gopter.CombineGens(
		genBoundedAlphaNumString(1, 50),                  // Title
		genBoundedAlphaNumString(1, 100),                 // Symptom
		genBoundedAlphaNumString(1, 100),                 // RootCause
		genFixSteps(),                                    // FixSteps
		gen.SliceOfN(3, genBoundedAlphaNumString(1, 30)), // Files
		gen.SliceOfN(2, genBoundedAlphaNumString(1, 30)), // Commands
		genTimestamp(),                                   // CreatedAt
		genTimestamp(),                                   // UpdatedAt
	).Map(func(vals []interface{}) entities.Issue {
		files := vals[4].([]string)
		if files == nil {
			files = []string{}
		}

		commands := vals[5].([]string)
		if commands == nil {
			commands = []string{}
		}

		return entities.Issue{
			Title:     vals[0].(string),
			Symptom:   vals[1].(string),
			RootCause: vals[2].(string),
			FixSteps:  vals[3].([]string),
			Files:     files,
			Commands:  commands,
			CreatedAt: vals[6].(time.Time),
			UpdatedAt: vals[7].(time.Time),
		}
	})
}

// genValidSession generates valid Session entities.
func genValidSession() gopter.Gen {
	return gopter.CombineGens(
		genBoundedAlphaNumString(1, 20),  // ID
		genBoundedAlphaNumString(16, 16), // RepoKey (16 char hex)
		gen.SliceOfN(5, genValidIssue()), // Issues
		genTimestamp(),                   // CreatedAt
		genTimestamp(),                   // UpdatedAt
	).Map(func(vals []interface{}) entities.Session {
		issues := vals[2].([]entities.Issue)
		if issues == nil {
			issues = []entities.Issue{}
		}

		// Ensure unique issue titles
		for i := range issues {
			issues[i].Title = issues[i].Title + "_" + itoa(i)
		}

		return entities.Session{
			ID:        vals[0].(string),
			RepoKey:   vals[1].(string),
			Issues:    issues,
			CreatedAt: vals[3].(time.Time),
			UpdatedAt: vals[4].(time.Time),
		}
	})
}

// genFixSteps generates valid fix steps (1-6 items).
func genFixSteps() gopter.Gen {
	return gen.IntRange(1, 6).FlatMap(func(count interface{}) gopter.Gen {
		return gen.SliceOfN(count.(int), genBoundedAlphaNumString(1, 50))
	}, reflect.TypeOf([]string{}))
}

// genBoundedAlphaNumString generates alphanumeric strings within bounds.
// Avoids special characters that could interfere with Markdown parsing.
func genBoundedAlphaNumString(minLen, maxLen int) gopter.Gen {
	return gen.IntRange(minLen, maxLen).FlatMap(func(length interface{}) gopter.Gen {
		return gen.SliceOfN(length.(int), gen.AlphaNumChar()).Map(func(chars []rune) string {
			return string(chars)
		})
	}, reflect.TypeOf(""))
}

// genTimestamp generates valid timestamps for testing.
func genTimestamp() gopter.Gen {
	return gen.Int64Range(0, time.Now().Unix()).Map(func(unix int64) time.Time {
		return time.Unix(unix, 0).UTC()
	})
}

// Note: itoa is defined in markdown.go and reused here.
