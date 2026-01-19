//go:build property

package memory

import (
	"reflect"
	"strings"
	"testing"
	"unicode"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: operational-memory, Property 4: Lesson Field Validation**
// **Validates: Requirements 4.4, 4.5**
//
// Property: For any Lesson with content exceeding the word limit (> 200 words total),
// Lesson.Validate() SHALL return a validation error.
func TestLessonFieldValidation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Lessons with > 200 words return validation error", prop.ForAll(
		func(lesson Lesson) bool {
			// Verify the lesson actually exceeds the word limit
			if lesson.WordCount() <= MaxLessonWords {
				t.Logf("Generated lesson has %d words, expected > %d", lesson.WordCount(), MaxLessonWords)
				return false
			}

			err := lesson.Validate()
			if err == nil {
				t.Logf("Lesson with %d words passed validation, expected error", lesson.WordCount())
				return false
			}

			return true
		},
		genLessonExceedingWordLimit(),
	))

	properties.TestingRun(t)
}

// genLessonExceedingWordLimit generates Lessons that exceed the 200 word limit.
// Uses single-letter words to ensure accurate word counting without character limit truncation.
func genLessonExceedingWordLimit() gopter.Gen {
	// Generate a target word count that exceeds the limit (201-250 words)
	return gen.IntRange(MaxLessonWords+1, MaxLessonWords+50).FlatMap(
		func(targetWords interface{}) gopter.Gen {
			wordCount := targetWords.(int)
			return genLessonWithTargetWordCount(wordCount)
		},
		reflect.TypeOf(Lesson{}),
	)
}

// genLessonWithTargetWordCount generates a Lesson with exactly the specified word count.
// Uses single-letter words separated by spaces to ensure accurate counting.
func genLessonWithTargetWordCount(targetWords int) gopter.Gen {
	// Distribute words across fields to ensure we hit the target
	// Title: 20 words, Symptom: 50 words, RootCause: 50 words, Fix: remaining
	titleWords := 20
	symptomWords := 50
	rootCauseWords := 50
	fixWords := targetWords - titleWords - symptomWords - rootCauseWords

	if fixWords < 1 {
		fixWords = 1
	}

	return gopter.CombineGens(
		gen.Const(generateSingleLetterWords(titleWords)),
		gen.Const(generateSingleLetterWords(symptomWords)),
		gen.Const(generateSingleLetterWords(rootCauseWords)),
		gen.Const(generateFixStepsWithWordCount(fixWords)),
	).Map(func(values []interface{}) Lesson {
		return Lesson{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			Fix:       values[3].([]string),
			Files:     []string{}, // Empty to simplify word counting
		}
	})
}

// generateSingleLetterWords creates a string with exactly n single-letter words.
// Uses "a b c d e ..." pattern for predictable word counting.
func generateSingleLetterWords(n int) string {
	if n <= 0 {
		return "a" // At least one word for required fields
	}

	words := make([]string, n)
	for i := range words {
		// Cycle through letters a-z
		words[i] = string(rune('a' + (i % 26)))
	}

	return strings.Join(words, " ")
}

// generateFixStepsWithWordCount creates fix steps with exactly the specified total word count.
// Distributes words across multiple steps to stay within per-step character limits.
func generateFixStepsWithWordCount(totalWords int) []string {
	if totalWords <= 0 {
		return []string{"a"} // At least one step with one word
	}

	// Each step can have at most ~100 single-letter words (200 chars / 2 chars per "a ")
	maxWordsPerStep := 100
	numSteps := (totalWords + maxWordsPerStep - 1) / maxWordsPerStep
	if numSteps > MaxFixSteps {
		numSteps = MaxFixSteps
	}
	if numSteps < 1 {
		numSteps = 1
	}

	wordsPerStep := totalWords / numSteps
	remainder := totalWords % numSteps

	steps := make([]string, numSteps)
	for i := range steps {
		stepWords := wordsPerStep
		if i < remainder {
			stepWords++ // Distribute remainder across first steps
		}
		steps[i] = generateSingleLetterWords(stepWords)
	}

	return steps
}

// TestLessonValidWordCountPasses verifies that lessons within the word limit pass validation.
// This is a sanity check to ensure our word counting logic is correct.
func TestLessonValidWordCountPasses(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Lessons with <= 200 words pass word count validation", prop.ForAll(
		func(lesson Lesson) bool {
			wordCount := lesson.WordCount()

			// Verify the lesson is within the word limit
			if wordCount > MaxLessonWords {
				t.Logf("Generated lesson has %d words, expected <= %d", wordCount, MaxLessonWords)
				return false
			}

			// For lessons within word limit, validation should pass
			// (assuming all other fields are valid)
			err := lesson.Validate()
			if err != nil {
				// If validation fails, it should NOT be due to word count
				if strings.Contains(err.Error(), "200 words") {
					t.Logf("Lesson with %d words failed word count validation", wordCount)
					return false
				}
			}

			return true
		},
		genValidLessonWithinWordLimit(),
	))

	properties.TestingRun(t)
}

// genValidLessonWithinWordLimit generates valid Lessons that are within the word limit.
func genValidLessonWithinWordLimit() gopter.Gen {
	// Generate lessons with 50-150 words (well under the 200 word limit)
	return gen.IntRange(50, 150).FlatMap(
		func(targetWords interface{}) gopter.Gen {
			wordCount := targetWords.(int)
			return genValidLessonWithWordCount(wordCount)
		},
		reflect.TypeOf(Lesson{}),
	)
}

// genValidLessonWithWordCount generates a valid Lesson with approximately the specified word count.
func genValidLessonWithWordCount(targetWords int) gopter.Gen {
	// Distribute words: Title ~10, Symptom ~30%, RootCause ~30%, Fix ~30%
	titleWords := 10
	remainingWords := targetWords - titleWords
	if remainingWords < 3 {
		remainingWords = 3
	}

	symptomWords := remainingWords / 3
	rootCauseWords := remainingWords / 3
	fixWords := remainingWords - symptomWords - rootCauseWords

	return gopter.CombineGens(
		gen.Const(generateSingleLetterWords(titleWords)),
		gen.Const(generateSingleLetterWords(symptomWords)),
		gen.Const(generateSingleLetterWords(rootCauseWords)),
		gen.Const(generateFixStepsWithWordCount(fixWords)),
	).Map(func(values []interface{}) Lesson {
		return Lesson{
			Title:     values[0].(string),
			Symptom:   values[1].(string),
			RootCause: values[2].(string),
			Fix:       values[3].([]string),
			Files:     []string{},
		}
	})
}

// **Feature: operational-memory, Property 2: Lesson Markdown Round-Trip**
// **Validates: Requirements 10.2, 10.4**
//
// Property: For any valid Lesson object, formatting to Markdown then parsing
// SHALL produce an equivalent object with all fields preserved exactly.
func TestLessonMarkdownRoundTrip(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Markdown round-trip preserves Lesson", prop.ForAll(
		func(lesson Lesson) bool {
			// Format to Markdown
			md := lesson.ToMarkdown()

			// Parse from Markdown
			restored, err := FromMarkdown(md)
			if err != nil {
				t.Logf("Failed to parse Markdown: %v", err)
				t.Logf("Generated Markdown:\n%s", md)
				return false
			}

			// Compare all fields
			if !lesson.Equal(*restored) {
				t.Logf("Round-trip mismatch:")
				t.Logf("  Original Title: %q", lesson.Title)
				t.Logf("  Restored Title: %q", restored.Title)
				t.Logf("  Original Symptom: %q", lesson.Symptom)
				t.Logf("  Restored Symptom: %q", restored.Symptom)
				t.Logf("  Original RootCause: %q", lesson.RootCause)
				t.Logf("  Restored RootCause: %q", restored.RootCause)
				t.Logf("  Original Fix: %v", lesson.Fix)
				t.Logf("  Restored Fix: %v", restored.Fix)
				t.Logf("  Original Files: %v", lesson.Files)
				t.Logf("  Restored Files: %v", restored.Files)
				return false
			}

			return true
		},
		genValidLessonForMarkdown(),
	))

	properties.TestingRun(t)
}

// genValidLessonForMarkdown generates valid Lesson objects suitable for Markdown round-trip.
// The generator ensures:
// 1. All required fields are non-empty
// 2. No special Markdown characters that could break parsing
// 3. Content stays within validation limits
func genValidLessonForMarkdown() gopter.Gen {
	return gopter.CombineGens(
		genSafeMarkdownString(1, 50),  // Title: 1-50 chars (well under 200 limit)
		genSafeMarkdownString(1, 100), // Symptom: 1-100 chars (well under 500 limit)
		genSafeMarkdownString(1, 75),  // RootCause: 1-75 chars (well under 300 limit)
		genSafeFixSteps(),             // Fix: 1-6 steps
		genSafeFilePaths(),            // Files: 0-5 paths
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

// genSafeMarkdownString generates strings that are safe for Markdown round-trip.
// Avoids characters that could break parsing: **, ##, `, newlines, etc.
func genSafeMarkdownString(minLen, maxLen int) gopter.Gen {
	// Use alphanumeric characters plus safe punctuation
	safeChars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 .,;:!?()-"

	return gen.IntRange(minLen, maxLen).FlatMap(
		func(length interface{}) gopter.Gen {
			targetLen := length.(int)
			return gen.SliceOfN(targetLen, gen.IntRange(0, len(safeChars)-1)).Map(
				func(indices []int) string {
					result := make([]byte, len(indices))
					for i, idx := range indices {
						result[i] = safeChars[idx]
					}
					// Ensure no leading/trailing whitespace and no double spaces
					return normalizeWhitespace(string(result))
				},
			)
		},
		reflect.TypeOf(""),
	).SuchThat(func(s string) bool {
		// Ensure the string is non-empty after normalization
		return len(strings.TrimSpace(s)) >= minLen
	})
}

// genSafeFixSteps generates 1-6 fix steps with safe content.
func genSafeFixSteps() gopter.Gen {
	return gen.IntRange(1, MaxFixSteps).FlatMap(
		func(count interface{}) gopter.Gen {
			numSteps := count.(int)
			return gen.SliceOfN(numSteps, genSafeMarkdownString(1, 50))
		},
		reflect.TypeOf([]string{}),
	)
}

// genSafeFilePaths generates 0-5 file paths with safe content.
// File paths should not contain backticks or commas (used as separators).
func genSafeFilePaths() gopter.Gen {
	// Safe characters for file paths
	safePathChars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-./src"

	pathGen := gen.IntRange(5, 30).FlatMap(
		func(length interface{}) gopter.Gen {
			targetLen := length.(int)
			return gen.SliceOfN(targetLen, gen.IntRange(0, len(safePathChars)-1)).Map(
				func(indices []int) string {
					result := make([]byte, len(indices))
					for i, idx := range indices {
						result[i] = safePathChars[idx]
					}
					return strings.TrimSpace(string(result))
				},
			)
		},
		reflect.TypeOf(""),
	).SuchThat(func(s string) bool {
		return len(s) > 0
	})

	return gen.IntRange(0, 5).FlatMap(
		func(count interface{}) gopter.Gen {
			numPaths := count.(int)
			if numPaths == 0 {
				return gen.Const([]string{})
			}
			return gen.SliceOfN(numPaths, pathGen)
		},
		reflect.TypeOf([]string{}),
	)
}

// normalizeWhitespace cleans up whitespace in a string.
// Trims leading/trailing whitespace and collapses multiple spaces.
func normalizeWhitespace(s string) string {
	// Split by whitespace and rejoin with single spaces
	var words []string
	var current strings.Builder

	for _, r := range s {
		if unicode.IsSpace(r) {
			if current.Len() > 0 {
				words = append(words, current.String())
				current.Reset()
			}
		} else {
			current.WriteRune(r)
		}
	}

	if current.Len() > 0 {
		words = append(words, current.String())
	}

	if len(words) == 0 {
		return "a" // Return at least one character
	}

	return strings.Join(words, " ")
}
