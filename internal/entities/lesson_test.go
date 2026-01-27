package entities

import (
	"strings"
	"testing"
)

func TestLesson_Validate_ValidLesson(t *testing.T) {
	t.Parallel()

	lesson := &Lesson{
		Title:     "Test Lesson",
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		Fix:       []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go", "file2.go"},
	}

	if err := lesson.Validate(); err != nil {
		t.Errorf("Validate() error = %v, want nil", err)
	}
}

func TestLesson_Validate_MinimalValidLesson(t *testing.T) {
	t.Parallel()

	lesson := &Lesson{
		Title:     "T",
		Symptom:   "S",
		RootCause: "R",
		Fix:       []string{"F"},
	}

	if err := lesson.Validate(); err != nil {
		t.Errorf("Validate() error = %v, want nil", err)
	}
}

func TestLesson_Validate_Title(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		title       string
		wantErr     bool
		errField    string
		errContains string
	}{
		{
			name:    "valid title",
			title:   "Valid Title",
			wantErr: false,
		},
		{
			name:        "empty title",
			title:       "",
			wantErr:     true,
			errField:    "title",
			errContains: "cannot be empty",
		},
		{
			name:    "title at max length",
			title:   strings.Repeat("a", MaxTitleLength),
			wantErr: false,
		},
		{
			name:        "title exceeds max length",
			title:       strings.Repeat("a", MaxTitleLength+1),
			wantErr:     true,
			errField:    "title",
			errContains: "exceeds maximum length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			lesson := &Lesson{
				Title:     tt.title,
				Symptom:   "Valid symptom",
				RootCause: "Valid root cause",
				Fix:       []string{"Valid fix"},
			}

			err := lesson.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				valErr, ok := err.(*ValidationError)
				if !ok {
					t.Errorf("Validate() error type = %T, want *ValidationError", err)
					return
				}
				if valErr.Field != tt.errField {
					t.Errorf("ValidationError.Field = %q, want %q", valErr.Field, tt.errField)
				}
				if !strings.Contains(valErr.Message, tt.errContains) {
					t.Errorf("ValidationError.Message = %q, want to contain %q", valErr.Message, tt.errContains)
				}
			}
		})
	}
}

func TestLesson_Validate_Symptom(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		symptom     string
		wantErr     bool
		errField    string
		errContains string
	}{
		{
			name:    "valid symptom",
			symptom: "Valid symptom description",
			wantErr: false,
		},
		{
			name:        "empty symptom",
			symptom:     "",
			wantErr:     true,
			errField:    "symptom",
			errContains: "cannot be empty",
		},
		{
			name:    "symptom at max length",
			symptom: strings.Repeat("a", MaxSymptomLength),
			wantErr: false,
		},
		{
			name:        "symptom exceeds max length",
			symptom:     strings.Repeat("a", MaxSymptomLength+1),
			wantErr:     true,
			errField:    "symptom",
			errContains: "exceeds maximum length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			lesson := &Lesson{
				Title:     "Valid Title",
				Symptom:   tt.symptom,
				RootCause: "Valid root cause",
				Fix:       []string{"Valid fix"},
			}

			err := lesson.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				valErr, ok := err.(*ValidationError)
				if !ok {
					t.Errorf("Validate() error type = %T, want *ValidationError", err)
					return
				}
				if valErr.Field != tt.errField {
					t.Errorf("ValidationError.Field = %q, want %q", valErr.Field, tt.errField)
				}
				if !strings.Contains(valErr.Message, tt.errContains) {
					t.Errorf("ValidationError.Message = %q, want to contain %q", valErr.Message, tt.errContains)
				}
			}
		})
	}
}

func TestLesson_Validate_RootCause(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		rootCause   string
		wantErr     bool
		errField    string
		errContains string
	}{
		{
			name:      "valid root cause",
			rootCause: "Valid root cause description",
			wantErr:   false,
		},
		{
			name:        "empty root cause",
			rootCause:   "",
			wantErr:     true,
			errField:    "rootCause",
			errContains: "cannot be empty",
		},
		{
			name:      "root cause at max length",
			rootCause: strings.Repeat("a", MaxRootCauseLength),
			wantErr:   false,
		},
		{
			name:        "root cause exceeds max length",
			rootCause:   strings.Repeat("a", MaxRootCauseLength+1),
			wantErr:     true,
			errField:    "rootCause",
			errContains: "exceeds maximum length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			lesson := &Lesson{
				Title:     "Valid Title",
				Symptom:   "Valid symptom",
				RootCause: tt.rootCause,
				Fix:       []string{"Valid fix"},
			}

			err := lesson.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				valErr, ok := err.(*ValidationError)
				if !ok {
					t.Errorf("Validate() error type = %T, want *ValidationError", err)
					return
				}
				if valErr.Field != tt.errField {
					t.Errorf("ValidationError.Field = %q, want %q", valErr.Field, tt.errField)
				}
				if !strings.Contains(valErr.Message, tt.errContains) {
					t.Errorf("ValidationError.Message = %q, want to contain %q", valErr.Message, tt.errContains)
				}
			}
		})
	}
}

func TestLesson_Validate_Fix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		fix         []string
		wantErr     bool
		errField    string
		errContains string
	}{
		{
			name:    "valid single fix step",
			fix:     []string{"Step 1"},
			wantErr: false,
		},
		{
			name:    "valid multiple fix steps",
			fix:     []string{"Step 1", "Step 2", "Step 3"},
			wantErr: false,
		},
		{
			name:    "valid max fix steps",
			fix:     []string{"1", "2", "3", "4", "5", "6"},
			wantErr: false,
		},
		{
			name:        "empty fix slice",
			fix:         []string{},
			wantErr:     true,
			errField:    "fix",
			errContains: "must contain at least one step",
		},
		{
			name:        "nil fix slice",
			fix:         nil,
			wantErr:     true,
			errField:    "fix",
			errContains: "must contain at least one step",
		},
		{
			name:        "exceeds max fix steps",
			fix:         []string{"1", "2", "3", "4", "5", "6", "7"},
			wantErr:     true,
			errField:    "fix",
			errContains: "exceeds maximum of 6 items",
		},
		{
			name:    "fix step at max length",
			fix:     []string{strings.Repeat("a", MaxFixStepLength)},
			wantErr: false,
		},
		{
			name:        "fix step exceeds max length",
			fix:         []string{strings.Repeat("a", MaxFixStepLength+1)},
			wantErr:     true,
			errField:    "fix",
			errContains: "item 1 exceeds maximum length",
		},
		{
			name:        "second fix step exceeds max length",
			fix:         []string{"Valid step", strings.Repeat("a", MaxFixStepLength+1)},
			wantErr:     true,
			errField:    "fix",
			errContains: "item 2 exceeds maximum length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			lesson := &Lesson{
				Title:     "Valid Title",
				Symptom:   "Valid symptom",
				RootCause: "Valid root cause",
				Fix:       tt.fix,
			}

			err := lesson.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				valErr, ok := err.(*ValidationError)
				if !ok {
					t.Errorf("Validate() error type = %T, want *ValidationError", err)
					return
				}
				if valErr.Field != tt.errField {
					t.Errorf("ValidationError.Field = %q, want %q", valErr.Field, tt.errField)
				}
				if !strings.Contains(valErr.Message, tt.errContains) {
					t.Errorf("ValidationError.Message = %q, want to contain %q", valErr.Message, tt.errContains)
				}
			}
		})
	}
}

func TestLesson_Validate_Files(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		files       []string
		wantErr     bool
		errField    string
		errContains string
	}{
		{
			name:    "valid empty files",
			files:   []string{},
			wantErr: false,
		},
		{
			name:    "valid nil files",
			files:   nil,
			wantErr: false,
		},
		{
			name:    "valid single file",
			files:   []string{"file.go"},
			wantErr: false,
		},
		{
			name:    "valid max files",
			files:   []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"},
			wantErr: false,
		},
		{
			name:        "exceeds max files",
			files:       []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"},
			wantErr:     true,
			errField:    "files",
			errContains: "exceeds maximum of 10 items",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			lesson := &Lesson{
				Title:     "Valid Title",
				Symptom:   "Valid symptom",
				RootCause: "Valid root cause",
				Fix:       []string{"Valid fix"},
				Files:     tt.files,
			}

			err := lesson.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				valErr, ok := err.(*ValidationError)
				if !ok {
					t.Errorf("Validate() error type = %T, want *ValidationError", err)
					return
				}
				if valErr.Field != tt.errField {
					t.Errorf("ValidationError.Field = %q, want %q", valErr.Field, tt.errField)
				}
				if !strings.Contains(valErr.Message, tt.errContains) {
					t.Errorf("ValidationError.Message = %q, want to contain %q", valErr.Message, tt.errContains)
				}
			}
		})
	}
}

func TestLesson_Validate_WordCount(t *testing.T) {
	t.Parallel()

	// Create a lesson that exceeds word count limit
	// MaxLessonWords is 200, so we need more than 200 words total
	// We need to distribute words across fields to stay within individual field limits
	// Title: 200 chars, Symptom: 500 chars, RootCause: 300 chars, Fix: 6 items x 200 chars
	// Use short words to maximize word count within character limits

	// Each "a " is 2 chars, so we can fit ~100 words in title (200 chars)
	// ~250 words in symptom (500 chars), ~150 words in rootCause (300 chars)
	title := strings.TrimSpace(strings.Repeat("a ", 50))     // 50 words, 99 chars
	symptom := strings.TrimSpace(strings.Repeat("b ", 100))  // 100 words, 199 chars
	rootCause := strings.TrimSpace(strings.Repeat("c ", 60)) // 60 words, 119 chars
	// Total so far: 210 words, which exceeds MaxLessonWords (200)

	lesson := &Lesson{
		Title:     title,
		Symptom:   symptom,
		RootCause: rootCause,
		Fix:       []string{"fix"},
	}

	err := lesson.Validate()
	if err == nil {
		t.Error("Validate() error = nil, want ValidationError for word count")
		return
	}

	valErr, ok := err.(*ValidationError)
	if !ok {
		t.Errorf("Validate() error type = %T, want *ValidationError", err)
		return
	}

	if valErr.Field != "content" {
		t.Errorf("ValidationError.Field = %q, want %q", valErr.Field, "content")
	}

	if !strings.Contains(valErr.Message, "200 words") {
		t.Errorf("ValidationError.Message = %q, want to contain %q", valErr.Message, "200 words")
	}
}

func TestLesson_WordCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		lesson   *Lesson
		expected int
	}{
		{
			name: "empty lesson",
			lesson: &Lesson{
				Title:     "",
				Symptom:   "",
				RootCause: "",
				Fix:       nil,
				Files:     nil,
			},
			expected: 0,
		},
		{
			name: "single word in each field",
			lesson: &Lesson{
				Title:     "Title",
				Symptom:   "Symptom",
				RootCause: "Cause",
				Fix:       []string{"Fix"},
				Files:     []string{"file.go"},
			},
			expected: 5,
		},
		{
			name: "multiple words in each field",
			lesson: &Lesson{
				Title:     "This is a title",                              // 4 words
				Symptom:   "This is a symptom description",                // 5 words
				RootCause: "This is the root cause",                       // 5 words
				Fix:       []string{"Step one", "Step two"},               // 2 + 2 = 4 words
				Files:     []string{"path/to/file.go", "another/file.go"}, // 1 + 1 = 2 words (paths are single tokens)
			},
			expected: 20,
		},
		{
			name: "whitespace handling",
			lesson: &Lesson{
				Title:     "  Title  with   spaces  ", // 3 words
				Symptom:   "\tTabbed\twords\t",        // 2 words
				RootCause: "\nNewline\nwords\n",       // 2 words
				Fix:       []string{"  spaced  "},     // 1 word
				Files:     nil,
			},
			expected: 8,
		},
		{
			name: "empty fix and files",
			lesson: &Lesson{
				Title:     "Title",
				Symptom:   "Symptom",
				RootCause: "Cause",
				Fix:       []string{},
				Files:     []string{},
			},
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.lesson.WordCount(); got != tt.expected {
				t.Errorf("WordCount() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestLesson_Equal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		lesson   *Lesson
		other    *Lesson
		expected bool
	}{
		{
			name:     "both nil returns true",
			lesson:   nil,
			other:    nil,
			expected: true,
		},
		{
			name:     "first nil returns false",
			lesson:   nil,
			other:    &Lesson{Title: "test"},
			expected: false,
		},
		{
			name:     "second nil returns false",
			lesson:   &Lesson{Title: "test"},
			other:    nil,
			expected: false,
		},
		{
			name: "identical lessons returns true",
			lesson: &Lesson{
				Title:     "Test Lesson",
				Symptom:   "Test symptom",
				RootCause: "Test cause",
				Fix:       []string{"Step 1", "Step 2"},
				Files:     []string{"file1.go", "file2.go"},
			},
			other: &Lesson{
				Title:     "Test Lesson",
				Symptom:   "Test symptom",
				RootCause: "Test cause",
				Fix:       []string{"Step 1", "Step 2"},
				Files:     []string{"file1.go", "file2.go"},
			},
			expected: true,
		},
		{
			name: "different title returns false",
			lesson: &Lesson{
				Title:     "Lesson A",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{"Same fix"},
			},
			other: &Lesson{
				Title:     "Lesson B",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{"Same fix"},
			},
			expected: false,
		},
		{
			name: "different symptom returns false",
			lesson: &Lesson{
				Title:     "Same title",
				Symptom:   "Symptom A",
				RootCause: "Same cause",
				Fix:       []string{"Same fix"},
			},
			other: &Lesson{
				Title:     "Same title",
				Symptom:   "Symptom B",
				RootCause: "Same cause",
				Fix:       []string{"Same fix"},
			},
			expected: false,
		},
		{
			name: "different root cause returns false",
			lesson: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Cause A",
				Fix:       []string{"Same fix"},
			},
			other: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Cause B",
				Fix:       []string{"Same fix"},
			},
			expected: false,
		},
		{
			name: "different fix steps returns false",
			lesson: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{"Step A"},
			},
			other: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{"Step B"},
			},
			expected: false,
		},
		{
			name: "different fix count returns false",
			lesson: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{"Step 1"},
			},
			other: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{"Step 1", "Step 2"},
			},
			expected: false,
		},
		{
			name: "different files returns false",
			lesson: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{"Same fix"},
				Files:     []string{"file1.go"},
			},
			other: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{"Same fix"},
				Files:     []string{"file2.go"},
			},
			expected: false,
		},
		{
			name: "both empty fix and files returns true",
			lesson: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{},
				Files:     []string{},
			},
			other: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{},
				Files:     []string{},
			},
			expected: true,
		},
		{
			name: "nil vs empty slices returns true",
			lesson: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       nil,
				Files:     nil,
			},
			other: &Lesson{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				Fix:       []string{},
				Files:     []string{},
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.lesson.Equal(tt.other); got != tt.expected {
				t.Errorf("Equal() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestCountWords(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"empty string", "", 0},
		{"single word", "word", 1},
		{"multiple words", "one two three", 3},
		{"leading spaces", "   word", 1},
		{"trailing spaces", "word   ", 1},
		{"multiple spaces between", "one   two   three", 3},
		{"tabs", "one\ttwo\tthree", 3},
		{"newlines", "one\ntwo\nthree", 3},
		{"mixed whitespace", "  one\t two \n three  ", 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := countWords(tt.input); got != tt.expected {
				t.Errorf("countWords(%q) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestStringSlicesEqual(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		a        []string
		b        []string
		expected bool
	}{
		{"both nil", nil, nil, true},
		{"both empty", []string{}, []string{}, true},
		{"nil and empty", nil, []string{}, true},
		{"same single element", []string{"a"}, []string{"a"}, true},
		{"same multiple elements", []string{"a", "b", "c"}, []string{"a", "b", "c"}, true},
		{"different length", []string{"a"}, []string{"a", "b"}, false},
		{"different content", []string{"a"}, []string{"b"}, false},
		{"different order", []string{"a", "b"}, []string{"b", "a"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := stringSlicesEqual(tt.a, tt.b); got != tt.expected {
				t.Errorf("stringSlicesEqual(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.expected)
			}
		})
	}
}

func TestItoa(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    int
		expected string
	}{
		{"zero", 0, "0"},
		{"positive single digit", 5, "5"},
		{"positive multi digit", 123, "123"},
		{"negative single digit", -5, "-5"},
		{"negative multi digit", -123, "-123"},
		{"large number", 999999, "999999"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := itoa(tt.input); got != tt.expected {
				t.Errorf("itoa(%d) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestLesson_Validate_ValidationOrder(t *testing.T) {
	t.Parallel()

	// Test that validation happens in the correct order:
	// title -> symptom -> rootCause -> fix -> files -> wordCount

	tests := []struct {
		name        string
		lesson      *Lesson
		expectedErr string
		expectedMsg string
	}{
		{
			name: "title error comes first",
			lesson: &Lesson{
				Title:     "",
				Symptom:   "",
				RootCause: "",
				Fix:       nil,
			},
			expectedErr: "title",
			expectedMsg: "cannot be empty",
		},
		{
			name: "symptom error after valid title",
			lesson: &Lesson{
				Title:     "Valid",
				Symptom:   "",
				RootCause: "",
				Fix:       nil,
			},
			expectedErr: "symptom",
			expectedMsg: "cannot be empty",
		},
		{
			name: "rootCause error after valid title and symptom",
			lesson: &Lesson{
				Title:     "Valid",
				Symptom:   "Valid",
				RootCause: "",
				Fix:       nil,
			},
			expectedErr: "rootCause",
			expectedMsg: "cannot be empty",
		},
		{
			name: "fix error after valid title, symptom, and rootCause",
			lesson: &Lesson{
				Title:     "Valid",
				Symptom:   "Valid",
				RootCause: "Valid",
				Fix:       nil,
			},
			expectedErr: "fix",
			expectedMsg: "must contain at least one step",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.lesson.Validate()
			if err == nil {
				t.Error("Validate() error = nil, want error")
				return
			}

			valErr, ok := err.(*ValidationError)
			if !ok {
				t.Errorf("Validate() error type = %T, want *ValidationError", err)
				return
			}

			if valErr.Field != tt.expectedErr {
				t.Errorf("ValidationError.Field = %q, want %q", valErr.Field, tt.expectedErr)
			}

			if !strings.Contains(valErr.Message, tt.expectedMsg) {
				t.Errorf("ValidationError.Message = %q, want to contain %q", valErr.Message, tt.expectedMsg)
			}
		})
	}
}
