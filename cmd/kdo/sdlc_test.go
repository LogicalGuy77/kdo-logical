package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestSDLCCommandRegistration verifies sdlcCmd is registered as a subcommand of rootCmd.
func TestSDLCCommandRegistration(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "sdlc" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("sdlc command not registered in rootCmd")
	}
}

// TestSDLCCommandHasRequiredFields verifies sdlcCmd has all required fields.
func TestSDLCCommandHasRequiredFields(t *testing.T) {
	if sdlcCmd.Use != "sdlc" {
		t.Errorf("expected Use to be 'sdlc', got %q", sdlcCmd.Use)
	}
	if sdlcCmd.Short == "" {
		t.Error("sdlcCmd.Short should not be empty")
	}
	if sdlcCmd.Long == "" {
		t.Error("sdlcCmd.Long should not be empty")
	}
}

// TestSDLCSubcommandRegistration verifies all expected subcommands are registered.
func TestSDLCSubcommandRegistration(t *testing.T) {
	expectedSubcommands := []string{
		"prfaq",
		"concept",
		"persona",
		"usecase",
		"hla",
		"hld",
		"lld",
		"roadmap",
	}

	registeredCmds := make(map[string]bool)
	for _, cmd := range sdlcCmd.Commands() {
		registeredCmds[cmd.Name()] = true
	}

	for _, expected := range expectedSubcommands {
		if !registeredCmds[expected] {
			t.Errorf("expected subcommand %q not registered in sdlcCmd", expected)
		}
	}
}

// TestSDLCSubcommandsHaveRequiredFields verifies all subcommands have required fields.
func TestSDLCSubcommandsHaveRequiredFields(t *testing.T) {
	for _, cmd := range sdlcCmd.Commands() {
		t.Run(cmd.Name(), func(t *testing.T) {
			if cmd.Use == "" {
				t.Errorf("subcommand %q missing Use", cmd.Name())
			}
			if cmd.Short == "" {
				t.Errorf("subcommand %q missing Short", cmd.Name())
			}
			if cmd.Long == "" {
				t.Errorf("subcommand %q missing Long", cmd.Name())
			}
			if cmd.RunE == nil {
				t.Errorf("subcommand %q missing RunE", cmd.Name())
			}
		})
	}
}

// TestSDLCSubcommandsHaveExamples verifies all subcommands have examples.
func TestSDLCSubcommandsHaveExamples(t *testing.T) {
	for _, cmd := range sdlcCmd.Commands() {
		t.Run(cmd.Name(), func(t *testing.T) {
			hasExample := cmd.Example != "" || strings.Contains(cmd.Long, "Examples:")
			if !hasExample {
				t.Errorf("subcommand %q missing examples", cmd.Name())
			}
		})
	}
}

// TestSDLCCommandsRequiringArguments verifies commands that require arguments.
func TestSDLCCommandsRequiringArguments(t *testing.T) {
	commandsWithArgs := map[string]int{
		"prfaq":   1, // <idea>
		"concept": 1, // <idea>
		"persona": 1, // <description>
		"usecase": 1, // <description>
	}

	for _, cmd := range sdlcCmd.Commands() {
		expectedArgs, requiresArgs := commandsWithArgs[cmd.Name()]
		if requiresArgs {
			t.Run(cmd.Name()+"_requires_args", func(t *testing.T) {
				// Verify the command has Args set to ExactArgs(1)
				if cmd.Args == nil {
					t.Errorf("command %q should have Args validator set", cmd.Name())
					return
				}

				// Test that calling with no args returns an error
				err := cmd.Args(cmd, []string{})
				if err == nil {
					t.Errorf("command %q should require %d argument(s)", cmd.Name(), expectedArgs)
				}

				// Test that calling with correct number of args succeeds
				args := make([]string, expectedArgs)
				for i := range args {
					args[i] = "test-arg"
				}
				err = cmd.Args(cmd, args)
				if err != nil {
					t.Errorf("command %q should accept %d argument(s), got error: %v", cmd.Name(), expectedArgs, err)
				}
			})
		}
	}
}

// TestSDLCCommandsWithoutArguments verifies commands that don't require arguments.
func TestSDLCCommandsWithoutArguments(t *testing.T) {
	commandsWithoutArgs := []string{
		"hla",
		"hld",
		"lld",
		"roadmap",
	}

	for _, cmdName := range commandsWithoutArgs {
		t.Run(cmdName+"_no_args", func(t *testing.T) {
			var cmd *cobra.Command
			for _, c := range sdlcCmd.Commands() {
				if c.Name() == cmdName {
					cmd = c
					break
				}
			}
			if cmd == nil {
				t.Fatalf("command %q not found", cmdName)
			}

			// Verify the command has Args set to NoArgs
			if cmd.Args == nil {
				t.Errorf("command %q should have Args validator set", cmdName)
				return
			}

			// Test that calling with no args succeeds
			err := cmd.Args(cmd, []string{})
			if err != nil {
				t.Errorf("command %q should accept no arguments, got error: %v", cmdName, err)
			}

			// Test that calling with args returns an error
			err = cmd.Args(cmd, []string{"unexpected-arg"})
			if err == nil {
				t.Errorf("command %q should reject arguments", cmdName)
			}
		})
	}
}

// TestSDLCHelpOutput verifies the sdlc --help output contains expected information.
// Validates: Requirement 9.1 - WHEN a user runs `kdo sdlc --help`, THE KDO_CLI SHALL
// display all available SDLC subcommands with descriptions.
func TestSDLCHelpOutput(t *testing.T) {
	buf := &bytes.Buffer{}

	// Generate help output directly using UsageString
	sdlcCmd.SetOut(buf)
	if err := sdlcCmd.Usage(); err != nil {
		t.Fatalf("failed to generate sdlc usage: %v", err)
	}

	output := buf.String()

	// Verify all subcommands are listed
	expectedSubcommands := []string{
		"prfaq",
		"concept",
		"persona",
		"usecase",
		"hla",
		"hld",
		"lld",
		"roadmap",
	}

	for _, subcmd := range expectedSubcommands {
		if !strings.Contains(output, subcmd) {
			t.Errorf("help output should contain subcommand %q", subcmd)
		}
	}

	// Verify descriptions are present (check Short descriptions of subcommands)
	for _, cmd := range sdlcCmd.Commands() {
		if cmd.Short == "" {
			t.Errorf("subcommand %q should have a Short description", cmd.Name())
		}
		if !strings.Contains(output, cmd.Short) {
			t.Errorf("help output should contain description %q for subcommand %q", cmd.Short, cmd.Name())
		}
	}
}

// TestSDLCSubcommandHelpOutput verifies individual subcommand help output.
// Validates: Requirement 9.4 - WHEN a user runs `kdo <group> <command> --help`,
// THE KDO_CLI SHALL display usage, arguments, and flags for that command.
func TestSDLCSubcommandHelpOutput(t *testing.T) {
	testCases := []struct {
		name           string
		expectedUsage  string
		expectedInHelp []string
	}{
		{"prfaq", "prfaq <idea>", []string{"PRFAQ", "idea"}},
		{"concept", "concept <idea>", []string{"concept", "idea"}},
		{"persona", "persona <description>", []string{"persona", "description"}},
		{"usecase", "usecase <description>", []string{"use case", "description"}},
		{"hla", "hla", []string{"high-level architecture", "HLA"}},
		{"hld", "hld", []string{"high-level design", "HLD"}},
		{"lld", "lld", []string{"low-level design", "LLD"}},
		{"roadmap", "roadmap", []string{"roadmap"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			verifySubcommandHelp(t, tc.name, tc.expectedUsage, tc.expectedInHelp)
		})
	}
}

// verifySubcommandHelp is a helper function to verify subcommand help output.
func verifySubcommandHelp(t *testing.T, name, expectedUsage string, expectedInHelp []string) {
	t.Helper()

	var cmd *cobra.Command
	for _, c := range sdlcCmd.Commands() {
		if c.Name() == name {
			cmd = c
			break
		}
	}
	if cmd == nil {
		t.Fatalf("command %q not found", name)
	}

	buf := &bytes.Buffer{}
	cmd.SetOut(buf)

	if err := cmd.Usage(); err != nil {
		t.Fatalf("failed to generate %s usage: %v", name, err)
	}

	output := buf.String()

	if !strings.Contains(output, expectedUsage) {
		t.Errorf("help output should contain usage %q, got:\n%s", expectedUsage, output)
	}

	longDesc := cmd.Long
	for _, expected := range expectedInHelp {
		if !strings.Contains(strings.ToLower(longDesc), strings.ToLower(expected)) {
			t.Errorf("Long description should contain %q", expected)
		}
	}

	if !strings.Contains(longDesc, "Examples:") {
		t.Errorf("Long description should contain 'Examples:'")
	}
}

// TestSDLCPrfaqUsage verifies the prfaq command usage string.
func TestSDLCPrfaqUsage(t *testing.T) {
	if prfaqCmd.Use != "prfaq <idea>" {
		t.Errorf("expected Use to be 'prfaq <idea>', got %q", prfaqCmd.Use)
	}
}

// TestSDLCConceptUsage verifies the concept command usage string.
func TestSDLCConceptUsage(t *testing.T) {
	if conceptCmd.Use != "concept <idea>" {
		t.Errorf("expected Use to be 'concept <idea>', got %q", conceptCmd.Use)
	}
}

// TestSDLCPersonaUsage verifies the persona command usage string.
func TestSDLCPersonaUsage(t *testing.T) {
	if personaCmd.Use != "persona <description>" {
		t.Errorf("expected Use to be 'persona <description>', got %q", personaCmd.Use)
	}
}

// TestSDLCUsecaseUsage verifies the usecase command usage string.
func TestSDLCUsecaseUsage(t *testing.T) {
	if usecaseCmd.Use != "usecase <description>" {
		t.Errorf("expected Use to be 'usecase <description>', got %q", usecaseCmd.Use)
	}
}

// TestSDLCHlaUsage verifies the hla command usage string.
func TestSDLCHlaUsage(t *testing.T) {
	if hlaCmd.Use != "hla" {
		t.Errorf("expected Use to be 'hla', got %q", hlaCmd.Use)
	}
}

// TestSDLCHldUsage verifies the hld command usage string.
func TestSDLCHldUsage(t *testing.T) {
	if hldCmd.Use != "hld" {
		t.Errorf("expected Use to be 'hld', got %q", hldCmd.Use)
	}
}

// TestSDLCLldUsage verifies the lld command usage string.
func TestSDLCLldUsage(t *testing.T) {
	if lldCmd.Use != "lld" {
		t.Errorf("expected Use to be 'lld', got %q", lldCmd.Use)
	}
}

// TestSDLCRoadmapUsage verifies the roadmap command usage string.
func TestSDLCRoadmapUsage(t *testing.T) {
	if roadmapCmd.Use != "roadmap" {
		t.Errorf("expected Use to be 'roadmap', got %q", roadmapCmd.Use)
	}
}

// TestSDLCArgumentParsingPrfaq verifies argument parsing for prfaq command.
func TestSDLCArgumentParsingPrfaq(t *testing.T) {
	t.Run("accepts_single_argument", func(t *testing.T) {
		err := prfaqCmd.Args(prfaqCmd, []string{"my idea"})
		if err != nil {
			t.Errorf("prfaq should accept single argument, got error: %v", err)
		}
	})

	t.Run("rejects_no_arguments", func(t *testing.T) {
		err := prfaqCmd.Args(prfaqCmd, []string{})
		if err == nil {
			t.Error("prfaq should reject no arguments")
		}
	})

	t.Run("rejects_multiple_arguments", func(t *testing.T) {
		err := prfaqCmd.Args(prfaqCmd, []string{"arg1", "arg2"})
		if err == nil {
			t.Error("prfaq should reject multiple arguments")
		}
	})
}

// TestSDLCArgumentParsingConcept verifies argument parsing for concept command.
func TestSDLCArgumentParsingConcept(t *testing.T) {
	t.Run("accepts_single_argument", func(t *testing.T) {
		err := conceptCmd.Args(conceptCmd, []string{"my concept"})
		if err != nil {
			t.Errorf("concept should accept single argument, got error: %v", err)
		}
	})

	t.Run("rejects_no_arguments", func(t *testing.T) {
		err := conceptCmd.Args(conceptCmd, []string{})
		if err == nil {
			t.Error("concept should reject no arguments")
		}
	})

	t.Run("rejects_multiple_arguments", func(t *testing.T) {
		err := conceptCmd.Args(conceptCmd, []string{"arg1", "arg2"})
		if err == nil {
			t.Error("concept should reject multiple arguments")
		}
	})
}

// TestSDLCArgumentParsingPersona verifies argument parsing for persona command.
func TestSDLCArgumentParsingPersona(t *testing.T) {
	t.Run("accepts_single_argument", func(t *testing.T) {
		err := personaCmd.Args(personaCmd, []string{"developer persona"})
		if err != nil {
			t.Errorf("persona should accept single argument, got error: %v", err)
		}
	})

	t.Run("rejects_no_arguments", func(t *testing.T) {
		err := personaCmd.Args(personaCmd, []string{})
		if err == nil {
			t.Error("persona should reject no arguments")
		}
	})

	t.Run("rejects_multiple_arguments", func(t *testing.T) {
		err := personaCmd.Args(personaCmd, []string{"arg1", "arg2"})
		if err == nil {
			t.Error("persona should reject multiple arguments")
		}
	})
}

// TestSDLCArgumentParsingUsecase verifies argument parsing for usecase command.
func TestSDLCArgumentParsingUsecase(t *testing.T) {
	t.Run("accepts_single_argument", func(t *testing.T) {
		err := usecaseCmd.Args(usecaseCmd, []string{"login flow"})
		if err != nil {
			t.Errorf("usecase should accept single argument, got error: %v", err)
		}
	})

	t.Run("rejects_no_arguments", func(t *testing.T) {
		err := usecaseCmd.Args(usecaseCmd, []string{})
		if err == nil {
			t.Error("usecase should reject no arguments")
		}
	})

	t.Run("rejects_multiple_arguments", func(t *testing.T) {
		err := usecaseCmd.Args(usecaseCmd, []string{"arg1", "arg2"})
		if err == nil {
			t.Error("usecase should reject multiple arguments")
		}
	})
}

// TestSDLCArgumentParsingHla verifies argument parsing for hla command.
func TestSDLCArgumentParsingHla(t *testing.T) {
	t.Run("accepts_no_arguments", func(t *testing.T) {
		err := hlaCmd.Args(hlaCmd, []string{})
		if err != nil {
			t.Errorf("hla should accept no arguments, got error: %v", err)
		}
	})

	t.Run("rejects_arguments", func(t *testing.T) {
		err := hlaCmd.Args(hlaCmd, []string{"unexpected"})
		if err == nil {
			t.Error("hla should reject arguments")
		}
	})
}

// TestSDLCArgumentParsingHld verifies argument parsing for hld command.
func TestSDLCArgumentParsingHld(t *testing.T) {
	t.Run("accepts_no_arguments", func(t *testing.T) {
		err := hldCmd.Args(hldCmd, []string{})
		if err != nil {
			t.Errorf("hld should accept no arguments, got error: %v", err)
		}
	})

	t.Run("rejects_arguments", func(t *testing.T) {
		err := hldCmd.Args(hldCmd, []string{"unexpected"})
		if err == nil {
			t.Error("hld should reject arguments")
		}
	})
}

// TestSDLCArgumentParsingLld verifies argument parsing for lld command.
func TestSDLCArgumentParsingLld(t *testing.T) {
	t.Run("accepts_no_arguments", func(t *testing.T) {
		err := lldCmd.Args(lldCmd, []string{})
		if err != nil {
			t.Errorf("lld should accept no arguments, got error: %v", err)
		}
	})

	t.Run("rejects_arguments", func(t *testing.T) {
		err := lldCmd.Args(lldCmd, []string{"unexpected"})
		if err == nil {
			t.Error("lld should reject arguments")
		}
	})
}

// TestSDLCArgumentParsingRoadmap verifies argument parsing for roadmap command.
func TestSDLCArgumentParsingRoadmap(t *testing.T) {
	t.Run("accepts_no_arguments", func(t *testing.T) {
		err := roadmapCmd.Args(roadmapCmd, []string{})
		if err != nil {
			t.Errorf("roadmap should accept no arguments, got error: %v", err)
		}
	})

	t.Run("rejects_arguments", func(t *testing.T) {
		err := roadmapCmd.Args(roadmapCmd, []string{"unexpected"})
		if err == nil {
			t.Error("roadmap should reject arguments")
		}
	})
}

// TestSDLCSubcommandCount verifies the expected number of subcommands.
func TestSDLCSubcommandCount(t *testing.T) {
	expectedCount := 8 // prfaq, concept, persona, usecase, hla, hld, lld, roadmap
	actualCount := len(sdlcCmd.Commands())
	if actualCount != expectedCount {
		t.Errorf("expected %d subcommands, got %d", expectedCount, actualCount)
	}
}

// TestSDLCLongDescriptionContainsSubcommands verifies the long description lists all subcommands.
func TestSDLCLongDescriptionContainsSubcommands(t *testing.T) {
	subcommands := []string{
		"prfaq",
		"concept",
		"persona",
		"usecase",
		"hla",
		"hld",
		"lld",
		"roadmap",
	}

	for _, subcmd := range subcommands {
		if !strings.Contains(sdlcCmd.Long, subcmd) {
			t.Errorf("sdlcCmd.Long should contain subcommand %q", subcmd)
		}
	}
}

// TestSDLCLongDescriptionContainsExamples verifies the long description contains examples.
func TestSDLCLongDescriptionContainsExamples(t *testing.T) {
	if !strings.Contains(sdlcCmd.Long, "Examples:") {
		t.Error("sdlcCmd.Long should contain 'Examples:'")
	}
	if !strings.Contains(sdlcCmd.Long, "kdo sdlc") {
		t.Error("sdlcCmd.Long should contain example commands starting with 'kdo sdlc'")
	}
}
