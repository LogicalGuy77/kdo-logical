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

// **Feature: operational-memory, Property 11: RepoKey Computation is Deterministic**
// **Validates: Requirements 1.2**
//
// Property: For any worktree path string, ComputeRepoKey() SHALL always return
// the same 16-character hexadecimal string, and different paths SHALL produce
// different keys (with high probability).
func TestRepoKeyComputationDeterministic(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property 1: Determinism - calling ComputeRepoKey twice with the same path
	// should always return the same result
	properties.Property("ComputeRepoKey is deterministic", prop.ForAll(
		func(path string) bool {
			key1 := ComputeRepoKey(path)
			key2 := ComputeRepoKey(path)

			return key1 == key2
		},
		genWorktreePath(),
	))

	// Property 2: Length - result should always be exactly 16 characters
	properties.Property("ComputeRepoKey always returns 16 characters", prop.ForAll(
		func(path string) bool {
			key := ComputeRepoKey(path)

			return len(key) == 16
		},
		genWorktreePath(),
	))

	// Property 3: Hexadecimal format - result should always be valid hex
	properties.Property("ComputeRepoKey always returns valid hexadecimal", prop.ForAll(
		func(path string) bool {
			key := ComputeRepoKey(path)

			return isValidHexString(key)
		},
		genWorktreePath(),
	))

	properties.TestingRun(t)
}

// TestRepoKeyUniqueness tests that different paths produce different keys.
// This is tested separately because we need to generate pairs of distinct paths.
func TestRepoKeyUniqueness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property 4: Uniqueness - different paths should produce different keys
	// (with high probability due to SHA256 collision resistance)
	properties.Property("Different paths produce different keys", prop.ForAll(
		func(path1, path2 string) bool {
			// Skip if paths are identical
			if path1 == path2 {
				return true
			}

			key1 := ComputeRepoKey(path1)
			key2 := ComputeRepoKey(path2)

			return key1 != key2
		},
		genWorktreePath(),
		genWorktreePath(),
	))

	properties.TestingRun(t)
}

// TestRepoKeyUniquenessWithDistinctPaths ensures we test with guaranteed distinct paths.
func TestRepoKeyUniquenessWithDistinctPaths(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Generate pairs of paths that are guaranteed to be different
	properties.Property("Distinct paths produce distinct keys", prop.ForAll(
		func(paths [2]string) bool {
			path1 := paths[0]
			path2 := paths[1]

			key1 := ComputeRepoKey(path1)
			key2 := ComputeRepoKey(path2)

			return key1 != key2
		},
		genDistinctPathPair(),
	))

	properties.TestingRun(t)
}

// genWorktreePath generates realistic worktree path strings.
// Includes various path formats: Unix paths, Windows paths, relative paths, etc.
func genWorktreePath() gopter.Gen {
	return gen.OneGenOf(
		genUnixPath(),
		genWindowsPath(),
		genRelativePath(),
		gen.AlphaString(), // Random strings for edge cases
	)
}

// genUnixPath generates Unix-style absolute paths.
func genUnixPath() gopter.Gen {
	return gen.IntRange(1, 5).FlatMap(
		func(depth interface{}) gopter.Gen {
			numSegments := depth.(int)
			return gen.SliceOfN(numSegments, genPathSegment()).Map(
				func(segments []string) string {
					result := "/"
					for i, seg := range segments {
						if i > 0 {
							result += "/"
						}
						result += seg
					}
					return result
				},
			)
		},
		reflect.TypeOf(""),
	)
}

// genWindowsPath generates Windows-style absolute paths.
func genWindowsPath() gopter.Gen {
	// Drive letters C-Z (index 0-23 maps to C-Z)
	driveLetters := "CDEFGHIJKLMNOPQRSTUVWXYZ"

	return gopter.CombineGens(
		gen.IntRange(0, len(driveLetters)-1), // Drive letter index
		gen.IntRange(1, 4),                   // Depth
	).FlatMap(
		func(values interface{}) gopter.Gen {
			vals := values.([]interface{})
			driveIdx := vals[0].(int)
			numSegments := vals[1].(int)
			drive := string(driveLetters[driveIdx])

			return gen.SliceOfN(numSegments, genPathSegment()).Map(
				func(segments []string) string {
					result := drive + ":\\"
					for i, seg := range segments {
						if i > 0 {
							result += "\\"
						}
						result += seg
					}
					return result
				},
			)
		},
		reflect.TypeOf(""),
	)
}

// genRelativePath generates relative paths.
func genRelativePath() gopter.Gen {
	return gen.IntRange(1, 4).FlatMap(
		func(depth interface{}) gopter.Gen {
			numSegments := depth.(int)
			return gen.SliceOfN(numSegments, genPathSegment()).Map(
				func(segments []string) string {
					result := ""
					for i, seg := range segments {
						if i > 0 {
							result += "/"
						}
						result += seg
					}
					return result
				},
			)
		},
		reflect.TypeOf(""),
	)
}

// genPathSegment generates a single path segment (directory or file name).
func genPathSegment() gopter.Gen {
	// Valid path segment characters
	validChars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-."

	return gen.IntRange(1, 20).FlatMap(
		func(length interface{}) gopter.Gen {
			targetLen := length.(int)
			return gen.SliceOfN(targetLen, gen.IntRange(0, len(validChars)-1)).Map(
				func(indices []int) string {
					result := make([]byte, len(indices))
					for i, idx := range indices {
						result[i] = validChars[idx]
					}
					return string(result)
				},
			)
		},
		reflect.TypeOf(""),
	).SuchThat(func(s string) bool {
		return s != ""
	})
}

// genDistinctPathPair generates a pair of paths that are guaranteed to be different.
func genDistinctPathPair() gopter.Gen {
	return gopter.CombineGens(
		genWorktreePath(),
		gen.IntRange(1, 1000), // Suffix to ensure uniqueness
	).Map(func(values []interface{}) [2]string {
		basePath := values[0].(string)
		suffix := values[1].(int)

		// Create two distinct paths by appending different suffixes
		path1 := basePath + "_a"
		path2 := basePath + "_b" + itoa(suffix)

		return [2]string{path1, path2}
	})
}

// isValidHexString checks if a string contains only valid hexadecimal characters.
func isValidHexString(s string) bool {
	for _, ch := range s {
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f')) {
			return false
		}
	}

	return s != ""
}

// **Feature: operational-memory, Property 5: Session Capacity Limit**
// **Validates: Requirements 1.9**
//
// Property: For any SessionStore containing 15 issues, attempting to Remember()
// a new issue with a unique title SHALL return a capacity error.
func TestSessionCapacityLimit(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("SessionStore rejects 16th issue with capacity error", prop.ForAll(
		func(issues [16]Issue) bool {
			// Create isolated temp directory for this test iteration
			tmpDir := t.TempDir()
			t.Setenv("XDG_STATE_HOME", tmpDir)

			// Create a new session store
			worktreePath := "/test/repo"
			sessionID := "test-session"
			store := NewFileSessionStore(worktreePath, sessionID)

			// Add first 15 issues - all should succeed
			for i := 0; i < MaxSessionIssues; i++ {
				err := store.Remember(issues[i])
				if err != nil {
					// If any of the first 15 fail, the test setup is wrong
					return false
				}
			}

			// Verify we have exactly 15 issues
			count, err := store.Count()
			if err != nil || count != MaxSessionIssues {
				return false
			}

			// Attempt to add the 16th issue - should fail with capacity error
			err = store.Remember(issues[15])
			if err == nil {
				// Should have returned an error
				return false
			}

			// Verify it's a capacity error
			capacityErr, ok := err.(*ErrCapacity)
			if !ok {
				return false
			}

			// Verify the error details
			if capacityErr.Current != MaxSessionIssues {
				return false
			}

			if capacityErr.Maximum != MaxSessionIssues {
				return false
			}

			// Verify count is still 15 (16th was rejected)
			finalCount, err := store.Count()
			if err != nil || finalCount != MaxSessionIssues {
				return false
			}

			return true
		},
		genUniqueIssueSetForCapacity(),
	))

	properties.TestingRun(t)
}

// genUniqueIssueSetForCapacity generates a fixed-size array of 16 valid issues with unique titles.
// Uses a custom generator that ensures titles remain valid after adding uniqueness suffixes.
func genUniqueIssueSetForCapacity() gopter.Gen {
	return gen.SliceOfN(16, genValidIssueForCapacity()).Map(func(issues []Issue) [16]Issue {
		var result [16]Issue

		// Ensure unique titles by appending index
		for i := 0; i < len(issues) && i < 16; i++ {
			issues[i].Title = issues[i].Title + "_cap_" + itoa(i)
			result[i] = issues[i]
		}

		return result
	})
}

// genValidIssueForCapacity generates valid Issue objects with shorter titles
// to allow room for uniqueness suffixes (e.g., "_cap_15" = 7 chars).
func genValidIssueForCapacity() gopter.Gen {
	// Reserve 10 chars for suffix "_cap_XX" to be safe
	maxTitleForCapacity := MaxTitleLength - 10

	return gopter.CombineGens(
		genNonEmptyAlphaString(1, maxTitleForCapacity),
		genNonEmptyAlphaString(1, MaxSymptomLength),
		genNonEmptyAlphaString(1, MaxRootCauseLength),
		genFixSteps(),
		genFiles(),
		genCommands(),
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

// **Feature: operational-memory, Property 7: Issue Upsert Behavior**
// **Validates: Requirements 1.10**
//
// Property: For any Issue stored twice with the same title but different content,
// the SessionStore SHALL contain exactly one issue with the updated content.
func TestIssueUpsertBehavior(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Storing issue twice with same title updates existing issue", prop.ForAll(
		func(issuePair [2]Issue) bool {
			// Create isolated temp directory for this test iteration
			tmpDir := t.TempDir()
			t.Setenv("XDG_STATE_HOME", tmpDir)

			// Create a new session store
			worktreePath := "/test/repo/upsert"
			sessionID := "test-session-upsert"
			store := NewFileSessionStore(worktreePath, sessionID)

			firstIssue := issuePair[0]
			secondIssue := issuePair[1]

			// Remember the first issue
			err := store.Remember(firstIssue)
			if err != nil {
				return false
			}

			// Get the first issue's CreatedAt timestamp
			issuesAfterFirst, err := store.List()
			if err != nil || len(issuesAfterFirst) != 1 {
				return false
			}
			originalCreatedAt := issuesAfterFirst[0].CreatedAt

			// Small delay to ensure UpdatedAt will be different
			time.Sleep(time.Millisecond)

			// Remember the second issue (same title, different content)
			err = store.Remember(secondIssue)
			if err != nil {
				return false
			}

			// Verify count is exactly 1 (not 2)
			count, err := store.Count()
			if err != nil || count != 1 {
				return false
			}

			// Get the stored issue
			issues, err := store.List()
			if err != nil || len(issues) != 1 {
				return false
			}

			storedIssue := issues[0]

			// Verify the stored issue has the updated content from the second issue
			if storedIssue.Title != secondIssue.Title {
				return false
			}

			if storedIssue.Symptom != secondIssue.Symptom {
				return false
			}

			if storedIssue.RootCause != secondIssue.RootCause {
				return false
			}

			if !stringSlicesEqual(storedIssue.FixSteps, secondIssue.FixSteps) {
				return false
			}

			if !stringSlicesEqual(storedIssue.Files, secondIssue.Files) {
				return false
			}

			if !stringSlicesEqual(storedIssue.Commands, secondIssue.Commands) {
				return false
			}

			// Verify CreatedAt is preserved from the first issue
			if !storedIssue.CreatedAt.Equal(originalCreatedAt) {
				return false
			}

			// Verify UpdatedAt is updated (should be after CreatedAt)
			if !storedIssue.UpdatedAt.After(storedIssue.CreatedAt) {
				return false
			}

			return true
		},
		genIssuePairWithSameTitle(),
	))

	properties.TestingRun(t)
}

// genIssuePairWithSameTitle generates a pair of valid issues with the same title
// but different content (symptom, rootCause, fixSteps, files, commands).
func genIssuePairWithSameTitle() gopter.Gen {
	return gopter.CombineGens(
		genNonEmptyAlphaString(1, MaxTitleLength),     // Shared title
		genNonEmptyAlphaString(1, MaxSymptomLength),   // First symptom
		genNonEmptyAlphaString(1, MaxSymptomLength),   // Second symptom
		genNonEmptyAlphaString(1, MaxRootCauseLength), // First rootCause
		genNonEmptyAlphaString(1, MaxRootCauseLength), // Second rootCause
		genFixSteps(), // First fixSteps
		genFixSteps(), // Second fixSteps
		genFiles(),    // First files
		genFiles(),    // Second files
		genCommands(), // First commands
		genCommands(), // Second commands
		genTime(),     // First createdAt
		genTime(),     // First updatedAt
		genTime(),     // Second createdAt
		genTime(),     // Second updatedAt
	).Map(func(values []interface{}) [2]Issue {
		sharedTitle := values[0].(string)

		firstIssue := Issue{
			Title:     sharedTitle,
			Symptom:   values[1].(string),
			RootCause: values[3].(string),
			FixSteps:  values[5].([]string),
			Files:     values[7].([]string),
			Commands:  values[9].([]string),
			CreatedAt: values[11].(time.Time),
			UpdatedAt: values[12].(time.Time),
		}

		secondIssue := Issue{
			Title:     sharedTitle,
			Symptom:   values[2].(string),
			RootCause: values[4].(string),
			FixSteps:  values[6].([]string),
			Files:     values[8].([]string),
			Commands:  values[10].([]string),
			CreatedAt: values[13].(time.Time),
			UpdatedAt: values[14].(time.Time),
		}

		return [2]Issue{firstIssue, secondIssue}
	})
}

// **Feature: operational-memory, Property 10: Promotion Preserves Data**
// **Validates: Requirements 5.1, 5.2**
//
// Property: For any Issue in session memory, promoting it to repo lessons SHALL
// create a Lesson containing all the original issue's data (title, symptom,
// rootCause, fixSteps→fix, files).
// Note: Commands and timestamps are NOT preserved (by design).
func TestPromotionPreservesData(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Promotion preserves all issue data in lesson", prop.ForAll(
		func(issue Issue) bool {
			// Create isolated temp directories for this test iteration
			tmpDir := t.TempDir()
			t.Setenv("XDG_STATE_HOME", tmpDir)

			// Create session store
			worktreePath := "/test/repo/promote"
			sessionID := "test-session-promote"
			sessionStore := NewFileSessionStore(worktreePath, sessionID)

			// Create lesson store in temp directory
			repoRoot := t.TempDir()
			lessonStore := NewFileLessonStore(repoRoot)

			// Step 1: Add issue to session memory
			if err := sessionStore.Remember(issue); err != nil {
				t.Logf("Remember error: %v", err)
				return false
			}

			// Step 2: Promote issue to repo lessons
			if err := sessionStore.Promote(issue.Title, lessonStore, false); err != nil {
				t.Logf("Promote error: %v", err)
				return false
			}

			// Step 3: Retrieve lesson from repo
			lessons, err := lessonStore.List()
			if err != nil {
				t.Logf("List lessons error: %v", err)
				return false
			}

			if len(lessons) != 1 {
				t.Logf("Expected 1 lesson, got %d", len(lessons))
				return false
			}

			lesson := lessons[0]

			// Step 4: Verify all data is preserved
			// Title must match exactly
			if lesson.Title != issue.Title {
				t.Logf("Title mismatch: got %q, want %q", lesson.Title, issue.Title)
				return false
			}

			// Symptom must match exactly
			if lesson.Symptom != issue.Symptom {
				t.Logf("Symptom mismatch: got %q, want %q", lesson.Symptom, issue.Symptom)
				return false
			}

			// RootCause must match exactly
			if lesson.RootCause != issue.RootCause {
				t.Logf("RootCause mismatch: got %q, want %q", lesson.RootCause, issue.RootCause)
				return false
			}

			// FixSteps → Fix must match exactly
			if !stringSlicesEqual(lesson.Fix, issue.FixSteps) {
				t.Logf("Fix mismatch: got %v, want %v", lesson.Fix, issue.FixSteps)
				return false
			}

			// Files must match exactly
			if !stringSlicesEqual(lesson.Files, issue.Files) {
				t.Logf("Files mismatch: got %v, want %v", lesson.Files, issue.Files)
				return false
			}

			return true
		},
		genValidIssueForPromotion(),
	))

	properties.TestingRun(t)
}

// TestPromotionPreservesDataWithRemoval tests that promotion with removal
// still preserves all data and removes the issue from session.
func TestPromotionPreservesDataWithRemoval(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Promotion with removal preserves data and removes from session", prop.ForAll(
		func(issue Issue) bool {
			// Create isolated temp directories for this test iteration
			tmpDir := t.TempDir()
			t.Setenv("XDG_STATE_HOME", tmpDir)

			// Create session store
			worktreePath := "/test/repo/promote-remove"
			sessionID := "test-session-promote-remove"
			sessionStore := NewFileSessionStore(worktreePath, sessionID)

			// Create lesson store in temp directory
			repoRoot := t.TempDir()
			lessonStore := NewFileLessonStore(repoRoot)

			// Step 1: Add issue to session memory
			if err := sessionStore.Remember(issue); err != nil {
				t.Logf("Remember error: %v", err)
				return false
			}

			// Verify issue is in session
			count, err := sessionStore.Count()
			if err != nil || count != 1 {
				t.Logf("Expected 1 issue in session, got %d", count)
				return false
			}

			// Step 2: Promote issue to repo lessons with removal
			if err := sessionStore.Promote(issue.Title, lessonStore, true); err != nil {
				t.Logf("Promote error: %v", err)
				return false
			}

			// Step 3: Verify issue is removed from session
			count, err = sessionStore.Count()
			if err != nil || count != 0 {
				t.Logf("Expected 0 issues in session after removal, got %d", count)
				return false
			}

			// Step 4: Retrieve lesson from repo and verify data
			lessons, err := lessonStore.List()
			if err != nil {
				t.Logf("List lessons error: %v", err)
				return false
			}

			if len(lessons) != 1 {
				t.Logf("Expected 1 lesson, got %d", len(lessons))
				return false
			}

			lesson := lessons[0]

			// Verify all data is preserved
			if lesson.Title != issue.Title {
				return false
			}

			if lesson.Symptom != issue.Symptom {
				return false
			}

			if lesson.RootCause != issue.RootCause {
				return false
			}

			if !stringSlicesEqual(lesson.Fix, issue.FixSteps) {
				return false
			}

			if !stringSlicesEqual(lesson.Files, issue.Files) {
				return false
			}

			return true
		},
		genValidIssueForPromotion(),
	))

	properties.TestingRun(t)
}

// genValidIssueForPromotion generates valid Issue objects suitable for promotion.
// Uses single-word fields to ensure the resulting lesson stays within
// the word count limit (MaxLessonWords = 200).
// Word count is calculated by counting whitespace-separated tokens.
func genValidIssueForPromotion() gopter.Gen {
	// Use single-word strings (no spaces) to have predictable word counts
	// Each field contributes 1 word, so we can control the total
	return gopter.CombineGens(
		genSingleWord(1, 30),         // Title: 1 word
		genSingleWord(1, 50),         // Symptom: 1 word
		genSingleWord(1, 40),         // RootCause: 1 word
		genSingleWordSlice(1, 3, 30), // FixSteps: 1-3 words
		genSingleWordSlice(0, 3, 20), // Files: 0-3 words
		genCommands(),                // Commands (not preserved in lesson)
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

// genSingleWord generates a single word (no whitespace) of the specified length range.
func genSingleWord(minLen, maxLen int) gopter.Gen {
	return gen.IntRange(minLen, maxLen).FlatMap(func(length interface{}) gopter.Gen {
		targetLen := length.(int)
		return gen.SliceOfN(targetLen, gen.AlphaChar()).Map(func(chars []rune) string {
			result := make([]byte, len(chars))
			for i, ch := range chars {
				result[i] = byte(ch)
			}
			return string(result)
		})
	}, reflect.TypeOf(""))
}

// genSingleWordSlice generates a slice of single words (no whitespace in each).
func genSingleWordSlice(minCount, maxCount, maxWordLen int) gopter.Gen {
	return gen.IntRange(minCount, maxCount).FlatMap(func(count interface{}) gopter.Gen {
		targetCount := count.(int)
		if targetCount == 0 {
			return gen.Const([]string{})
		}
		return gen.SliceOfN(targetCount, genSingleWord(1, maxWordLen))
	}, reflect.TypeOf([]string{}))
}
