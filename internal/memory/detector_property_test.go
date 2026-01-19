//go:build property

package memory

import (
	"reflect"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: operational-memory, Property 9: Detection Searches Both Stores**
// **Validates: Requirements 3.1, 3.2, 3.3**
//
// Property: For any query string that matches an issue in session memory OR
// a lesson in repo lessons, Detect() SHALL return all matching items from both sources.
func TestDetectionSearchesBothStores(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Detect returns results from both session and repo stores", prop.ForAll(
		func(testData detectorTestData) bool {
			return verifyDetectionSearchesBothStores(t, testData)
		},
		genDetectorTestData(),
	))

	properties.TestingRun(t)
}

// detectorTestData contains test data for detector property tests.
type detectorTestData struct {
	SessionIssues []Issue
	RepoLessons   []Lesson
	Query         string
}

// verifyDetectionSearchesBothStores verifies that Detect() returns results from both stores.
func verifyDetectionSearchesBothStores(t *testing.T, testData detectorTestData) bool {
	t.Helper()

	tmpDir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", tmpDir)

	sessionStore := NewFileSessionStore(tmpDir, "test-session-detector")
	lessonStore := NewFileLessonStore(tmpDir)
	detector := NewDetector(sessionStore, lessonStore)

	if !populateStores(t, sessionStore, lessonStore, testData) {
		return false
	}

	results, err := detector.Detect(testData.Query)
	if err != nil {
		t.Logf("Detect() error: %v", err)
		return false
	}

	return verifyAllMatchesReturned(t, results, testData)
}

// populateStores adds issues and lessons to the stores.
func populateStores(t *testing.T, sessionStore *FileSessionStore, lessonStore *FileLessonStore, testData detectorTestData) bool {
	t.Helper()

	for i := range testData.SessionIssues {
		if err := sessionStore.Remember(testData.SessionIssues[i]); err != nil {
			t.Logf("Failed to remember issue %d: %v", i, err)
			return false
		}
	}

	for i := range testData.RepoLessons {
		if err := lessonStore.Add(testData.RepoLessons[i]); err != nil {
			t.Logf("Failed to add lesson %d: %v", i, err)
			return false
		}
	}

	return true
}

// verifyAllMatchesReturned checks that all matching items are in the results.
func verifyAllMatchesReturned(t *testing.T, results []DetectResult, testData detectorTestData) bool {
	t.Helper()

	expectedSessionMatches := countMatchingIssues(testData.SessionIssues, testData.Query)
	expectedRepoMatches := countMatchingLessons(testData.RepoLessons, testData.Query)

	actualSessionMatches := countResultsBySource(results, "session")
	actualRepoMatches := countResultsBySource(results, "repo")

	if actualSessionMatches != expectedSessionMatches {
		t.Logf("Session matches: expected %d, got %d (query: %q)",
			expectedSessionMatches, actualSessionMatches, testData.Query)
		return false
	}

	if actualRepoMatches != expectedRepoMatches {
		t.Logf("Repo matches: expected %d, got %d (query: %q)",
			expectedRepoMatches, actualRepoMatches, testData.Query)
		return false
	}

	if !verifySourcesCorrect(t, results) {
		return false
	}

	return true
}

// countMatchingIssues counts issues that match the query.
func countMatchingIssues(issues []Issue, query string) int {
	if query == "" {
		return 0
	}

	count := 0

	for i := range issues {
		if issueMatchesQuery(&issues[i], query) {
			count++
		}
	}

	return count
}

// countMatchingLessons counts lessons that match the query.
func countMatchingLessons(lessons []Lesson, query string) int {
	if query == "" {
		return 0
	}

	count := 0

	for i := range lessons {
		if lessonMatchesQuery(&lessons[i], query) {
			count++
		}
	}

	return count
}

// countResultsBySource counts results with the given source.
func countResultsBySource(results []DetectResult, source string) int {
	count := 0

	for i := range results {
		if results[i].Source == source {
			count++
		}
	}

	return count
}

// verifySourcesCorrect checks that all results have valid source values.
func verifySourcesCorrect(t *testing.T, results []DetectResult) bool {
	t.Helper()

	for i := range results {
		if results[i].Source != "session" && results[i].Source != "repo" {
			t.Logf("Invalid source %q for result %q", results[i].Source, results[i].Title)
			return false
		}
	}

	return true
}

// issueMatchesQuery checks if an issue matches the query (case-insensitive).
func issueMatchesQuery(issue *Issue, query string) bool {
	detector := &Detector{}
	return detector.scoreIssue(issue, toLower(query)) > 0
}

// lessonMatchesQuery checks if a lesson matches the query (case-insensitive).
func lessonMatchesQuery(lesson *Lesson, query string) bool {
	detector := &Detector{}
	return detector.scoreLesson(lesson, toLower(query)) > 0
}

// toLower converts a string to lowercase.
func toLower(s string) string {
	result := make([]byte, len(s))

	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			result[i] = c + 32
		} else {
			result[i] = c
		}
	}

	return string(result)
}

// TestDetectionReturnsAllMatchingItems verifies that all matching items are returned.
func TestDetectionReturnsAllMatchingItems(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("All matching items are included in results", prop.ForAll(
		func(testData detectorTestData) bool {
			return verifyAllMatchingItemsIncluded(t, testData)
		},
		genDetectorTestDataWithGuaranteedMatches(),
	))

	properties.TestingRun(t)
}

// verifyAllMatchingItemsIncluded verifies that all matching items are in results.
func verifyAllMatchingItemsIncluded(t *testing.T, testData detectorTestData) bool {
	t.Helper()

	tmpDir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", tmpDir)

	sessionStore := NewFileSessionStore(tmpDir, "test-session-all-matches")
	lessonStore := NewFileLessonStore(tmpDir)
	detector := NewDetector(sessionStore, lessonStore)

	if !populateStores(t, sessionStore, lessonStore, testData) {
		return false
	}

	results, err := detector.Detect(testData.Query)
	if err != nil {
		t.Logf("Detect() error: %v", err)
		return false
	}

	return verifyMatchingTitlesPresent(t, results, testData)
}

// verifyMatchingTitlesPresent checks that all matching titles are in results.
func verifyMatchingTitlesPresent(t *testing.T, results []DetectResult, testData detectorTestData) bool {
	t.Helper()

	resultTitles := make(map[string]string)
	for i := range results {
		resultTitles[results[i].Title] = results[i].Source
	}

	for i := range testData.SessionIssues {
		if issueMatchesQuery(&testData.SessionIssues[i], testData.Query) {
			title := testData.SessionIssues[i].Title
			source, found := resultTitles[title]

			if !found {
				t.Logf("Missing session issue %q in results", title)
				return false
			}

			if source != "session" {
				t.Logf("Issue %q has wrong source: expected session, got %s", title, source)
				return false
			}
		}
	}

	for i := range testData.RepoLessons {
		if lessonMatchesQuery(&testData.RepoLessons[i], testData.Query) {
			title := testData.RepoLessons[i].Title
			source, found := resultTitles[title]

			if !found {
				t.Logf("Missing repo lesson %q in results", title)
				return false
			}

			if source != "repo" {
				t.Logf("Lesson %q has wrong source: expected repo, got %s", title, source)
				return false
			}
		}
	}

	return true
}

// TestDetectionSourceInformation verifies that results include correct source info.
func TestDetectionSourceInformation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Results include correct source information", prop.ForAll(
		func(testData detectorTestData) bool {
			return verifySourceInformation(t, testData)
		},
		genDetectorTestDataWithGuaranteedMatches(),
	))

	properties.TestingRun(t)
}

// verifySourceInformation verifies that source information is correct.
func verifySourceInformation(t *testing.T, testData detectorTestData) bool {
	t.Helper()

	tmpDir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", tmpDir)

	sessionStore := NewFileSessionStore(tmpDir, "test-session-source")
	lessonStore := NewFileLessonStore(tmpDir)
	detector := NewDetector(sessionStore, lessonStore)

	if !populateStores(t, sessionStore, lessonStore, testData) {
		return false
	}

	results, err := detector.Detect(testData.Query)
	if err != nil {
		t.Logf("Detect() error: %v", err)
		return false
	}

	sessionTitles := make(map[string]bool)
	for i := range testData.SessionIssues {
		sessionTitles[testData.SessionIssues[i].Title] = true
	}

	repoTitles := make(map[string]bool)
	for i := range testData.RepoLessons {
		repoTitles[testData.RepoLessons[i].Title] = true
	}

	for i := range results {
		title := results[i].Title
		source := results[i].Source

		if source == "session" && !sessionTitles[title] {
			t.Logf("Result %q marked as session but not in session issues", title)
			return false
		}

		if source == "repo" && !repoTitles[title] {
			t.Logf("Result %q marked as repo but not in repo lessons", title)
			return false
		}
	}

	return true
}

// Generator functions

// genDetectorTestData generates test data for detector property tests.
func genDetectorTestData() gopter.Gen {
	return gopter.CombineGens(
		genDetectorIssueSlice(1, 5),
		genDetectorLessonSlice(1, 5),
		genSearchQuery(),
	).Map(func(values []interface{}) detectorTestData {
		issues := values[0].([]Issue)
		lessons := values[1].([]Lesson)
		query := values[2].(string)

		ensureUniqueTitles(issues, lessons)

		return detectorTestData{
			SessionIssues: issues,
			RepoLessons:   lessons,
			Query:         query,
		}
	})
}

// genDetectorTestDataWithGuaranteedMatches generates test data with guaranteed matches.
func genDetectorTestDataWithGuaranteedMatches() gopter.Gen {
	return gopter.CombineGens(
		genDetectorIssueSlice(1, 3),
		genDetectorLessonSlice(1, 3),
		genSearchKeyword(),
	).Map(func(values []interface{}) detectorTestData {
		issues := values[0].([]Issue)
		lessons := values[1].([]Lesson)
		keyword := values[2].(string)

		ensureUniqueTitles(issues, lessons)
		injectKeyword(issues, lessons, keyword)

		return detectorTestData{
			SessionIssues: issues,
			RepoLessons:   lessons,
			Query:         keyword,
		}
	})
}

// ensureUniqueTitles ensures all issues and lessons have unique titles.
func ensureUniqueTitles(issues []Issue, lessons []Lesson) {
	for i := range issues {
		issues[i].Title = issues[i].Title + "_issue_" + itoa(i)
	}

	for i := range lessons {
		lessons[i].Title = lessons[i].Title + "_lesson_" + itoa(i)
	}
}

// injectKeyword injects the keyword into at least one issue and one lesson.
func injectKeyword(issues []Issue, lessons []Lesson, keyword string) {
	if len(issues) > 0 {
		issues[0].Title = keyword + " " + issues[0].Title
	}

	if len(lessons) > 0 {
		lessons[0].Title = keyword + " " + lessons[0].Title
	}
}

// genDetectorIssueSlice generates a slice of valid issues for detector tests.
func genDetectorIssueSlice(minCount, maxCount int) gopter.Gen {
	return gen.IntRange(minCount, maxCount).FlatMap(
		func(count interface{}) gopter.Gen {
			numIssues := count.(int)
			return gen.SliceOfN(numIssues, genDetectorIssue())
		},
		reflect.TypeOf([]Issue{}),
	)
}

// genDetectorLessonSlice generates a slice of valid lessons for detector tests.
func genDetectorLessonSlice(minCount, maxCount int) gopter.Gen {
	return gen.IntRange(minCount, maxCount).FlatMap(
		func(count interface{}) gopter.Gen {
			numLessons := count.(int)
			return gen.SliceOfN(numLessons, genDetectorLesson())
		},
		reflect.TypeOf([]Lesson{}),
	)
}

// genDetectorIssue generates a valid Issue for detector tests.
func genDetectorIssue() gopter.Gen {
	return gopter.CombineGens(
		genShortAlphaString(5, 30),
		genShortAlphaString(10, 50),
		genShortAlphaString(10, 50),
		genShortFixSteps(),
		genShortFiles(),
		genShortCommands(),
		genTime(),
		genTime(),
	).Map(func(values []interface{}) Issue {
		return Issue{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			FixSteps:  values[3].([]string),
			Files:     values[4].([]string),
			Commands:  values[5].([]string),
			CreatedAt: values[6].(time.Time),
			UpdatedAt: values[7].(time.Time),
		}
	})
}

// genDetectorLesson generates a valid Lesson for detector tests.
func genDetectorLesson() gopter.Gen {
	return gopter.CombineGens(
		genShortAlphaString(5, 30),
		genShortAlphaString(10, 50),
		genShortAlphaString(10, 50),
		genShortFixSteps(),
		genShortFiles(),
	).Map(func(values []interface{}) Lesson {
		return Lesson{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			Fix:       values[3].([]string),
			Files:     values[4].([]string),
		}
	})
}

// genSearchQuery generates a search query string.
func genSearchQuery() gopter.Gen {
	return gen.OneGenOf(
		genSearchKeyword(),
		gen.Const(""),
		genShortAlphaString(1, 10),
	)
}

// genSearchKeyword generates a common search keyword.
func genSearchKeyword() gopter.Gen {
	keywords := []string{
		"docker", "build", "test", "error", "fail",
		"config", "database", "api", "server", "client",
	}

	return gen.IntRange(0, len(keywords)-1).Map(func(idx int) string {
		return keywords[idx]
	})
}

// genShortAlphaString generates short alphanumeric strings.
func genShortAlphaString(minLen, maxLen int) gopter.Gen {
	return gen.IntRange(minLen, maxLen).FlatMap(
		func(length interface{}) gopter.Gen {
			targetLen := length.(int)
			return gen.AlphaString().Map(func(s string) string {
				for len(s) < targetLen {
					s += "a"
				}

				if len(s) > targetLen {
					s = s[:targetLen]
				}

				return s
			})
		},
		reflect.TypeOf(""),
	).SuchThat(func(s string) bool {
		return len(s) >= minLen && len(s) <= maxLen
	})
}

// genShortFixSteps generates 1-2 short fix steps.
func genShortFixSteps() gopter.Gen {
	return gen.IntRange(1, 2).FlatMap(
		func(count interface{}) gopter.Gen {
			numSteps := count.(int)
			return gen.SliceOfN(numSteps, genShortAlphaString(5, 20))
		},
		reflect.TypeOf([]string{}),
	)
}

// genShortFiles generates 0-2 short file paths.
func genShortFiles() gopter.Gen {
	return gen.IntRange(0, 2).FlatMap(
		func(count interface{}) gopter.Gen {
			numFiles := count.(int)
			if numFiles == 0 {
				return gen.Const([]string{})
			}

			return gen.SliceOfN(numFiles, genShortAlphaString(5, 15))
		},
		reflect.TypeOf([]string{}),
	)
}

// genShortCommands generates 0-2 short commands.
func genShortCommands() gopter.Gen {
	return gen.IntRange(0, 2).FlatMap(
		func(count interface{}) gopter.Gen {
			numCmds := count.(int)
			if numCmds == 0 {
				return gen.Const([]string{})
			}

			return gen.SliceOfN(numCmds, genShortAlphaString(5, 20))
		},
		reflect.TypeOf([]string{}),
	)
}

// Note: genTime is defined in issue_property_test.go and reused here.
