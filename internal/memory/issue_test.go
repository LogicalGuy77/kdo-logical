package memory

import (
	"strings"
	"testing"
	"time"
)

func TestIssueValidate_ValidIssues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		issue Issue
	}{
		{
			name: "valid issue with all fields",
			issue: Issue{
				Title:     "Docker build fails on M1",
				Symptom:   "exec format error when running container",
				RootCause: "Base image doesn't support ARM64",
				FixSteps:  []string{"Add --platform linux/amd64 to build command"},
				Files:     []string{"Dockerfile"},
				Commands:  []string{"docker build --platform linux/amd64 ."},
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
		{
			name: "valid issue with minimal fields",
			issue: Issue{
				Title:     "Test issue",
				Symptom:   "Test symptom",
				RootCause: "Test root cause",
				FixSteps:  []string{"Fix step 1"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.issue.Validate(); err != nil {
				t.Errorf("Validate() unexpected error = %v", err)
			}
		})
	}
}

func TestIssueValidate_TitleConstraints(t *testing.T) {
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
			issue := validIssue()
			issue.Title = tt.title
			err := issue.Validate()
			assertValidationResult(t, err, tt.wantErr, "title")
		})
	}
}

func TestIssueValidate_SymptomConstraints(t *testing.T) {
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
			issue := validIssue()
			issue.Symptom = tt.symptom
			err := issue.Validate()
			assertValidationResult(t, err, tt.wantErr, "symptom")
		})
	}
}

func TestIssueValidate_RootCauseConstraints(t *testing.T) {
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
			issue := validIssue()
			issue.RootCause = tt.rootCause
			err := issue.Validate()
			assertValidationResult(t, err, tt.wantErr, "rootCause")
		})
	}
}

func TestIssueValidate_FixStepsConstraints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fixSteps []string
		wantErr  bool
	}{
		{"empty fixSteps", []string{}, true},
		{"too many fixSteps", []string{"1", "2", "3", "4", "5", "6", "7"}, true},
		{"fixSteps at max count", []string{"1", "2", "3", "4", "5", "6"}, false},
		{"fixStep item too long", []string{strings.Repeat("a", 201)}, true},
		{"fixStep item at max length", []string{strings.Repeat("a", 200)}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			issue := validIssue()
			issue.FixSteps = tt.fixSteps
			err := issue.Validate()
			assertValidationResult(t, err, tt.wantErr, "fixSteps")
		})
	}
}

func TestIssueValidate_FilesConstraints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		files   []string
		wantErr bool
	}{
		{"too many files", makeStrings(11), true},
		{"files at max count", makeStrings(10), false},
		{"empty files", []string{}, false},
		{"nil files", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			issue := validIssue()
			issue.Files = tt.files
			err := issue.Validate()
			assertValidationResult(t, err, tt.wantErr, "files")
		})
	}
}

func TestIssueValidate_CommandsConstraints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		commands []string
		wantErr  bool
	}{
		{"too many commands", []string{"1", "2", "3", "4", "5", "6"}, true},
		{"commands at max count", []string{"1", "2", "3", "4", "5"}, false},
		{"command item too long", []string{strings.Repeat("a", 201)}, true},
		{"command item at max length", []string{strings.Repeat("a", 200)}, false},
		{"empty commands", []string{}, false},
		{"nil commands", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			issue := validIssue()
			issue.Commands = tt.commands
			err := issue.Validate()
			assertValidationResult(t, err, tt.wantErr, "commands")
		})
	}
}

func TestIssueEqual_IdenticalIssues(t *testing.T) {
	t.Parallel()

	now := time.Now()
	a := Issue{
		Title:     "Test",
		Symptom:   "Symptom",
		RootCause: "Cause",
		FixSteps:  []string{"Step 1"},
		Files:     []string{"file.go"},
		Commands:  []string{"go test"},
		CreatedAt: now,
		UpdatedAt: now,
	}
	b := a

	if !a.Equal(b) {
		t.Error("Equal() = false for identical issues")
	}
}

func TestIssueEqual_DifferentFields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	later := now.Add(time.Hour)
	base := Issue{
		Title:     "Test",
		Symptom:   "Symptom",
		RootCause: "Cause",
		FixSteps:  []string{"Step 1"},
		Files:     []string{"file.go"},
		Commands:  []string{"go test"},
		CreatedAt: now,
		UpdatedAt: now,
	}

	tests := []struct {
		name   string
		modify func(*Issue)
	}{
		{"different title", func(i *Issue) { i.Title = "Different" }},
		{"different symptom", func(i *Issue) { i.Symptom = "Different" }},
		{"different rootCause", func(i *Issue) { i.RootCause = "Different" }},
		{"different fixSteps", func(i *Issue) { i.FixSteps = []string{"Different"} }},
		{"different fixSteps length", func(i *Issue) { i.FixSteps = []string{"1", "2"} }},
		{"different files", func(i *Issue) { i.Files = []string{"different.go"} }},
		{"different commands", func(i *Issue) { i.Commands = []string{"different"} }},
		{"different createdAt", func(i *Issue) { i.CreatedAt = later }},
		{"different updatedAt", func(i *Issue) { i.UpdatedAt = later }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			modified := base
			tt.modify(&modified)
			if base.Equal(modified) {
				t.Error("Equal() = true for different issues")
			}
		})
	}
}

func TestIssueEqual_EmptySlices(t *testing.T) {
	t.Parallel()

	now := time.Now()
	withNil := Issue{
		Title:     "Test",
		Symptom:   "Symptom",
		RootCause: "Cause",
		FixSteps:  []string{"Step 1"},
		Files:     nil,
		Commands:  nil,
		CreatedAt: now,
		UpdatedAt: now,
	}
	withEmpty := Issue{
		Title:     "Test",
		Symptom:   "Symptom",
		RootCause: "Cause",
		FixSteps:  []string{"Step 1"},
		Files:     []string{},
		Commands:  []string{},
		CreatedAt: now,
		UpdatedAt: now,
	}

	if !withNil.Equal(withEmpty) {
		t.Error("Equal() = false for nil vs empty slices")
	}
}

func TestItoa(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input int
		want  string
	}{
		{0, "0"},
		{1, "1"},
		{10, "10"},
		{123, "123"},
		{999, "999"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()
			if got := itoa(tt.input); got != tt.want {
				t.Errorf("itoa(%d) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// validIssue returns a valid Issue for testing modifications.
func validIssue() Issue {
	return Issue{
		Title:     "Test issue",
		Symptom:   "Test symptom",
		RootCause: "Test root cause",
		FixSteps:  []string{"Fix step 1"},
	}
}

// makeStrings creates a slice of n numbered strings.
func makeStrings(n int) []string {
	result := make([]string, n)
	for i := range result {
		result[i] = itoa(i + 1)
	}
	return result
}

// assertValidationResult checks validation error expectations.
func assertValidationResult(t *testing.T, err error, wantErr bool, field string) {
	t.Helper()

	if (err != nil) != wantErr {
		t.Errorf("Validate() error = %v, wantErr %v", err, wantErr)
	}

	if wantErr && err != nil && !strings.Contains(err.Error(), field) {
		t.Errorf("Validate() error = %v, want error containing %q", err, field)
	}
}
