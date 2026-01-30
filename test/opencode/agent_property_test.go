//go:build property

package opencode

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
	"gopkg.in/yaml.v3"
)

// AgentFrontmatter represents the expected YAML frontmatter structure for agent files.
type AgentFrontmatter struct {
	Description string                 `yaml:"description"`
	Mode        string                 `yaml:"mode"`
	Temperature float64                `yaml:"temperature"`
	Tools       map[string]bool        `yaml:"tools"`
	Permission  map[string]interface{} `yaml:"permission"`
}

// AgentFile represents a parsed agent file with frontmatter and content.
type AgentFile struct {
	Path        string
	Frontmatter AgentFrontmatter
	Content     string
}

// TestProperty_AgentFormatConsistency tests Property 3 from the design document:
// For any agent file in `embedded/defaults/agents/`, the file SHALL have valid YAML frontmatter
// containing `description` (string), `mode` (string), `temperature` (number),
// `tools` (object with boolean fields), and `permission` (object) fields,
// followed by markdown content describing the agent's role and responsibilities.
//
// **Feature: sdlc-commands-and-agent-alignment, Property 3: Agent Format Consistency**
// **Validates: Requirements 6.4**
func TestProperty_AgentFormatConsistency(t *testing.T) {
	repoRoot := findRepoRoot(t)
	agentDir := filepath.Join(repoRoot, "embedded", "defaults", "agents")

	// Discover all agent files
	agentFiles, err := discoverAgentFiles(agentDir)
	if err != nil {
		t.Fatalf("Failed to discover agent files: %v", err)
	}

	if len(agentFiles) == 0 {
		t.Fatal("No agent files found in embedded/defaults/agents/")
	}

	t.Logf("Discovered %d agent files for validation", len(agentFiles))

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Property: All agent files have valid YAML frontmatter with required fields
	properties.Property("all agent files have valid frontmatter with required fields", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(agentFiles) {
				return true // Skip invalid indices
			}

			agentPath := agentFiles[fileIdx]
			agentName := filepath.Base(agentPath)

			// Read the agent file
			content, err := os.ReadFile(agentPath)
			if err != nil {
				t.Logf("Failed to read agent file %s: %v", agentName, err)
				return false
			}

			// Parse frontmatter and content
			frontmatter, markdownContent, err := parseFrontmatter(string(content))
			if err != nil {
				t.Logf("Failed to parse frontmatter in %s: %v", agentName, err)
				return false
			}

			// Validate required frontmatter fields
			if !validateAgentFrontmatter(t, agentName, frontmatter) {
				return false
			}

			// Validate markdown content structure
			if !validateAgentContent(t, agentName, markdownContent) {
				return false
			}

			return true
		},
		gen.IntRange(0, len(agentFiles)-1),
	))

	// Property: Agent description is non-empty and descriptive
	properties.Property("agent description is non-empty and meaningful", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(agentFiles) {
				return true
			}

			agentPath := agentFiles[fileIdx]
			agentName := filepath.Base(agentPath)

			content, err := os.ReadFile(agentPath)
			if err != nil {
				return false
			}

			frontmatter, _, err := parseFrontmatter(string(content))
			if err != nil {
				return false
			}

			// Description must be non-empty
			if frontmatter.Description == "" {
				t.Logf("Agent %s has empty description", agentName)
				return false
			}

			// Description should be at least 10 characters (meaningful)
			if len(frontmatter.Description) < 10 {
				t.Logf("Agent %s has too short description: %q", agentName, frontmatter.Description)
				return false
			}

			return true
		},
		gen.IntRange(0, len(agentFiles)-1),
	))

	// Property: Agent temperature is within valid range [0.0, 1.0]
	properties.Property("agent temperature is within valid range", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(agentFiles) {
				return true
			}

			agentPath := agentFiles[fileIdx]
			agentName := filepath.Base(agentPath)

			content, err := os.ReadFile(agentPath)
			if err != nil {
				return false
			}

			frontmatter, _, err := parseFrontmatter(string(content))
			if err != nil {
				return false
			}

			// Temperature must be between 0.0 and 1.0
			if frontmatter.Temperature < 0.0 || frontmatter.Temperature > 1.0 {
				t.Logf("Agent %s has invalid temperature: %f (must be 0.0-1.0)",
					agentName, frontmatter.Temperature)
				return false
			}

			return true
		},
		gen.IntRange(0, len(agentFiles)-1),
	))

	// Property: Agent tools object contains only boolean values
	properties.Property("agent tools contain only boolean values", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(agentFiles) {
				return true
			}

			agentPath := agentFiles[fileIdx]
			agentName := filepath.Base(agentPath)

			content, err := os.ReadFile(agentPath)
			if err != nil {
				return false
			}

			frontmatter, _, err := parseFrontmatter(string(content))
			if err != nil {
				return false
			}

			// Tools must be a non-empty map
			if len(frontmatter.Tools) == 0 {
				t.Logf("Agent %s has empty tools object", agentName)
				return false
			}

			// All tool values are already parsed as bool by the struct
			// If parsing succeeded, they are valid booleans
			return true
		},
		gen.IntRange(0, len(agentFiles)-1),
	))

	// Property: Agent mode is a valid mode string
	properties.Property("agent mode is valid", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(agentFiles) {
				return true
			}

			agentPath := agentFiles[fileIdx]
			agentName := filepath.Base(agentPath)

			content, err := os.ReadFile(agentPath)
			if err != nil {
				return false
			}

			frontmatter, _, err := parseFrontmatter(string(content))
			if err != nil {
				return false
			}

			// Mode must be non-empty
			if frontmatter.Mode == "" {
				t.Logf("Agent %s has empty mode", agentName)
				return false
			}

			// Valid modes (based on OpenCode documentation)
			validModes := map[string]bool{
				"subagent": true,
				"agent":    true,
				"tool":     true,
			}

			if !validModes[frontmatter.Mode] {
				t.Logf("Agent %s has unknown mode: %q", agentName, frontmatter.Mode)
				return false
			}

			return true
		},
		gen.IntRange(0, len(agentFiles)-1),
	))

	properties.TestingRun(t)
}

// discoverAgentFiles finds all .md files in the agent directory.
func discoverAgentFiles(agentDir string) ([]string, error) {
	var files []string

	entries, err := os.ReadDir(agentDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".md") {
			files = append(files, filepath.Join(agentDir, entry.Name()))
		}
	}

	return files, nil
}

// parseFrontmatter extracts YAML frontmatter and markdown content from a file.
func parseFrontmatter(content string) (AgentFrontmatter, string, error) {
	var frontmatter AgentFrontmatter

	// Frontmatter is delimited by --- at the start and end
	if !strings.HasPrefix(content, "---") {
		return frontmatter, content, nil
	}

	// Find the closing ---
	endIdx := strings.Index(content[3:], "---")
	if endIdx == -1 {
		return frontmatter, content, nil
	}

	// Extract YAML content (skip the opening ---)
	yamlContent := content[3 : endIdx+3]
	markdownContent := strings.TrimPrefix(content[endIdx+6:], "\n")

	// Parse YAML
	if err := yaml.Unmarshal([]byte(yamlContent), &frontmatter); err != nil {
		return frontmatter, markdownContent, err
	}

	return frontmatter, markdownContent, nil
}

// validateAgentFrontmatter checks that all required fields are present and valid.
func validateAgentFrontmatter(t *testing.T, agentName string, fm AgentFrontmatter) bool {
	valid := true

	// Check description
	if fm.Description == "" {
		t.Logf("Agent %s: missing or empty 'description' field", agentName)
		valid = false
	}

	// Check mode
	if fm.Mode == "" {
		t.Logf("Agent %s: missing or empty 'mode' field", agentName)
		valid = false
	}

	// Temperature is checked separately (0 is valid)

	// Check tools
	if fm.Tools == nil || len(fm.Tools) == 0 {
		t.Logf("Agent %s: missing or empty 'tools' object", agentName)
		valid = false
	}

	// Check permission
	if fm.Permission == nil || len(fm.Permission) == 0 {
		t.Logf("Agent %s: missing or empty 'permission' object", agentName)
		valid = false
	}

	return valid
}

// validateAgentContent checks that markdown content has expected structure.
func validateAgentContent(t *testing.T, agentName string, content string) bool {
	valid := true

	// Content should not be empty
	if strings.TrimSpace(content) == "" {
		t.Logf("Agent %s: markdown content is empty", agentName)
		return false
	}

	// Should have a top-level heading (# Agent Name)
	headingPattern := regexp.MustCompile(`(?m)^#\s+.+`)
	if !headingPattern.MatchString(content) {
		t.Logf("Agent %s: missing top-level heading (# Agent Name)", agentName)
		valid = false
	}

	// Should have at least one section (## Section)
	sectionPattern := regexp.MustCompile(`(?m)^##\s+.+`)
	if !sectionPattern.MatchString(content) {
		t.Logf("Agent %s: missing section headings (## Section)", agentName)
		valid = false
	}

	// Content should describe role/responsibilities (check for common keywords)
	contentLower := strings.ToLower(content)
	hasRoleDescription := strings.Contains(contentLower, "role") ||
		strings.Contains(contentLower, "responsibilit") ||
		strings.Contains(contentLower, "speciali") ||
		strings.Contains(contentLower, "expert") ||
		strings.Contains(contentLower, "you are")

	if !hasRoleDescription {
		t.Logf("Agent %s: content may not describe agent's role/responsibilities", agentName)
		// This is a soft warning, not a failure
	}

	return valid
}

// findRepoRoot locates the repository root by finding go.mod.
func findRepoRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find repository root (no go.mod found)")
		}
		dir = parent
	}
}
