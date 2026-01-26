package main

import (
	"regexp"
	"strings"
)

// ToolStatus represents the status of a tool check.
type ToolStatus string

const (
	StatusOK      ToolStatus = "ok"
	StatusMissing ToolStatus = "missing"
	StatusUnknown ToolStatus = "unknown"
)

// ToolCategory represents the category of a tool.
type ToolCategory string

const (
	CategoryPrimary   ToolCategory = "primary"
	CategorySecondary ToolCategory = "secondary"
	CategoryDev       ToolCategory = "dev"
)

// ToolDef defines a tool to check with its version command and parser.
type ToolDef struct {
	Name         string
	DisplayName  string
	VersionCmd   []string
	Category     ToolCategory
	VersionRegex *regexp.Regexp
}

// ToolResult holds the result of checking a single tool.
type ToolResult struct {
	Name        string       `json:"name"`
	DisplayName string       `json:"display_name"`
	Version     string       `json:"version"`
	Status      ToolStatus   `json:"status"`
	Category    ToolCategory `json:"category"`
}

// DoctorReport holds the complete diagnostic report.
type DoctorReport struct {
	Image     string       `json:"image"`
	ImageID   string       `json:"image_id"`
	CheckedAt string       `json:"checked_at"`
	Status    string       `json:"status"`
	Tools     []ToolResult `json:"tools"`
	Summary   Summary      `json:"summary"`
}

// Summary provides aggregated counts.
type Summary struct {
	Total   int `json:"total"`
	OK      int `json:"ok"`
	Missing int `json:"missing"`
	Unknown int `json:"unknown"`
}

// primaryTools returns the list of primary (required) tools.
func primaryTools() []ToolDef {
	return []ToolDef{
		{
			Name:         "go",
			DisplayName:  "Go",
			VersionCmd:   []string{"go", "version"},
			Category:     CategoryPrimary,
			VersionRegex: regexp.MustCompile(`go(\d+\.\d+(?:\.\d+)?)`),
		},
		{
			Name:         "node",
			DisplayName:  "Node.js",
			VersionCmd:   []string{"node", "--version"},
			Category:     CategoryPrimary,
			VersionRegex: regexp.MustCompile(`v?(\d+\.\d+\.\d+)`),
		},
		{
			Name:         "opencode",
			DisplayName:  "OpenCode",
			VersionCmd:   []string{"opencode", "--version"},
			Category:     CategoryPrimary,
			VersionRegex: regexp.MustCompile(`(\d+\.\d+\.\d+)`),
		},
		{
			Name:         "mage",
			DisplayName:  "Mage",
			VersionCmd:   []string{"mage", "-version"},
			Category:     CategoryPrimary,
			VersionRegex: regexp.MustCompile(`Mage Build Tool\s+(\d+\.\d+\.\d+)`),
		},
		{
			Name:         "uv",
			DisplayName:  "uv",
			VersionCmd:   []string{"uv", "--version"},
			Category:     CategoryPrimary,
			VersionRegex: regexp.MustCompile(`uv\s+(\d+\.\d+\.\d+)`),
		},
	}
}

// secondaryTools returns the list of secondary (informational) tools.
func secondaryTools() []ToolDef {
	return []ToolDef{
		{
			Name:         "git",
			DisplayName:  "git",
			VersionCmd:   []string{"git", "--version"},
			Category:     CategorySecondary,
			VersionRegex: regexp.MustCompile(`git version\s+(\d+\.\d+\.\d+)`),
		},
		{
			Name:         "git-lfs",
			DisplayName:  "git-lfs",
			VersionCmd:   []string{"git", "lfs", "version"},
			Category:     CategorySecondary,
			VersionRegex: regexp.MustCompile(`git-lfs/(\d+\.\d+\.\d+)`),
		},
		{
			Name:         "gh",
			DisplayName:  "gh",
			VersionCmd:   []string{"gh", "--version"},
			Category:     CategorySecondary,
			VersionRegex: regexp.MustCompile(`gh version\s+(\d+\.\d+\.\d+)`),
		},
		{
			Name:         "shellcheck",
			DisplayName:  "shellcheck",
			VersionCmd:   []string{"shellcheck", "--version"},
			Category:     CategorySecondary,
			VersionRegex: regexp.MustCompile(`version:\s+(\d+\.\d+\.\d+)`),
		},
		{
			Name:         "npm",
			DisplayName:  "npm",
			VersionCmd:   []string{"npm", "--version"},
			Category:     CategorySecondary,
			VersionRegex: regexp.MustCompile(`(\d+\.\d+\.\d+)`),
		},
	}
}

// devTools returns the list of dev-only tools.
func devTools() []ToolDef {
	return []ToolDef{
		{
			Name:         "golangci-lint",
			DisplayName:  "golangci-lint",
			VersionCmd:   []string{"golangci-lint", "--version"},
			Category:     CategoryDev,
			VersionRegex: regexp.MustCompile(`golangci-lint has version\s+v?(\d+\.\d+\.\d+)`),
		},
	}
}

// getAllTools returns all tools based on whether dev mode is enabled.
func getAllTools(includeDev bool) []ToolDef {
	tools := append(primaryTools(), secondaryTools()...)
	if includeDev {
		tools = append(tools, devTools()...)
	}
	return tools
}

// parseVersion extracts version from command output using the tool's regex.
func parseVersion(output string, regex *regexp.Regexp) string {
	output = strings.TrimSpace(output)
	if regex == nil {
		return ""
	}
	matches := regex.FindStringSubmatch(output)
	if len(matches) < 2 {
		return ""
	}
	return matches[1]
}
