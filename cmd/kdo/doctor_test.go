package main

import (
	"encoding/json"
	"regexp"
	"testing"
)

func TestParseVersionPrimaryTools(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		output   string
		regex    *regexp.Regexp
		expected string
	}{
		{"go", "go version go1.24.12 linux/amd64", regexp.MustCompile(`go(\d+\.\d+(?:\.\d+)?)`), "1.24.12"},
		{"node", "v22.0.0", regexp.MustCompile(`v?(\d+\.\d+\.\d+)`), "22.0.0"},
		{"opencode", "opencode version 1.1.26", regexp.MustCompile(`(\d+\.\d+\.\d+)`), "1.1.26"},
		{"mage", "Mage Build Tool 1.15.0", regexp.MustCompile(`Mage Build Tool\s+(\d+\.\d+\.\d+)`), "1.15.0"},
		{"uv", "uv 0.5.18", regexp.MustCompile(`uv\s+(\d+\.\d+\.\d+)`), "0.5.18"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := parseVersion(tt.output, tt.regex)
			if result != tt.expected {
				t.Errorf("parseVersion() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestParseVersionSecondaryTools(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		output   string
		regex    *regexp.Regexp
		expected string
	}{
		{"git", "git version 2.43.0", regexp.MustCompile(`git version\s+(\d+\.\d+\.\d+)`), "2.43.0"},
		{"git-lfs", "git-lfs/3.4.0 (GitHub; linux amd64; go 1.21.3)", regexp.MustCompile(`git-lfs/(\d+\.\d+\.\d+)`), "3.4.0"},
		{"gh", "gh version 2.40.0 (2024-01-01)", regexp.MustCompile(`gh version\s+(\d+\.\d+\.\d+)`), "2.40.0"},
		{"shellcheck", "ShellCheck - shell script analysis tool\nversion: 0.9.0", regexp.MustCompile(`version:\s+(\d+\.\d+\.\d+)`), "0.9.0"},
		{"npm", "10.2.3", regexp.MustCompile(`(\d+\.\d+\.\d+)`), "10.2.3"},
		{"golangci-lint", "golangci-lint has version v2.1.0", regexp.MustCompile(`golangci-lint has version\s+v?(\d+\.\d+\.\d+)`), "2.1.0"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := parseVersion(tt.output, tt.regex)
			if result != tt.expected {
				t.Errorf("parseVersion() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestParseVersionEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("no match", func(t *testing.T) {
		t.Parallel()
		result := parseVersion("unknown output", regexp.MustCompile(`(\d+\.\d+\.\d+)`))
		if result != "" {
			t.Errorf("parseVersion() = %q, want empty", result)
		}
	})

	t.Run("nil regex", func(t *testing.T) {
		t.Parallel()
		result := parseVersion("1.2.3", nil)
		if result != "" {
			t.Errorf("parseVersion() = %q, want empty", result)
		}
	})

	t.Run("empty output", func(t *testing.T) {
		t.Parallel()
		result := parseVersion("", regexp.MustCompile(`(\d+\.\d+\.\d+)`))
		if result != "" {
			t.Errorf("parseVersion() = %q, want empty", result)
		}
	})
}

func TestGetAllTools(t *testing.T) {
	t.Parallel()

	t.Run("without dev tools", func(t *testing.T) {
		t.Parallel()
		tools := getAllTools(false)
		for _, tool := range tools {
			if tool.Category == CategoryDev {
				t.Errorf("found dev tool %q when dev=false", tool.Name)
			}
		}
	})

	t.Run("with dev tools", func(t *testing.T) {
		t.Parallel()
		tools := getAllTools(true)
		hasDevTool := false
		for _, tool := range tools {
			if tool.Category == CategoryDev {
				hasDevTool = true
				break
			}
		}
		if !hasDevTool {
			t.Error("no dev tools found when dev=true")
		}
	})
}

func TestPrimaryTools(t *testing.T) {
	t.Parallel()

	tools := primaryTools()
	expectedNames := []string{"go", "node", "opencode", "mage", "uv"}

	if len(tools) != len(expectedNames) {
		t.Errorf("primaryTools() returned %d tools, want %d", len(tools), len(expectedNames))
	}

	for i, expected := range expectedNames {
		if i < len(tools) && tools[i].Name != expected {
			t.Errorf("primaryTools()[%d].Name = %q, want %q", i, tools[i].Name, expected)
		}
	}

	for _, tool := range tools {
		if tool.Category != CategoryPrimary {
			t.Errorf("tool %q has category %q, want %q", tool.Name, tool.Category, CategoryPrimary)
		}
	}
}

func TestSecondaryTools(t *testing.T) {
	t.Parallel()

	tools := secondaryTools()
	expectedNames := []string{"git", "git-lfs", "gh", "shellcheck", "npm"}

	if len(tools) != len(expectedNames) {
		t.Errorf("secondaryTools() returned %d tools, want %d", len(tools), len(expectedNames))
	}

	for _, tool := range tools {
		if tool.Category != CategorySecondary {
			t.Errorf("tool %q has category %q, want %q", tool.Name, tool.Category, CategorySecondary)
		}
	}
}

func TestDevTools(t *testing.T) {
	t.Parallel()

	tools := devTools()
	if len(tools) == 0 {
		t.Error("devTools() returned empty list")
	}

	for _, tool := range tools {
		if tool.Category != CategoryDev {
			t.Errorf("tool %q has category %q, want %q", tool.Name, tool.Category, CategoryDev)
		}
	}
}

func TestCalculateSummary(t *testing.T) {
	t.Parallel()

	t.Run("empty results", func(t *testing.T) {
		t.Parallel()
		got := calculateSummary([]ToolResult{})
		want := Summary{Total: 0, OK: 0, Missing: 0, Unknown: 0}
		if got != want {
			t.Errorf("calculateSummary() = %+v, want %+v", got, want)
		}
	})

	t.Run("all ok", func(t *testing.T) {
		t.Parallel()
		results := []ToolResult{{Status: StatusOK}, {Status: StatusOK}, {Status: StatusOK}}
		got := calculateSummary(results)
		want := Summary{Total: 3, OK: 3, Missing: 0, Unknown: 0}
		if got != want {
			t.Errorf("calculateSummary() = %+v, want %+v", got, want)
		}
	})

	t.Run("mixed results", func(t *testing.T) {
		t.Parallel()
		results := []ToolResult{{Status: StatusOK}, {Status: StatusMissing}, {Status: StatusUnknown}, {Status: StatusOK}}
		got := calculateSummary(results)
		want := Summary{Total: 4, OK: 2, Missing: 1, Unknown: 1}
		if got != want {
			t.Errorf("calculateSummary() = %+v, want %+v", got, want)
		}
	})
}

func TestBuildReportHealthy(t *testing.T) {
	t.Parallel()

	results := []ToolResult{
		{Name: "go", Status: StatusOK, Version: "1.24.12"},
		{Name: "node", Status: StatusOK, Version: "22.0.0"},
	}
	report := buildReport("test-image:latest", "abc123", results)

	if report.Image != "test-image:latest" {
		t.Errorf("Image = %q, want %q", report.Image, "test-image:latest")
	}
	if report.Status != "healthy" {
		t.Errorf("Status = %q, want %q", report.Status, "healthy")
	}
	if report.Summary.OK != 2 {
		t.Errorf("Summary.OK = %d, want %d", report.Summary.OK, 2)
	}
}

func TestBuildReportDegraded(t *testing.T) {
	t.Parallel()

	results := []ToolResult{
		{Name: "go", Status: StatusOK, Version: "1.24.12"},
		{Name: "node", Status: StatusMissing, Version: "-"},
	}
	report := buildReport("test-image:latest", "abc123", results)

	if report.Status != "degraded" {
		t.Errorf("Status = %q, want %q", report.Status, "degraded")
	}
}

func TestDoctorReportJSON(t *testing.T) {
	t.Parallel()

	report := &DoctorReport{
		Image:     "ghcr.io/actualyze-ai/kdo:latest",
		ImageID:   "sha256:abc123",
		CheckedAt: "2025-01-25T10:00:00Z",
		Status:    "healthy",
		Tools: []ToolResult{
			{Name: "go", DisplayName: "Go", Version: "1.24.12", Status: StatusOK, Category: CategoryPrimary},
		},
		Summary: Summary{Total: 1, OK: 1, Missing: 0, Unknown: 0},
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	var decoded DoctorReport
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if decoded.Image != report.Image {
		t.Errorf("decoded.Image = %q, want %q", decoded.Image, report.Image)
	}
	if decoded.Status != report.Status {
		t.Errorf("decoded.Status = %q, want %q", decoded.Status, report.Status)
	}
}

func TestFilterByCategory(t *testing.T) {
	t.Parallel()

	results := []ToolResult{
		{Name: "go", Category: CategoryPrimary},
		{Name: "git", Category: CategorySecondary},
		{Name: "node", Category: CategoryPrimary},
		{Name: "golangci-lint", Category: CategoryDev},
	}

	t.Run("filter primary", func(t *testing.T) {
		t.Parallel()
		filtered := filterByCategory(results, CategoryPrimary)
		if len(filtered) != 2 {
			t.Errorf("filtered primary = %d, want 2", len(filtered))
		}
	})

	t.Run("filter secondary", func(t *testing.T) {
		t.Parallel()
		filtered := filterByCategory(results, CategorySecondary)
		if len(filtered) != 1 {
			t.Errorf("filtered secondary = %d, want 1", len(filtered))
		}
	})

	t.Run("filter dev", func(t *testing.T) {
		t.Parallel()
		filtered := filterByCategory(results, CategoryDev)
		if len(filtered) != 1 {
			t.Errorf("filtered dev = %d, want 1", len(filtered))
		}
	})
}

func TestRenderStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		status ToolStatus
	}{
		{StatusOK},
		{StatusMissing},
		{StatusUnknown},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(string(tt.status), func(t *testing.T) {
			t.Parallel()
			result := renderStatus(tt.status)
			if result == "" {
				t.Errorf("renderStatus(%q) returned empty string", tt.status)
			}
		})
	}
}
