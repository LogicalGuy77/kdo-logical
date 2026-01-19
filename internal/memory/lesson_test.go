package memory

import (
	"strings"
	"testing"
)

func TestLessonValidate_ValidLessonWithAllFields(t *testing.T) {
	t.Parallel()

	lesson := Lesson{
		Title:     "Docker build fails on M1",
		Symptom:   "exec format error when running container",
		RootCause: "Base image doesn't support ARM64",
		Fix:       []string{"Add --platform linux/amd64 to build command"},
		Files:     []string{"Dockerfile"},
	}

	if err := lesson.Validate(); err != nil {
		t.Errorf("Validate() unexpected error = %v", err)
	}
}

func TestLessonValidate_ValidLessonWithMinimalFields(t *testing.T) {
	t.Parallel()

	lesson := Lesson{
		Title:     "Test lesson",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Fix step 1"},
	}

	if err := lesson.Validate(); err != nil {
		t.Errorf("Validate() unexpected error = %v", err)
	}
}

func TestLessonValidate_ValidLessonWithMultipleFixSteps(t *testing.T) {
	t.Parallel()

	lesson := Lesson{
		Title:     "Complex issue",
		Symptom:   "Multiple symptoms",
		RootCause: "Complex root cause",
		Fix:       []string{"Step 1", "Step 2", "Step 3"},
		Files:     []string{"file1.go", "file2.go"},
	}

	if err := lesson.Validate(); err != nil {
		t.Errorf("Validate() unexpected error = %v", err)
	}
}

func TestLessonValidate_TitleConstraints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		title   string
		wantErr bool
	}{
		{"empty title", "", true},
		{"title too long", strings.Repeat("a", 201), true},
		{"title at max length", strings.Repeat("a", 200), false},
		{"valid title", "Docker build fails", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			lesson := validLesson()
			lesson.Title = tt.title
			err := lesson.Validate()
			assertLessonValidationResult(t, err, tt.wantErr, "title")
		})
	}
}

func TestLessonValidate_SymptomConstraints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		symptom string
		wantErr bool
	}{
		{"empty symptom", "", true},
		{"symptom too long", strings.Repeat("a", 501), true},
		{"symptom at max length", strings.Repeat("a", 500), false},
		{"valid symptom", "exec format error", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			lesson := validLesson()
			lesson.Symptom = tt.symptom
			err := lesson.Validate()
			assertLessonValidationResult(t, err, tt.wantErr, "symptom")
		})
	}
}

func TestLessonValidate_RootCauseConstraints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		rootCause string
		wantErr   bool
	}{
		{"empty rootCause", "", true},
		{"rootCause too long", strings.Repeat("a", 301), true},
		{"rootCause at max length", strings.Repeat("a", 300), false},
		{"valid rootCause", "ARM64 incompatibility", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			lesson := validLesson()
			lesson.RootCause = tt.rootCause
			err := lesson.Validate()
			assertLessonValidationResult(t, err, tt.wantErr, "rootCause")
		})
	}
}

func TestLessonValidate_FixConstraints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		fix     []string
		wantErr bool
	}{
		{"empty fix", []string{}, true},
		{"too many fix steps", []string{"1", "2", "3", "4", "5", "6", "7"}, true},
		{"fix at max count", []string{"1", "2", "3", "4", "5", "6"}, false},
		{"fix item too long", []string{strings.Repeat("a", 201)}, true},
		{"fix item at max length", []string{strings.Repeat("a", 200)}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			lesson := validLesson()
			lesson.Fix = tt.fix
			err := lesson.Validate()
			assertLessonValidationResult(t, err, tt.wantErr, "fix")
		})
	}
}

func TestLessonValidate_FilesConstraints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		files   []string
		wantErr bool
	}{
		{"too many files", makeLessonStrings(11), true},
		{"files at max count", makeLessonStrings(10), false},
		{"empty files", []string{}, false},
		{"nil files", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			lesson := validLesson()
			lesson.Files = tt.files
			err := lesson.Validate()
			assertLessonValidationResult(t, err, tt.wantErr, "files")
		})
	}
}

func TestLessonValidate_WordCountWithinLimit(t *testing.T) {
	t.Parallel()

	lesson := Lesson{
		Title:     "Short title",
		Symptom:   "Short symptom",
		RootCause: "Short cause",
		Fix:       []string{"Short fix"},
	}

	if err := lesson.Validate(); err != nil {
		t.Errorf("Validate() unexpected error = %v", err)
	}
}

func TestLessonValidate_WordCountExceedsLimit(t *testing.T) {
	t.Parallel()

	lesson := lessonExceedingWordLimit()

	err := lesson.Validate()
	assertLessonValidationResult(t, err, true, "content")
}

func TestLessonValidate_WordCountAtLimit(t *testing.T) {
	t.Parallel()

	lesson := lessonAtWordLimit()

	if err := lesson.Validate(); err != nil {
		t.Errorf("Validate() unexpected error = %v", err)
	}
}

func TestLessonWordCount_SimpleLessonCount(t *testing.T) {
	t.Parallel()

	lesson := Lesson{
		Title:     "Two words",
		Symptom:   "Three more words",
		RootCause: "Four words here now",
		Fix:       []string{"Five words in this step"},
	}

	if got := lesson.WordCount(); got != 14 {
		t.Errorf("WordCount() = %d, want 14", got)
	}
}

func TestLessonWordCount_LessonWithFiles(t *testing.T) {
	t.Parallel()

	lesson := Lesson{
		Title:     "One",
		Symptom:   "Two",
		RootCause: "Three",
		Fix:       []string{"Four"},
		Files:     []string{"file.go", "another.go"},
	}

	if got := lesson.WordCount(); got != 6 {
		t.Errorf("WordCount() = %d, want 6", got)
	}
}

func TestLessonWordCount_EmptyStrings(t *testing.T) {
	t.Parallel()

	lesson := Lesson{
		Title:     "",
		Symptom:   "",
		RootCause: "",
		Fix:       []string{},
	}

	if got := lesson.WordCount(); got != 0 {
		t.Errorf("WordCount() = %d, want 0", got)
	}
}

func TestLessonWordCount_MultipleFixSteps(t *testing.T) {
	t.Parallel()

	lesson := Lesson{
		Title:     "Title",
		Symptom:   "Symptom",
		RootCause: "Cause",
		Fix:       []string{"Step one", "Step two", "Step three"},
	}

	if got := lesson.WordCount(); got != 9 {
		t.Errorf("WordCount() = %d, want 9", got)
	}
}

func TestCountWords(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  int
	}{
		{"", 0},
		{"word", 1},
		{"two words", 2},
		{"  multiple   spaces  ", 2},
		{"tabs\tand\nnewlines", 3},
		{"one two three four five", 5},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			if got := countWords(tt.input); got != tt.want {
				t.Errorf("countWords(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestLessonEqual_IdenticalLessons(t *testing.T) {
	t.Parallel()

	a := Lesson{
		Title:     "Test",
		Symptom:   "Symptom",
		RootCause: "Cause",
		Fix:       []string{"Step 1"},
		Files:     []string{"file.go"},
	}
	b := a

	if !a.Equal(b) {
		t.Error("Equal() = false for identical lessons")
	}
}

func TestLessonEqual_DifferentFields(t *testing.T) {
	t.Parallel()

	base := baseLessonForEquality()

	tests := []struct {
		name   string
		modify func(*Lesson)
	}{
		{"different title", func(l *Lesson) { l.Title = "Different" }},
		{"different symptom", func(l *Lesson) { l.Symptom = "Different" }},
		{"different rootCause", func(l *Lesson) { l.RootCause = "Different" }},
		{"different fix", func(l *Lesson) { l.Fix = []string{"Different"} }},
		{"different fix length", func(l *Lesson) { l.Fix = []string{"1", "2"} }},
		{"different files", func(l *Lesson) { l.Files = []string{"different.go"} }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			modified := base
			tt.modify(&modified)
			if base.Equal(modified) {
				t.Error("Equal() = true for different lessons")
			}
		})
	}
}

func TestLessonEqual_EmptySlices(t *testing.T) {
	t.Parallel()

	withNil := Lesson{
		Title:     "Test",
		Symptom:   "Symptom",
		RootCause: "Cause",
		Fix:       []string{"Step 1"},
		Files:     nil,
	}
	withEmpty := Lesson{
		Title:     "Test",
		Symptom:   "Symptom",
		RootCause: "Cause",
		Fix:       []string{"Step 1"},
		Files:     []string{},
	}

	if !withNil.Equal(withEmpty) {
		t.Error("Equal() = false for nil vs empty slices")
	}
}

// validLesson returns a valid Lesson for testing modifications.
func validLesson() Lesson {
	return Lesson{
		Title:     "Test lesson",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		Fix:       []string{"Fix step 1"},
	}
}

// baseLessonForEquality returns a base lesson for equality tests.
func baseLessonForEquality() Lesson {
	return Lesson{
		Title:     "Test",
		Symptom:   "Symptom",
		RootCause: "Cause",
		Fix:       []string{"Step 1"},
		Files:     []string{"file.go"},
	}
}

// lessonExceedingWordLimit returns a lesson that exceeds the word limit.
func lessonExceedingWordLimit() Lesson {
	return Lesson{
		Title:     "a b c d e f g h i j k l m n o p q r s t",
		Symptom:   "a b c d e f g h i j k l m n o p q r s t u v w x y z a b c d e f g h i j k l m n o p q r s t u v w x",
		RootCause: "a b c d e f g h i j k l m n o p q r s t u v w x y z a b c d e f g h i j k l m n o p q r s t u v w x",
		Fix: []string{
			"a b c d e f g h i j k l m n o p q r s t",
			"a b c d e f g h i j k l m n o p q r s t",
			"a b c d e f g h i j k l m n o p q r s t",
			"a b c d e f g h i j k l m n o p q r s t",
			"a b c d e f g h i j",
		},
	}
}

// lessonAtWordLimit returns a lesson exactly at the word limit.
func lessonAtWordLimit() Lesson {
	return Lesson{
		Title:     "a b c d e f g h i j k l m n o p q r s t",
		Symptom:   "a b c d e f g h i j k l m n o p q r s t u v w x y z a b c d e f g h i j k l m n o p q r s t u v w x",
		RootCause: "a b c d e f g h i j k l m n o p q r s t u v w x y z a b c d e f g h i j k l m n o p q r s t u v w x",
		Fix: []string{
			"a b c d e f g h i j k l m n o p q r s t",
			"a b c d e f g h i j k l m n o p q r s t",
			"a b c d e f g h i j k l m n o p q r s t",
			"a b c d e f g h i j k l m n o p q r s t",
		},
	}
}

// makeLessonStrings creates a slice of n numbered strings.
func makeLessonStrings(n int) []string {
	result := make([]string, n)
	for i := range result {
		result[i] = itoa(i + 1)
	}
	return result
}

// assertLessonValidationResult checks validation error expectations.
func assertLessonValidationResult(t *testing.T, err error, wantErr bool, field string) {
	t.Helper()

	if (err != nil) != wantErr {
		t.Errorf("Validate() error = %v, wantErr %v", err, wantErr)
	}

	if wantErr && err != nil && !strings.Contains(err.Error(), field) {
		t.Errorf("Validate() error = %v, want error containing %q", err, field)
	}
}
