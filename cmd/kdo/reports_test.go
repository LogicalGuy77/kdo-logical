package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestReportsCommandRegistration verifies reportsCmd is registered as a subcommand of rootCmd.
func TestReportsCommandRegistration(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "reports" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("reports command not registered in rootCmd")
	}
}

// TestReportsCommandHasRequiredFields verifies reportsCmd has all required fields.
func TestReportsCommandHasRequiredFields(t *testing.T) {
	if reportsCmd.Use != "reports" {
		t.Errorf("expected Use to be 'reports', got %q", reportsCmd.Use)
	}
	if reportsCmd.Short == "" {
		t.Error("reportsCmd.Short should not be empty")
	}
	if reportsCmd.Long == "" {
		t.Error("reportsCmd.Long should not be empty")
	}
}

// TestReportsSubcommandRegistration verifies all expected subcommands are registered.
// Validates: Requirements 3.2, 3.3, 3.4
func TestReportsSubcommandRegistration(t *testing.T) {
	expectedSubcommands := []string{
		"wbr",
		"mbr",
		"qbr",
	}

	registeredCmds := make(map[string]bool)
	for _, cmd := range reportsCmd.Commands() {
		registeredCmds[cmd.Name()] = true
	}

	for _, expected := range expectedSubcommands {
		if !registeredCmds[expected] {
			t.Errorf("expected subcommand %q not registered in reportsCmd", expected)
		}
	}
}

// TestReportsSubcommandsHaveRequiredFields verifies all subcommands have required fields.
func TestReportsSubcommandsHaveRequiredFields(t *testing.T) {
	for _, cmd := range reportsCmd.Commands() {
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

// TestReportsSubcommandsHaveExamples verifies all subcommands have examples.
func TestReportsSubcommandsHaveExamples(t *testing.T) {
	for _, cmd := range reportsCmd.Commands() {
		t.Run(cmd.Name(), func(t *testing.T) {
			hasExample := cmd.Example != "" || strings.Contains(cmd.Long, "Examples:")
			if !hasExample {
				t.Errorf("subcommand %q missing examples", cmd.Name())
			}
		})
	}
}

// TestReportsCommandsWithoutArguments verifies all reports commands don't require arguments.
// Validates: Requirements 3.2, 3.3, 3.4 - all reports commands take no arguments
func TestReportsCommandsWithoutArguments(t *testing.T) {
	commandsWithoutArgs := []string{
		"wbr",
		"mbr",
		"qbr",
	}

	for _, cmdName := range commandsWithoutArgs {
		t.Run(cmdName+"_no_args", func(t *testing.T) {
			var cmd *cobra.Command
			for _, c := range reportsCmd.Commands() {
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

// TestReportsHelpOutput verifies the reports --help output contains expected information.
// Validates: Requirement 9.3 - WHEN a user runs `kdo reports --help`, THE KDO_CLI SHALL
// display all available report subcommands with descriptions.
func TestReportsHelpOutput(t *testing.T) {
	buf := &bytes.Buffer{}

	// Generate help output directly using UsageString
	reportsCmd.SetOut(buf)
	if err := reportsCmd.Usage(); err != nil {
		t.Fatalf("failed to generate reports usage: %v", err)
	}

	output := buf.String()

	// Verify all subcommands are listed
	expectedSubcommands := []string{
		"wbr",
		"mbr",
		"qbr",
	}

	for _, subcmd := range expectedSubcommands {
		if !strings.Contains(output, subcmd) {
			t.Errorf("help output should contain subcommand %q", subcmd)
		}
	}

	// Verify descriptions are present (check Short descriptions of subcommands)
	for _, cmd := range reportsCmd.Commands() {
		if cmd.Short == "" {
			t.Errorf("subcommand %q should have a Short description", cmd.Name())
		}
		if !strings.Contains(output, cmd.Short) {
			t.Errorf("help output should contain description %q for subcommand %q", cmd.Short, cmd.Name())
		}
	}
}

// TestReportsSubcommandHelpOutput verifies individual subcommand help output.
// Validates: Requirement 9.4 - WHEN a user runs `kdo <group> <command> --help`,
// THE KDO_CLI SHALL display usage, arguments, and flags for that command.
func TestReportsSubcommandHelpOutput(t *testing.T) {
	testCases := []struct {
		name           string
		expectedUsage  string
		expectedInHelp []string
	}{
		{"wbr", "wbr", []string{"Weekly Business Review", "WBR"}},
		{"mbr", "mbr", []string{"Monthly Business Review", "MBR"}},
		{"qbr", "qbr", []string{"Quarterly Business Review", "QBR"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			verifyReportsSubcommandHelp(t, tc.name, tc.expectedUsage, tc.expectedInHelp)
		})
	}
}

// verifyReportsSubcommandHelp is a helper function to verify subcommand help output.
func verifyReportsSubcommandHelp(t *testing.T, name, expectedUsage string, expectedInHelp []string) {
	t.Helper()

	var cmd *cobra.Command
	for _, c := range reportsCmd.Commands() {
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
		if !strings.Contains(longDesc, expected) {
			t.Errorf("Long description should contain %q", expected)
		}
	}

	if !strings.Contains(longDesc, "Examples:") {
		t.Errorf("Long description should contain 'Examples:'")
	}
}

// TestReportsWbrUsage verifies the wbr command usage string.
func TestReportsWbrUsage(t *testing.T) {
	if wbrCmd.Use != "wbr" {
		t.Errorf("expected Use to be 'wbr', got %q", wbrCmd.Use)
	}
}

// TestReportsMbrUsage verifies the mbr command usage string.
func TestReportsMbrUsage(t *testing.T) {
	if mbrCmd.Use != "mbr" {
		t.Errorf("expected Use to be 'mbr', got %q", mbrCmd.Use)
	}
}

// TestReportsQbrUsage verifies the qbr command usage string.
func TestReportsQbrUsage(t *testing.T) {
	if qbrCmd.Use != "qbr" {
		t.Errorf("expected Use to be 'qbr', got %q", qbrCmd.Use)
	}
}

// TestReportsArgumentParsingWbr verifies argument parsing for wbr command.
// Validates: Requirement 3.2 - kdo reports wbr takes no arguments
func TestReportsArgumentParsingWbr(t *testing.T) {
	t.Run("accepts_no_arguments", func(t *testing.T) {
		err := wbrCmd.Args(wbrCmd, []string{})
		if err != nil {
			t.Errorf("wbr should accept no arguments, got error: %v", err)
		}
	})

	t.Run("rejects_arguments", func(t *testing.T) {
		err := wbrCmd.Args(wbrCmd, []string{"unexpected"})
		if err == nil {
			t.Error("wbr should reject arguments")
		}
	})
}

// TestReportsArgumentParsingMbr verifies argument parsing for mbr command.
// Validates: Requirement 3.3 - kdo reports mbr takes no arguments
func TestReportsArgumentParsingMbr(t *testing.T) {
	t.Run("accepts_no_arguments", func(t *testing.T) {
		err := mbrCmd.Args(mbrCmd, []string{})
		if err != nil {
			t.Errorf("mbr should accept no arguments, got error: %v", err)
		}
	})

	t.Run("rejects_arguments", func(t *testing.T) {
		err := mbrCmd.Args(mbrCmd, []string{"unexpected"})
		if err == nil {
			t.Error("mbr should reject arguments")
		}
	})
}

// TestReportsArgumentParsingQbr verifies argument parsing for qbr command.
// Validates: Requirement 3.4 - kdo reports qbr takes no arguments
func TestReportsArgumentParsingQbr(t *testing.T) {
	t.Run("accepts_no_arguments", func(t *testing.T) {
		err := qbrCmd.Args(qbrCmd, []string{})
		if err != nil {
			t.Errorf("qbr should accept no arguments, got error: %v", err)
		}
	})

	t.Run("rejects_arguments", func(t *testing.T) {
		err := qbrCmd.Args(qbrCmd, []string{"unexpected"})
		if err == nil {
			t.Error("qbr should reject arguments")
		}
	})
}

// TestReportsSubcommandCount verifies the expected number of subcommands.
func TestReportsSubcommandCount(t *testing.T) {
	expectedCount := 3 // wbr, mbr, qbr
	actualCount := len(reportsCmd.Commands())
	if actualCount != expectedCount {
		t.Errorf("expected %d subcommands, got %d", expectedCount, actualCount)
	}
}

// TestReportsLongDescriptionContainsSubcommands verifies the long description lists all subcommands.
func TestReportsLongDescriptionContainsSubcommands(t *testing.T) {
	subcommands := []string{
		"wbr",
		"mbr",
		"qbr",
	}

	for _, subcmd := range subcommands {
		if !strings.Contains(reportsCmd.Long, subcmd) {
			t.Errorf("reportsCmd.Long should contain subcommand %q", subcmd)
		}
	}
}

// TestReportsLongDescriptionContainsExamples verifies the long description contains examples.
func TestReportsLongDescriptionContainsExamples(t *testing.T) {
	if !strings.Contains(reportsCmd.Long, "Examples:") {
		t.Error("reportsCmd.Long should contain 'Examples:'")
	}
	if !strings.Contains(reportsCmd.Long, "kdo reports") {
		t.Error("reportsCmd.Long should contain example commands starting with 'kdo reports'")
	}
}
