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

// SDLCCommandFrontmatter represents the expected YAML frontmatter structure for SDLC command files.
type SDLCCommandFrontmatter struct {
	Description string `yaml:"description"`
	Subtask     bool   `yaml:"subtask"`
}

// TestProperty_SDLCCommandFormatConsistency tests Property 1 from the design document:
// For any SDLC command file in `embedded/defaults/commands/sdlc/`, the file SHALL have valid YAML
// frontmatter containing `description` (string) and `subtask` (boolean) fields, followed
// by markdown content with Instructions, Template Reference (if applicable), Output Location,
// and Quality Standards sections.
//
// **Feature: sdlc-commands-and-agent-alignment, Property 1: SDLC Command Format Consistency**
// **Validates: Requirements 1.5, 2.5**
func TestProperty_SDLCCommandFormatConsistency(t *testing.T) {
	repoRoot := findRepoRootForSDLC(t)
	sdlcDir := filepath.Join(repoRoot, "embedded", "defaults", "commands", "sdlc")

	// Discover all SDLC command files
	commandFiles, err := discoverSDLCCommandFiles(sdlcDir)
	if err != nil {
		t.Fatalf("Failed to discover SDLC command files: %v", err)
	}

	if len(commandFiles) == 0 {
		t.Fatal("No SDLC command files found in embedded/defaults/commands/sdlc/")
	}

	t.Logf("Discovered %d SDLC command files for validation", len(commandFiles))

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Register all properties
	registerFrontmatterProperty(t, properties, commandFiles)
	registerDescriptionProperty(t, properties, commandFiles)
	registerSubtaskProperty(t, properties, commandFiles)
	registerInstructionsProperty(t, properties, commandFiles)
	registerOutputLocationProperty(t, properties, commandFiles)
	registerQualityStandardsProperty(t, properties, commandFiles)

	properties.TestingRun(t)
}

// registerFrontmatterProperty validates all SDLC command files have valid frontmatter.
func registerFrontmatterProperty(t *testing.T, properties *gopter.Properties, commandFiles []string) {
	properties.Property("all SDLC command files have valid frontmatter with required fields", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(commandFiles) {
				return true
			}
			return validateCommandFile(t, commandFiles[fileIdx])
		},
		gen.IntRange(0, len(commandFiles)-1),
	))
}

// registerDescriptionProperty validates SDLC command descriptions are meaningful.
func registerDescriptionProperty(t *testing.T, properties *gopter.Properties, commandFiles []string) {
	properties.Property("SDLC command description is non-empty and meaningful", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(commandFiles) {
				return true
			}
			return validateCommandDescription(t, commandFiles[fileIdx])
		},
		gen.IntRange(0, len(commandFiles)-1),
	))
}

// registerSubtaskProperty validates SDLC commands have subtask: true.
func registerSubtaskProperty(t *testing.T, properties *gopter.Properties, commandFiles []string) {
	properties.Property("SDLC command subtask field is true", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(commandFiles) {
				return true
			}
			return validateCommandSubtask(t, commandFiles[fileIdx])
		},
		gen.IntRange(0, len(commandFiles)-1),
	))
}

// registerInstructionsProperty validates SDLC commands have Instructions section.
func registerInstructionsProperty(t *testing.T, properties *gopter.Properties, commandFiles []string) {
	properties.Property("SDLC command has Instructions section", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(commandFiles) {
				return true
			}
			return validateCommandSection(t, commandFiles[fileIdx], "Instructions")
		},
		gen.IntRange(0, len(commandFiles)-1),
	))
}

// registerOutputLocationProperty validates SDLC commands have Output Location section.
func registerOutputLocationProperty(t *testing.T, properties *gopter.Properties, commandFiles []string) {
	properties.Property("SDLC command has Output Location section", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(commandFiles) {
				return true
			}
			return validateCommandSection(t, commandFiles[fileIdx], "Output Location")
		},
		gen.IntRange(0, len(commandFiles)-1),
	))
}

// registerQualityStandardsProperty validates SDLC commands have Quality Standards section.
func registerQualityStandardsProperty(t *testing.T, properties *gopter.Properties, commandFiles []string) {
	properties.Property("SDLC command has Quality Standards section", prop.ForAll(
		func(fileIdx int) bool {
			if fileIdx < 0 || fileIdx >= len(commandFiles) {
				return true
			}
			return validateCommandSection(t, commandFiles[fileIdx], "Quality Standards")
		},
		gen.IntRange(0, len(commandFiles)-1),
	))
}

// validateCommandFile validates a single command file has valid frontmatter and content.
func validateCommandFile(t *testing.T, commandPath string) bool {
	commandName := filepath.Base(commandPath)

	content, err := os.ReadFile(commandPath)
	if err != nil {
		t.Logf("Failed to read command file %s: %v", commandName, err)
		return false
	}

	frontmatter, markdownContent, err := parseSDLCFrontmatter(string(content))
	if err != nil {
		t.Logf("Failed to parse frontmatter in %s: %v", commandName, err)
		return false
	}

	if !validateSDLCCommandFrontmatter(t, commandName, frontmatter) {
		return false
	}

	return validateSDLCCommandContent(t, commandName, markdownContent)
}

// validateCommandDescription validates a command has a meaningful description.
func validateCommandDescription(t *testing.T, commandPath string) bool {
	commandName := filepath.Base(commandPath)

	content, err := os.ReadFile(commandPath)
	if err != nil {
		return false
	}

	frontmatter, _, err := parseSDLCFrontmatter(string(content))
	if err != nil {
		return false
	}

	if frontmatter.Description == "" {
		t.Logf("Command %s has empty description", commandName)
		return false
	}

	const minDescriptionLength = 10
	if len(frontmatter.Description) < minDescriptionLength {
		t.Logf("Command %s has too short description: %q", commandName, frontmatter.Description)
		return false
	}

	return true
}

// validateCommandSubtask validates a command has subtask: true.
func validateCommandSubtask(t *testing.T, commandPath string) bool {
	commandName := filepath.Base(commandPath)

	content, err := os.ReadFile(commandPath)
	if err != nil {
		return false
	}

	frontmatter, _, err := parseSDLCFrontmatter(string(content))
	if err != nil {
		return false
	}

	if !frontmatter.Subtask {
		t.Logf("Command %s has subtask: false (expected true for SDLC commands)", commandName)
		return false
	}

	return true
}

// validateCommandSection validates a command has a specific section.
func validateCommandSection(t *testing.T, commandPath, sectionName string) bool {
	commandName := filepath.Base(commandPath)

	content, err := os.ReadFile(commandPath)
	if err != nil {
		return false
	}

	_, markdownContent, err := parseSDLCFrontmatter(string(content))
	if err != nil {
		return false
	}

	// Build pattern for section heading (case-insensitive)
	patternStr := `(?mi)^##\s+` + regexp.QuoteMeta(sectionName)
	sectionPattern := regexp.MustCompile(patternStr)

	if !sectionPattern.MatchString(markdownContent) {
		t.Logf("Command %s missing '## %s' section", commandName, sectionName)
		return false
	}

	return true
}

// discoverSDLCCommandFiles finds all .md files in the SDLC command directory.
func discoverSDLCCommandFiles(sdlcDir string) ([]string, error) {
	var files []string

	entries, err := os.ReadDir(sdlcDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".md") {
			files = append(files, filepath.Join(sdlcDir, entry.Name()))
		}
	}

	return files, nil
}

// parseSDLCFrontmatter extracts YAML frontmatter and markdown content from a command file.
func parseSDLCFrontmatter(content string) (SDLCCommandFrontmatter, string, error) {
	var frontmatter SDLCCommandFrontmatter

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

// validateSDLCCommandFrontmatter checks that all required fields are present and valid.
func validateSDLCCommandFrontmatter(t *testing.T, commandName string, fm SDLCCommandFrontmatter) bool {
	if fm.Description == "" {
		t.Logf("Command %s: missing or empty 'description' field", commandName)
		return false
	}
	return true
}

// validateSDLCCommandContent checks that markdown content has expected structure.
func validateSDLCCommandContent(t *testing.T, commandName, content string) bool {
	if strings.TrimSpace(content) == "" {
		t.Logf("Command %s: markdown content is empty", commandName)
		return false
	}

	// Should have a top-level heading (# Command Title)
	headingPattern := regexp.MustCompile(`(?m)^#\s+.+`)
	if !headingPattern.MatchString(content) {
		t.Logf("Command %s: missing top-level heading (# Command Title)", commandName)
		return false
	}

	return true
}

// findRepoRootForSDLC locates the repository root by finding go.mod.
func findRepoRootForSDLC(t *testing.T) string {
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
