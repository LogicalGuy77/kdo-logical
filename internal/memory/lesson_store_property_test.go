//go:build property

package memory

import (
	"reflect"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: operational-memory, Property 6: Repo Capacity Limit**
// **Validates: Requirements 4.3, 5.4**
//
// Property: For any LessonStore containing MaxRepoLessons (25) lessons,
// attempting to Add() a new lesson SHALL return a capacity error with the current count.
func TestRepoCapacityLimit(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("LessonStore rejects 26th lesson with capacity error", prop.ForAll(
		func(lessons [26]Lesson) bool {
			return verifyRepoCapacityLimit(t, lessons)
		},
		genUniqueLessonSetForCapacity(),
	))

	properties.TestingRun(t)
}

// verifyRepoCapacityLimit tests that a store at capacity rejects new lessons.
func verifyRepoCapacityLimit(t *testing.T, lessons [26]Lesson) bool {
	t.Helper()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	if !fillStoreToCapacity(t, store, lessons[:MaxRepoLessons]) {
		return false
	}

	if !verifyStoreAtCapacity(t, store) {
		return false
	}

	return verifyCapacityErrorOnAdd(t, store, lessons[25])
}

// fillStoreToCapacity adds lessons until the store reaches MaxRepoLessons.
func fillStoreToCapacity(t *testing.T, store *FileLessonStore, lessons []Lesson) bool {
	t.Helper()

	for i := range lessons {
		if err := store.Add(lessons[i]); err != nil {
			t.Logf("Failed to add lesson %d: %v", i+1, err)
			return false
		}
	}

	return true
}

// verifyStoreAtCapacity checks that the store has exactly MaxRepoLessons.
func verifyStoreAtCapacity(t *testing.T, store *FileLessonStore) bool {
	t.Helper()

	stats, err := store.Check()
	if err != nil {
		t.Logf("Check() error: %v", err)
		return false
	}

	if stats.Count != MaxRepoLessons {
		t.Logf("Expected %d lessons, got %d", MaxRepoLessons, stats.Count)
		return false
	}

	return true
}

// verifyCapacityErrorOnAdd checks that adding a lesson returns ErrCapacity.
func verifyCapacityErrorOnAdd(t *testing.T, store *FileLessonStore, lesson Lesson) bool {
	t.Helper()

	err := store.Add(lesson)
	if err == nil {
		t.Log("Add() should have returned an error for 26th lesson")
		return false
	}

	capacityErr, ok := err.(*ErrCapacity)
	if !ok {
		t.Logf("Expected *ErrCapacity, got %T: %v", err, err)
		return false
	}

	if capacityErr.Current != MaxRepoLessons || capacityErr.Maximum != MaxRepoLessons {
		t.Logf("Wrong capacity values: Current=%d, Maximum=%d", capacityErr.Current, capacityErr.Maximum)
		return false
	}

	return true
}

// TestRepoCapacityNeverExceeded verifies that the lesson count never exceeds MaxRepoLessons.
func TestRepoCapacityNeverExceeded(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Lesson count never exceeds MaxRepoLessons", prop.ForAll(
		func(lessons []Lesson) bool {
			tmpDir := t.TempDir()
			store := NewFileLessonStore(tmpDir)

			for i := range lessons {
				_ = store.Add(lessons[i])
			}

			stats, err := store.Check()
			if err != nil {
				t.Logf("Check() error: %v", err)
				return false
			}

			if stats.Count > MaxRepoLessons {
				t.Logf("Count %d exceeds MaxRepoLessons %d", stats.Count, MaxRepoLessons)
				return false
			}

			return true
		},
		genUniqueLessonSlice(30),
	))

	properties.TestingRun(t)
}

// genUniqueLessonSetForCapacity generates a fixed-size array of 26 valid lessons with unique titles.
func genUniqueLessonSetForCapacity() gopter.Gen {
	return gen.SliceOfN(26, genCompactValidLesson()).Map(func(lessons []Lesson) [26]Lesson {
		var result [26]Lesson

		for i := 0; i < len(lessons) && i < 26; i++ {
			lessons[i].Title = lessons[i].Title + "_cap_" + itoa(i)
			result[i] = lessons[i]
		}

		return result
	})
}

// genUniqueLessonSlice generates a slice of valid lessons with unique titles.
func genUniqueLessonSlice(count int) gopter.Gen {
	return gen.SliceOfN(count, genCompactValidLesson()).Map(func(lessons []Lesson) []Lesson {
		for i := range lessons {
			lessons[i].Title = lessons[i].Title + "_slice_" + itoa(i)
		}

		return lessons
	})
}

// genCompactValidLesson generates valid Lesson objects with minimal content.
// This ensures we can add MaxRepoLessons without hitting the file size limit.
func genCompactValidLesson() gopter.Gen {
	maxTitleForCapacity := 30

	return gopter.CombineGens(
		genCompactAlphaString(1, maxTitleForCapacity),
		genCompactAlphaString(5, 30),
		genCompactAlphaString(5, 30),
		genCompactFixSteps(),
		genCompactFiles(),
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

// genCompactAlphaString generates short alphanumeric strings within length bounds.
func genCompactAlphaString(minLen, maxLen int) gopter.Gen {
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

// genCompactFixSteps generates 1-2 short fix steps.
func genCompactFixSteps() gopter.Gen {
	return gen.IntRange(1, 2).FlatMap(
		func(count interface{}) gopter.Gen {
			numSteps := count.(int)
			return gen.SliceOfN(numSteps, genCompactAlphaString(3, 20))
		},
		reflect.TypeOf([]string{}),
	)
}

// genCompactFiles generates 0-2 short file paths.
func genCompactFiles() gopter.Gen {
	return gen.IntRange(0, 2).FlatMap(
		func(count interface{}) gopter.Gen {
			numFiles := count.(int)
			if numFiles == 0 {
				return gen.Const([]string{})
			}

			return gen.SliceOfN(numFiles, genCompactAlphaString(3, 15))
		},
		reflect.TypeOf([]string{}),
	)
}

// **Feature: operational-memory, Property 8: Lesson Duplicate Rejection**
// **Validates: Requirements 4.6**
//
// Property: For any Lesson with a title that already exists in the LessonStore,
// Add() SHALL return a duplicate error without modifying the existing lesson.
func TestLessonDuplicateRejection(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Duplicate lesson is rejected with ErrDuplicate", prop.ForAll(
		func(original Lesson, modified Lesson) bool {
			return verifyDuplicateRejection(t, original, modified)
		},
		genCompactValidLesson(),
		genCompactValidLesson(),
	))

	properties.TestingRun(t)
}

// verifyDuplicateRejection tests that adding a lesson with the same title is rejected.
func verifyDuplicateRejection(t *testing.T, original, modified Lesson) bool {
	t.Helper()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	// Add the original lesson
	if err := store.Add(original); err != nil {
		t.Logf("Failed to add original lesson: %v", err)
		return false
	}

	// Create a duplicate with the same title but different content
	duplicate := modified
	duplicate.Title = original.Title

	// Attempt to add the duplicate
	err := store.Add(duplicate)
	if err == nil {
		t.Log("Add() should have returned an error for duplicate title")
		return false
	}

	// Verify it's an ErrDuplicate
	dupErr, ok := err.(*ErrDuplicate)
	if !ok {
		t.Logf("Expected *ErrDuplicate, got %T: %v", err, err)
		return false
	}

	if dupErr.Title != original.Title {
		t.Logf("ErrDuplicate.Title = %q, want %q", dupErr.Title, original.Title)
		return false
	}

	// Verify the store still contains only one lesson
	lessons, err := store.List()
	if err != nil {
		t.Logf("List() error: %v", err)
		return false
	}

	if len(lessons) != 1 {
		t.Logf("Expected 1 lesson, got %d", len(lessons))
		return false
	}

	// Verify the original lesson was not modified
	if !lessonsEqual(lessons[0], original) {
		t.Log("Original lesson was modified after duplicate rejection")
		return false
	}

	return true
}

// lessonsEqual compares two lessons for equality.
func lessonsEqual(a, b Lesson) bool {
	if a.Title != b.Title {
		return false
	}

	if a.Symptom != b.Symptom {
		return false
	}

	if a.RootCause != b.RootCause {
		return false
	}

	if len(a.Fix) != len(b.Fix) {
		return false
	}

	for i := range a.Fix {
		if a.Fix[i] != b.Fix[i] {
			return false
		}
	}

	if len(a.Files) != len(b.Files) {
		return false
	}

	for i := range a.Files {
		if a.Files[i] != b.Files[i] {
			return false
		}
	}

	return true
}

// TestDuplicateRejectionPreservesOriginal verifies that the original lesson
// is preserved exactly when a duplicate is rejected.
func TestDuplicateRejectionPreservesOriginal(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	properties.Property("Original lesson unchanged after duplicate rejection", prop.ForAll(
		func(original Lesson) bool {
			return verifyOriginalPreserved(t, original)
		},
		genCompactValidLesson(),
	))

	properties.TestingRun(t)
}

// verifyOriginalPreserved tests that the original lesson is unchanged after duplicate rejection.
func verifyOriginalPreserved(t *testing.T, original Lesson) bool {
	t.Helper()

	tmpDir := t.TempDir()
	store := NewFileLessonStore(tmpDir)

	// Add the original lesson
	if err := store.Add(original); err != nil {
		t.Logf("Failed to add original lesson: %v", err)
		return false
	}

	// Create a duplicate with different content but same title
	duplicate := Lesson{
		Title:     original.Title,
		Symptom:   "Different symptom",
		RootCause: "Different root cause",
		Fix:       []string{"Different fix step"},
		Files:     []string{"different_file.go"},
	}

	// Attempt to add the duplicate (should fail)
	_ = store.Add(duplicate)

	// Retrieve and verify the original is unchanged
	lessons, err := store.List()
	if err != nil {
		t.Logf("List() error: %v", err)
		return false
	}

	if len(lessons) != 1 {
		t.Logf("Expected 1 lesson, got %d", len(lessons))
		return false
	}

	// Verify all fields match the original
	stored := lessons[0]
	if stored.Title != original.Title {
		t.Logf("Title changed: got %q, want %q", stored.Title, original.Title)
		return false
	}

	if stored.Symptom != original.Symptom {
		t.Logf("Symptom changed: got %q, want %q", stored.Symptom, original.Symptom)
		return false
	}

	if stored.RootCause != original.RootCause {
		t.Logf("RootCause changed: got %q, want %q", stored.RootCause, original.RootCause)
		return false
	}

	if len(stored.Fix) != len(original.Fix) {
		t.Logf("Fix length changed: got %d, want %d", len(stored.Fix), len(original.Fix))
		return false
	}

	for i := range original.Fix {
		if stored.Fix[i] != original.Fix[i] {
			t.Logf("Fix[%d] changed: got %q, want %q", i, stored.Fix[i], original.Fix[i])
			return false
		}
	}

	if len(stored.Files) != len(original.Files) {
		t.Logf("Files length changed: got %d, want %d", len(stored.Files), len(original.Files))
		return false
	}

	for i := range original.Files {
		if stored.Files[i] != original.Files[i] {
			t.Logf("Files[%d] changed: got %q, want %q", i, stored.Files[i], original.Files[i])
			return false
		}
	}

	return true
}
