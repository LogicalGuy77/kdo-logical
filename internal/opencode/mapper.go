// Package opencode provides functionality for executing OpenCode slash commands
// via the kdo CLI without requiring the interactive TUI.
package opencode

import "strings"

// CommandMapping defines how a CLI command maps to an OpenCode slash command.
type CommandMapping struct {
	Group       string   // Command group (sdlc, dev, reports)
	Name        string   // Subcommand name
	SlashCmd    string   // OpenCode slash command
	Args        []string // Argument names for help text
	Description string   // Command description
}

// commandMappings holds all CLI to OpenCode command mappings.
// Organized by group for efficient lookup.
// Note: SlashCmd uses the format "group/name" (without leading slash)
// as required by OpenCode's "run --command" flag.
var commandMappings = map[string][]CommandMapping{
	"sdlc": {
		{
			Group:       "sdlc",
			Name:        "prfaq",
			SlashCmd:    "sdlc/prfaq",
			Args:        []string{"idea"},
			Description: "Generate a PRFAQ document from an idea",
		},
		{
			Group:       "sdlc",
			Name:        "concept",
			SlashCmd:    "sdlc/concept",
			Args:        []string{"idea"},
			Description: "Generate a concept document from an idea",
		},
		{
			Group:       "sdlc",
			Name:        "persona",
			SlashCmd:    "sdlc/persona",
			Args:        []string{"description"},
			Description: "Generate a user persona from a description",
		},
		{
			Group:       "sdlc",
			Name:        "usecase",
			SlashCmd:    "sdlc/usecase",
			Args:        []string{"description"},
			Description: "Generate a use case document from a description",
		},
		{
			Group:       "sdlc",
			Name:        "hla",
			SlashCmd:    "sdlc/hla",
			Args:        nil,
			Description: "Generate high-level architecture documentation",
		},
		{
			Group:       "sdlc",
			Name:        "hld",
			SlashCmd:    "sdlc/hld",
			Args:        nil,
			Description: "Generate high-level design documentation",
		},
		{
			Group:       "sdlc",
			Name:        "lld",
			SlashCmd:    "sdlc/lld",
			Args:        nil,
			Description: "Generate low-level design documentation",
		},
		{
			Group:       "sdlc",
			Name:        "roadmap",
			SlashCmd:    "sdlc/roadmap",
			Args:        nil,
			Description: "Generate a product roadmap",
		},
	},
	"dev": {
		{
			Group:       "dev",
			Name:        "tasks",
			SlashCmd:    "dev/tasks",
			Args:        nil,
			Description: "List development tasks",
		},
		{
			Group:       "dev",
			Name:        "implement",
			SlashCmd:    "dev/implement",
			Args:        []string{"task-id", "feature"},
			Description: "Implement a specific task for a feature",
		},
		{
			Group:       "dev",
			Name:        "implement-all",
			SlashCmd:    "dev/implement-all",
			Args:        []string{"feature"},
			Description: "Implement all tasks for a feature",
		},
		{
			Group:       "dev",
			Name:        "review",
			SlashCmd:    "dev/review",
			Args:        nil,
			Description: "Review code changes",
		},
		{
			Group:       "dev",
			Name:        "design",
			SlashCmd:    "dev/design",
			Args:        []string{"topic"},
			Description: "Generate technical design for a topic",
		},
		{
			Group:       "dev",
			Name:        "spec",
			SlashCmd:    "dev/spec",
			Args:        []string{"feature"},
			Description: "Generate specification for a feature",
		},
		{
			Group:       "dev",
			Name:        "feature",
			SlashCmd:    "dev/feature",
			Args:        []string{"name"},
			Description: "Create a new feature",
		},
		{
			Group:       "dev",
			Name:        "status",
			SlashCmd:    "dev/status",
			Args:        nil,
			Description: "Show development status",
		},
	},
	"reports": {
		{
			Group:       "reports",
			Name:        "wbr",
			SlashCmd:    "reports/wbr",
			Args:        nil,
			Description: "Generate weekly business review",
		},
		{
			Group:       "reports",
			Name:        "mbr",
			SlashCmd:    "reports/mbr",
			Args:        nil,
			Description: "Generate monthly business review",
		},
		{
			Group:       "reports",
			Name:        "qbr",
			SlashCmd:    "reports/qbr",
			Args:        nil,
			Description: "Generate quarterly business review",
		},
	},
}

// GetMapping returns the mapping for a CLI command.
// Returns the mapping and true if found, or an empty mapping and false if not found.
func GetMapping(group, name string) (CommandMapping, bool) {
	mappings, ok := commandMappings[group]
	if !ok {
		return CommandMapping{}, false
	}

	for _, m := range mappings {
		if m.Name == name {
			return m, true
		}
	}

	return CommandMapping{}, false
}

// ListMappings returns all command mappings for a group.
// Returns nil if the group doesn't exist.
func ListMappings(group string) []CommandMapping {
	mappings, ok := commandMappings[group]
	if !ok {
		return nil
	}

	// Return a copy to prevent modification of internal state.
	result := make([]CommandMapping, len(mappings))
	copy(result, mappings)

	return result
}

// AllGroups returns all available command groups.
func AllGroups() []string {
	return []string{"sdlc", "dev", "reports"}
}

// AllMappings returns all command mappings across all groups.
func AllMappings() []CommandMapping {
	var result []CommandMapping

	for _, group := range AllGroups() {
		result = append(result, ListMappings(group)...)
	}

	return result
}

// BuildCommand constructs the full OpenCode command string from a mapping and arguments.
// The returned string is ready to be passed to OpenCode's run command.
func BuildCommand(mapping CommandMapping, args []string) string {
	if len(args) == 0 {
		return mapping.SlashCmd
	}

	// Build command with arguments using strings.Builder for efficiency.
	var builder strings.Builder
	builder.WriteString(mapping.SlashCmd)

	for _, arg := range args {
		builder.WriteByte(' ')
		builder.WriteString(arg)
	}

	return builder.String()
}

// RequiredArgCount returns the number of required arguments for a command.
func (m CommandMapping) RequiredArgCount() int {
	return len(m.Args)
}

// HasArgs returns true if the command requires arguments.
func (m CommandMapping) HasArgs() bool {
	return len(m.Args) > 0
}
