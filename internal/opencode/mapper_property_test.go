//go:build property

package opencode

import (
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: direct-cli-commands, Property 1: Command Mapping Correctness
// Validates: Requirements 1.2-1.9, 2.2-2.9, 3.2-3.4
//
// For any valid CLI command (group, subcommand, arguments), the generated
// OpenCode command SHALL match the expected slash command format with
// correctly ordered arguments.

// TestProperty_GetMappingReturnsCorrectSlashCommand verifies that GetMapping
// returns the correct slash command format for all valid group/name combinations.
// Note: SlashCmd uses "group/name" format (without leading slash) as required
// by OpenCode's "run --command" flag.
func TestProperty_GetMappingReturnsCorrectSlashCommand(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("GetMapping returns slash command in <group>/<name> format", prop.ForAll(
		func(mapping CommandMapping) bool {
			result, found := GetMapping(mapping.Group, mapping.Name)
			if !found {
				return false
			}

			// Verify slash command format: <group>/<name> (no leading slash)
			expectedPrefix := mapping.Group + "/"
			return strings.HasPrefix(result.SlashCmd, expectedPrefix)
		},
		genValidCommandMapping(),
	))

	properties.TestingRun(t)
}

// TestProperty_GetMappingPreservesGroupAndName verifies that GetMapping
// returns a mapping with the same group and name as requested.
func TestProperty_GetMappingPreservesGroupAndName(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("GetMapping preserves group and name", prop.ForAll(
		func(mapping CommandMapping) bool {
			result, found := GetMapping(mapping.Group, mapping.Name)
			if !found {
				return false
			}

			return result.Group == mapping.Group && result.Name == mapping.Name
		},
		genValidCommandMapping(),
	))

	properties.TestingRun(t)
}

// TestProperty_BuildCommandStartsWithSlashCommand verifies that BuildCommand
// always starts with the slash command from the mapping.
func TestProperty_BuildCommandStartsWithSlashCommand(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("BuildCommand starts with slash command", prop.ForAll(
		func(mapping CommandMapping, args []string) bool {
			result := BuildCommand(mapping, args)
			return strings.HasPrefix(result, mapping.SlashCmd)
		},
		genValidCommandMapping(),
		gen.SliceOf(gen.AlphaString()),
	))

	properties.TestingRun(t)
}

// TestProperty_BuildCommandIncludesAllArguments verifies that BuildCommand
// includes all provided arguments in the correct order.
func TestProperty_BuildCommandIncludesAllArguments(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("BuildCommand includes all arguments in order", prop.ForAll(
		func(mapping CommandMapping, args []string) bool {
			result := BuildCommand(mapping, args)

			// Remove the slash command prefix to get just the arguments part
			argsStr := strings.TrimPrefix(result, mapping.SlashCmd)
			argsStr = strings.TrimSpace(argsStr)

			if len(args) == 0 {
				return argsStr == ""
			}

			// Verify each argument appears in order
			for _, arg := range args {
				if arg == "" {
					continue
				}
				idx := strings.Index(argsStr, arg)
				if idx == -1 {
					return false
				}
				argsStr = argsStr[idx+len(arg):]
			}

			return true
		},
		genValidCommandMapping(),
		genNonEmptyArgs(),
	))

	properties.TestingRun(t)
}

// TestProperty_BuildCommandNoArgsReturnsSlashCommand verifies that BuildCommand
// returns just the slash command when no arguments are provided.
func TestProperty_BuildCommandNoArgsReturnsSlashCommand(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("BuildCommand with no args returns slash command", prop.ForAll(
		func(mapping CommandMapping) bool {
			result := BuildCommand(mapping, nil)
			return result == mapping.SlashCmd
		},
		genValidCommandMapping(),
	))

	properties.TestingRun(t)
}

// TestProperty_ListMappingsReturnsAllForGroup verifies that ListMappings
// returns all mappings for a valid group.
func TestProperty_ListMappingsReturnsAllForGroup(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("ListMappings returns all mappings for group", prop.ForAll(
		func(group string) bool {
			mappings := ListMappings(group)
			if mappings == nil {
				return false
			}

			// Verify all returned mappings belong to the requested group
			for _, m := range mappings {
				if m.Group != group {
					return false
				}
			}

			// Verify each mapping can be retrieved via GetMapping
			for _, m := range mappings {
				retrieved, found := GetMapping(group, m.Name)
				if !found || retrieved.SlashCmd != m.SlashCmd {
					return false
				}
			}

			return true
		},
		genValidGroup(),
	))

	properties.TestingRun(t)
}

// TestProperty_InvalidGroupReturnsNotFound verifies that GetMapping returns
// false for invalid group names.
func TestProperty_InvalidGroupReturnsNotFound(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	validGroups := map[string]bool{"sdlc": true, "dev": true, "reports": true}

	properties.Property("GetMapping returns not found for invalid groups", prop.ForAll(
		func(group string) bool {
			if validGroups[group] {
				return true // Skip valid groups
			}
			_, found := GetMapping(group, "anycommand")
			return !found
		},
		gen.AlphaString(),
	))

	properties.TestingRun(t)
}

// TestProperty_InvalidCommandReturnsNotFound verifies that GetMapping returns
// false for invalid command names within valid groups.
func TestProperty_InvalidCommandReturnsNotFound(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("GetMapping returns not found for invalid commands", prop.ForAll(
		func(group string, invalidCmd string) bool {
			// Get valid commands for this group
			mappings := ListMappings(group)
			if mappings == nil {
				return true // Invalid group, skip
			}

			validCmds := make(map[string]bool)
			for _, m := range mappings {
				validCmds[m.Name] = true
			}

			if validCmds[invalidCmd] {
				return true // Skip valid commands
			}

			_, found := GetMapping(group, invalidCmd)
			return !found
		},
		genValidGroup(),
		gen.AlphaString(),
	))

	properties.TestingRun(t)
}

// TestProperty_AllMappingsHaveValidSlashCommandFormat verifies that all
// mappings have slash commands in the correct format.
// Note: SlashCmd uses "group/name" format (without leading slash) as required
// by OpenCode's "run --command" flag.
func TestProperty_AllMappingsHaveValidSlashCommandFormat(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("All mappings have valid slash command format", prop.ForAll(
		func(_ int) bool {
			allMappings := AllMappings()

			for _, m := range allMappings {
				// Verify format: <group>/<name> (no leading slash)
				expected := m.Group + "/" + m.Name
				if m.SlashCmd != expected {
					return false
				}
			}

			return true
		},
		gen.Int(), // Dummy generator to run the property
	))

	properties.TestingRun(t)
}

// TestProperty_RequiredArgCountMatchesArgsLength verifies that RequiredArgCount
// returns the correct count for all mappings.
func TestProperty_RequiredArgCountMatchesArgsLength(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("RequiredArgCount matches Args length", prop.ForAll(
		func(mapping CommandMapping) bool {
			return mapping.RequiredArgCount() == len(mapping.Args)
		},
		genValidCommandMapping(),
	))

	properties.TestingRun(t)
}

// TestProperty_HasArgsConsistentWithArgCount verifies that HasArgs is
// consistent with RequiredArgCount.
func TestProperty_HasArgsConsistentWithArgCount(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("HasArgs consistent with RequiredArgCount", prop.ForAll(
		func(mapping CommandMapping) bool {
			hasArgs := mapping.HasArgs()
			argCount := mapping.RequiredArgCount()

			if hasArgs && argCount == 0 {
				return false
			}
			if !hasArgs && argCount > 0 {
				return false
			}

			return true
		},
		genValidCommandMapping(),
	))

	properties.TestingRun(t)
}

// genValidGroup generates a valid command group name.
func genValidGroup() gopter.Gen {
	return gen.OneConstOf("sdlc", "dev", "reports")
}

// genValidCommandMapping generates a valid CommandMapping from the actual mappings.
func genValidCommandMapping() gopter.Gen {
	allMappings := AllMappings()

	return gen.IntRange(0, len(allMappings)-1).Map(func(idx int) CommandMapping {
		return allMappings[idx]
	})
}

// genNonEmptyArgs generates a slice of non-empty string arguments.
func genNonEmptyArgs() gopter.Gen {
	return gen.SliceOf(gen.AlphaString().SuchThat(func(s string) bool {
		return s != "" && !strings.Contains(s, " ")
	}))
}
