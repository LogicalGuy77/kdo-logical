package entities

import (
	"strings"
	"testing"
	"time"
)

func TestIssue_Validate_ValidIssue(t *testing.T) {
	t.Parallel()

	issue := &Issue{
		Title:     "Test Issue",
		Symptom:   "Test symptom description",
		RootCause: "Test root cause",
		FixSteps:  []string{"Step 1", "Step 2"},
		Files:     []string{"file1.go", "file2.go"},
		Commands:  []string{"go test ./..."},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := issue.Validate(); err != nil {
		t.Errorf("Validate() error = %v, want nil", err)
	}
}

func TestIssue_Validate_MinimalValidIssue(t *testing.T) {
	t.Parallel()

	issue := &Issue{
		Title:     "T",
		Symptom:   "S",
		RootCause: "R",
		FixSteps:  []string{"F"},
	}

	if err := issue.Validate(); err != nil {
		t.Errorf("Validate() error = %v, want nil", err)
	}
}

func TestIssue_Validate_Title(t *testing.T) {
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

			issue := &Issue{
				Title:     tt.title,
				Symptom:   "Valid symptom",
				RootCause: "Valid root cause",
				FixSteps:  []string{"Valid fix"},
			}

			err := issue.Validate()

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

func TestIssue_Validate_Symptom(t *testing.T) {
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

			issue := &Issue{
				Title:     "Valid Title",
				Symptom:   tt.symptom,
				RootCause: "Valid root cause",
				FixSteps:  []string{"Valid fix"},
			}

			err := issue.Validate()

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

func TestIssue_Validate_RootCause(t *testing.T) {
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

			issue := &Issue{
				Title:     "Valid Title",
				Symptom:   "Valid symptom",
				RootCause: tt.rootCause,
				FixSteps:  []string{"Valid fix"},
			}

			err := issue.Validate()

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

func TestIssue_Validate_FixSteps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		fixSteps    []string
		wantErr     bool
		errField    string
		errContains string
	}{
		{
			name:     "valid single fix step",
			fixSteps: []string{"Step 1"},
			wantErr:  false,
		},
		{
			name:     "valid multiple fix steps",
			fixSteps: []string{"Step 1", "Step 2", "Step 3"},
			wantErr:  false,
		},
		{
			name:     "valid max fix steps",
			fixSteps: []string{"1", "2", "3", "4", "5", "6"},
			wantErr:  false,
		},
		{
			name:        "empty fix steps slice",
			fixSteps:    []string{},
			wantErr:     true,
			errField:    "fixSteps",
			errContains: "must contain at least one step",
		},
		{
			name:        "nil fix steps slice",
			fixSteps:    nil,
			wantErr:     true,
			errField:    "fixSteps",
			errContains: "must contain at least one step",
		},
		{
			name:        "exceeds max fix steps",
			fixSteps:    []string{"1", "2", "3", "4", "5", "6", "7"},
			wantErr:     true,
			errField:    "fixSteps",
			errContains: "exceeds maximum of 6 items",
		},
		{
			name:     "fix step at max length",
			fixSteps: []string{strings.Repeat("a", MaxFixStepLength)},
			wantErr:  false,
		},
		{
			name:        "fix step exceeds max length",
			fixSteps:    []string{strings.Repeat("a", MaxFixStepLength+1)},
			wantErr:     true,
			errField:    "fixSteps",
			errContains: "item 1 exceeds maximum length",
		},
		{
			name:        "second fix step exceeds max length",
			fixSteps:    []string{"Valid step", strings.Repeat("a", MaxFixStepLength+1)},
			wantErr:     true,
			errField:    "fixSteps",
			errContains: "item 2 exceeds maximum length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			issue := &Issue{
				Title:     "Valid Title",
				Symptom:   "Valid symptom",
				RootCause: "Valid root cause",
				FixSteps:  tt.fixSteps,
			}

			err := issue.Validate()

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

func TestIssue_Validate_Files(t *testing.T) {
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

			issue := &Issue{
				Title:     "Valid Title",
				Symptom:   "Valid symptom",
				RootCause: "Valid root cause",
				FixSteps:  []string{"Valid fix"},
				Files:     tt.files,
			}

			err := issue.Validate()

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

func TestIssue_Validate_Commands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		commands    []string
		wantErr     bool
		errField    string
		errContains string
	}{
		{
			name:     "valid empty commands",
			commands: []string{},
			wantErr:  false,
		},
		{
			name:     "valid nil commands",
			commands: nil,
			wantErr:  false,
		},
		{
			name:     "valid single command",
			commands: []string{"go test ./..."},
			wantErr:  false,
		},
		{
			name:     "valid max commands",
			commands: []string{"1", "2", "3", "4", "5"},
			wantErr:  false,
		},
		{
			name:        "exceeds max commands",
			commands:    []string{"1", "2", "3", "4", "5", "6"},
			wantErr:     true,
			errField:    "commands",
			errContains: "exceeds maximum of 5 items",
		},
		{
			name:     "command at max length",
			commands: []string{strings.Repeat("a", MaxCommandLength)},
			wantErr:  false,
		},
		{
			name:        "command exceeds max length",
			commands:    []string{strings.Repeat("a", MaxCommandLength+1)},
			wantErr:     true,
			errField:    "commands",
			errContains: "item 1 exceeds maximum length",
		},
		{
			name:        "second command exceeds max length",
			commands:    []string{"valid", strings.Repeat("a", MaxCommandLength+1)},
			wantErr:     true,
			errField:    "commands",
			errContains: "item 2 exceeds maximum length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			issue := &Issue{
				Title:     "Valid Title",
				Symptom:   "Valid symptom",
				RootCause: "Valid root cause",
				FixSteps:  []string{"Valid fix"},
				Commands:  tt.commands,
			}

			err := issue.Validate()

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

func TestIssue_Validate_ValidationOrder(t *testing.T) {
	t.Parallel()

	// Test that validation happens in the correct order:
	// title -> symptom -> rootCause -> fixSteps -> files -> commands

	tests := []struct {
		name        string
		issue       *Issue
		expectedErr string
		expectedMsg string
	}{
		{
			name: "title error comes first",
			issue: &Issue{
				Title:     "",
				Symptom:   "",
				RootCause: "",
				FixSteps:  nil,
			},
			expectedErr: "title",
			expectedMsg: "cannot be empty",
		},
		{
			name: "symptom error after valid title",
			issue: &Issue{
				Title:     "Valid",
				Symptom:   "",
				RootCause: "",
				FixSteps:  nil,
			},
			expectedErr: "symptom",
			expectedMsg: "cannot be empty",
		},
		{
			name: "rootCause error after valid title and symptom",
			issue: &Issue{
				Title:     "Valid",
				Symptom:   "Valid",
				RootCause: "",
				FixSteps:  nil,
			},
			expectedErr: "rootCause",
			expectedMsg: "cannot be empty",
		},
		{
			name: "fixSteps error after valid title, symptom, and rootCause",
			issue: &Issue{
				Title:     "Valid",
				Symptom:   "Valid",
				RootCause: "Valid",
				FixSteps:  nil,
			},
			expectedErr: "fixSteps",
			expectedMsg: "must contain at least one step",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.issue.Validate()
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

func TestIssue_ToLesson(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		issue    *Issue
		expected Lesson
	}{
		{
			name: "converts all fields correctly",
			issue: &Issue{
				Title:     "Test Issue",
				Symptom:   "Test symptom",
				RootCause: "Test root cause",
				FixSteps:  []string{"Step 1", "Step 2"},
				Files:     []string{"file1.go", "file2.go"},
				Commands:  []string{"go test ./..."},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			expected: Lesson{
				Title:     "Test Issue",
				Symptom:   "Test symptom",
				RootCause: "Test root cause",
				Fix:       []string{"Step 1", "Step 2"},
				Files:     []string{"file1.go", "file2.go"},
			},
		},
		{
			name: "converts minimal issue",
			issue: &Issue{
				Title:     "Minimal",
				Symptom:   "S",
				RootCause: "R",
				FixSteps:  []string{"F"},
			},
			expected: Lesson{
				Title:     "Minimal",
				Symptom:   "S",
				RootCause: "R",
				Fix:       []string{"F"},
				Files:     nil,
			},
		},
		{
			name: "commands are not included in lesson",
			issue: &Issue{
				Title:     "With Commands",
				Symptom:   "Symptom",
				RootCause: "Cause",
				FixSteps:  []string{"Fix"},
				Commands:  []string{"cmd1", "cmd2", "cmd3"},
			},
			expected: Lesson{
				Title:     "With Commands",
				Symptom:   "Symptom",
				RootCause: "Cause",
				Fix:       []string{"Fix"},
				Files:     nil,
			},
		},
		{
			name: "timestamps are not included in lesson",
			issue: &Issue{
				Title:     "With Timestamps",
				Symptom:   "Symptom",
				RootCause: "Cause",
				FixSteps:  []string{"Fix"},
				CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				UpdatedAt: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
			},
			expected: Lesson{
				Title:     "With Timestamps",
				Symptom:   "Symptom",
				RootCause: "Cause",
				Fix:       []string{"Fix"},
				Files:     nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.issue.ToLesson()

			if !got.Equal(&tt.expected) {
				t.Errorf("ToLesson() = %+v, want %+v", got, tt.expected)
			}
		})
	}
}

func TestIssue_Equal(t *testing.T) {
	t.Parallel()

	now := time.Now()
	later := now.Add(time.Hour)

	tests := []struct {
		name     string
		issue    *Issue
		other    *Issue
		expected bool
	}{
		{
			name:     "both nil returns true",
			issue:    nil,
			other:    nil,
			expected: true,
		},
		{
			name:     "first nil returns false",
			issue:    nil,
			other:    &Issue{Title: "test"},
			expected: false,
		},
		{
			name:     "second nil returns false",
			issue:    &Issue{Title: "test"},
			other:    nil,
			expected: false,
		},
		{
			name: "identical issues returns true",
			issue: &Issue{
				Title:     "Test Issue",
				Symptom:   "Test symptom",
				RootCause: "Test cause",
				FixSteps:  []string{"Step 1", "Step 2"},
				Files:     []string{"file1.go", "file2.go"},
				Commands:  []string{"cmd1"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Test Issue",
				Symptom:   "Test symptom",
				RootCause: "Test cause",
				FixSteps:  []string{"Step 1", "Step 2"},
				Files:     []string{"file1.go", "file2.go"},
				Commands:  []string{"cmd1"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: true,
		},
		{
			name: "different title returns false",
			issue: &Issue{
				Title:     "Issue A",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Issue B",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different symptom returns false",
			issue: &Issue{
				Title:     "Same title",
				Symptom:   "Symptom A",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Same title",
				Symptom:   "Symptom B",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different root cause returns false",
			issue: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Cause A",
				FixSteps:  []string{"Same fix"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Cause B",
				FixSteps:  []string{"Same fix"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different fix steps returns false",
			issue: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Step A"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Step B"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different fix steps count returns false",
			issue: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Step 1"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Step 1", "Step 2"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different files returns false",
			issue: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				Files:     []string{"file1.go"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				Files:     []string{"file2.go"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different commands returns false",
			issue: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				Commands:  []string{"cmd1"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				Commands:  []string{"cmd2"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different createdAt returns false",
			issue: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				CreatedAt: later,
				UpdatedAt: now,
			},
			expected: false,
		},
		{
			name: "different updatedAt returns false",
			issue: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				CreatedAt: now,
				UpdatedAt: later,
			},
			expected: false,
		},
		{
			name: "both empty slices returns true",
			issue: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				Files:     []string{},
				Commands:  []string{},
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				Files:     []string{},
				Commands:  []string{},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: true,
		},
		{
			name: "nil vs empty slices returns true",
			issue: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				Files:     nil,
				Commands:  nil,
				CreatedAt: now,
				UpdatedAt: now,
			},
			other: &Issue{
				Title:     "Same title",
				Symptom:   "Same symptom",
				RootCause: "Same cause",
				FixSteps:  []string{"Same fix"},
				Files:     []string{},
				Commands:  []string{},
				CreatedAt: now,
				UpdatedAt: now,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.issue.Equal(tt.other); got != tt.expected {
				t.Errorf("Equal() = %v, want %v", got, tt.expected)
			}
		})
	}
}
