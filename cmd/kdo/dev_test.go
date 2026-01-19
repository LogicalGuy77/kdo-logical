package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestDevCommandRegistration verifies devCmd is registered as a subcommand of rootCmd.
func TestDevCommandRegistration(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "dev" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("dev command not registered in rootCmd")
	}
}

// TestDevCommandHasRequiredFields verifies devCmd has all required fields.
func TestDevCommandHasRequiredFields(t *testing.T) {
	if devCmd.Use != "dev" {
		t.Errorf("expected Use to be 'dev', got %q", devCmd.Use)
	}
	if devCmd.Short == "" {
		t.Error("devCmd.Short should not be empty")
	}
	if devCmd.Long == "" {
		t.Error("devCmd.Long should not be empty")
	}
}

// TestDevSubcommandRegistration verifies all expected subcommands are registered.
func TestDevSubcommandRegistration(t *testing.T) {
	expectedSubcommands := []string{
		"tasks",
		"implement",
		"implement-all",
		"review",
		"design",
		"spec",
		"feature",
		"status",
	}

	registeredCmds := make(map[string]bool)
	for _, cmd := range devCmd.Commands() {
		registeredCmds[cmd.Name()] = true
	}

	for _, expected := range expectedSubcommands {
		if !registeredCmds[expected] {
			t.Errorf("expected subcommand %q not registered in devCmd", expected)
		}
	}
}

// TestDevSubcommandsHaveRequiredFields verifies all subcommands have required fields.
func TestDevSubcommandsHaveRequiredFields(t *testing.T) {
	for _, cmd := range devCmd.Commands() {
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

// TestDevSubcommandsHaveExamples verifies all subcommands have examples.
func TestDevSubcommandsHaveExamples(t *testing.T) {
	for _, cmd := range devCmd.Commands() {
		t.Run(cmd.Name(), func(t *testing.T) {
			hasExample := cmd.Example != "" || strings.Contains(cmd.Long, "Examples:")
			if !hasExample {
				t.Errorf("subcommand %q missing examples", cmd.Name())
			}
		})
	}
}

// TestDevCommandsRequiringArguments verifies commands that require arguments.
func TestDevCommandsRequiringArguments(t *testing.T) {
	commandsWithArgs := map[string]int{
		"implement":     2, // <task-id> <feature>
		"implement-all": 1, // <feature>
		"design":        1, // <topic>
		"spec":          1, // <feature>
		"feature":       1, // <name>
	}

	for _, cmd := range devCmd.Commands() {
		expectedArgs, requiresArgs := commandsWithArgs[cmd.Name()]
		if requiresArgs {
			t.Run(cmd.Name()+"_requires_args", func(t *testing.T) {
				// Verify the command has Args set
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

// TestDevCommandsWithoutArguments verifies commands that don't require arguments.
func TestDevCommandsWithoutArguments(t *testing.T) {
	commandsWithoutArgs := []string{
		"tasks",
		"review",
		"status",
	}

	for _, cmdName := range commandsWithoutArgs {
		t.Run(cmdName+"_no_args", func(t *testing.T) {
			var cmd *cobra.Command
			for _, c := range devCmd.Commands() {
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

// TestDevHelpOutput verifies the dev --help output contains expected information.
// Validates: Requirement 9.2 - WHEN a user runs `kdo dev --help`, THE KDO_CLI SHALL
// display all available development subcommands with descriptions.
func TestDevHelpOutput(t *testing.T) {
	buf := &bytes.Buffer{}

	// Generate help output directly using UsageString
	devCmd.SetOut(buf)
	if err := devCmd.Usage(); err != nil {
		t.Fatalf("failed to generate dev usage: %v", err)
	}

	output := buf.String()

	// Verify all subcommands are listed
	expectedSubcommands := []string{
		"tasks",
		"implement",
		"implement-all",
		"review",
		"design",
		"spec",
		"feature",
		"status",
	}

	for _, subcmd := range expectedSubcommands {
		if !strings.Contains(output, subcmd) {
			t.Errorf("help output should contain subcommand %q", subcmd)
		}
	}

	// Verify descriptions are present (check Short descriptions of subcommands)
	for _, cmd := range devCmd.Commands() {
		if cmd.Short == "" {
			t.Errorf("subcommand %q should have a Short description", cmd.Name())
		}
		if !strings.Contains(output, cmd.Short) {
			t.Errorf("help output should contain description %q for subcommand %q", cmd.Short, cmd.Name())
		}
	}
}

// TestDevSubcommandHelpOutput verifies individual subcommand help output.
// Validates: Requirement 9.4 - WHEN a user runs `kdo <group> <command> --help`,
// THE KDO_CLI SHALL display usage, arguments, and flags for that command.
func TestDevSubcommandHelpOutput(t *testing.T) {
	testCases := []struct {
		name           string
		expectedUsage  string
		expectedInHelp []string
	}{
		{"tasks", "tasks", []string{"tasks", "list"}},
		{"implement", "implement <task-id> <feature>", []string{"implement", "task"}},
		{"implement-all", "implement-all <feature>", []string{"implement", "all", "feature"}},
		{"review", "review", []string{"review", "code"}},
		{"design", "design <topic>", []string{"design", "topic"}},
		{"spec", "spec <feature>", []string{"spec", "feature"}},
		{"feature", "feature <name>", []string{"feature", "name"}},
		{"status", "status", []string{"status"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			verifyDevSubcommandHelp(t, tc.name, tc.expectedUsage, tc.expectedInHelp)
		})
	}
}

// verifyDevSubcommandHelp is a helper function to verify subcommand help output.
func verifyDevSubcommandHelp(t *testing.T, name, expectedUsage string, expectedInHelp []string) {
	t.Helper()

	var cmd *cobra.Command
	for _, c := range devCmd.Commands() {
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

// TestDevTasksUsage verifies the tasks command usage string.
func TestDevTasksUsage(t *testing.T) {
	if tasksCmd.Use != "tasks" {
		t.Errorf("expected Use to be 'tasks', got %q", tasksCmd.Use)
	}
}

// TestDevImplementUsage verifies the implement command usage string.
func TestDevImplementUsage(t *testing.T) {
	if implementCmd.Use != "implement <task-id> <feature>" {
		t.Errorf("expected Use to be 'implement <task-id> <feature>', got %q", implementCmd.Use)
	}
}

// TestDevImplementAllUsage verifies the implement-all command usage string.
func TestDevImplementAllUsage(t *testing.T) {
	if implementAllCmd.Use != "implement-all <feature>" {
		t.Errorf("expected Use to be 'implement-all <feature>', got %q", implementAllCmd.Use)
	}
}

// TestDevReviewUsage verifies the review command usage string.
func TestDevReviewUsage(t *testing.T) {
	if reviewCmd.Use != "review" {
		t.Errorf("expected Use to be 'review', got %q", reviewCmd.Use)
	}
}

// TestDevDesignUsage verifies the design command usage string.
func TestDevDesignUsage(t *testing.T) {
	if designCmd.Use != "design <topic>" {
		t.Errorf("expected Use to be 'design <topic>', got %q", designCmd.Use)
	}
}

// TestDevSpecUsage verifies the spec command usage string.
func TestDevSpecUsage(t *testing.T) {
	if specCmd.Use != "spec <feature>" {
		t.Errorf("expected Use to be 'spec <feature>', got %q", specCmd.Use)
	}
}

// TestDevFeatureUsage verifies the feature command usage string.
func TestDevFeatureUsage(t *testing.T) {
	if featureCmd.Use != "feature <name>" {
		t.Errorf("expected Use to be 'feature <name>', got %q", featureCmd.Use)
	}
}

// TestDevStatusUsage verifies the status command usage string.
func TestDevStatusUsage(t *testing.T) {
	if devStatusCmd.Use != "status" {
		t.Errorf("expected Use to be 'status', got %q", devStatusCmd.Use)
	}
}

// TestDevArgumentParsingTasks verifies argument parsing for tasks command.
func TestDevArgumentParsingTasks(t *testing.T) {
	t.Run("accepts_no_arguments", func(t *testing.T) {
		err := tasksCmd.Args(tasksCmd, []string{})
		if err != nil {
			t.Errorf("tasks should accept no arguments, got error: %v", err)
		}
	})

	t.Run("rejects_arguments", func(t *testing.T) {
		err := tasksCmd.Args(tasksCmd, []string{"unexpected"})
		if err == nil {
			t.Error("tasks should reject arguments")
		}
	})
}

// TestDevArgumentParsingImplement verifies argument parsing for implement command.
func TestDevArgumentParsingImplement(t *testing.T) {
	t.Run("accepts_two_arguments", func(t *testing.T) {
		err := implementCmd.Args(implementCmd, []string{"1", "my-feature"})
		if err != nil {
			t.Errorf("implement should accept two arguments, got error: %v", err)
		}
	})

	t.Run("rejects_no_arguments", func(t *testing.T) {
		err := implementCmd.Args(implementCmd, []string{})
		if err == nil {
			t.Error("implement should reject no arguments")
		}
	})

	t.Run("rejects_single_argument", func(t *testing.T) {
		err := implementCmd.Args(implementCmd, []string{"1"})
		if err == nil {
			t.Error("implement should reject single argument")
		}
	})

	t.Run("rejects_three_arguments", func(t *testing.T) {
		err := implementCmd.Args(implementCmd, []string{"1", "feature", "extra"})
		if err == nil {
			t.Error("implement should reject three arguments")
		}
	})
}

// TestDevArgumentParsingImplementAll verifies argument parsing for implement-all command.
func TestDevArgumentParsingImplementAll(t *testing.T) {
	t.Run("accepts_single_argument", func(t *testing.T) {
		err := implementAllCmd.Args(implementAllCmd, []string{"my-feature"})
		if err != nil {
			t.Errorf("implement-all should accept single argument, got error: %v", err)
		}
	})

	t.Run("rejects_no_arguments", func(t *testing.T) {
		err := implementAllCmd.Args(implementAllCmd, []string{})
		if err == nil {
			t.Error("implement-all should reject no arguments")
		}
	})

	t.Run("rejects_multiple_arguments", func(t *testing.T) {
		err := implementAllCmd.Args(implementAllCmd, []string{"arg1", "arg2"})
		if err == nil {
			t.Error("implement-all should reject multiple arguments")
		}
	})
}

// TestDevArgumentParsingReview verifies argument parsing for review command.
func TestDevArgumentParsingReview(t *testing.T) {
	t.Run("accepts_no_arguments", func(t *testing.T) {
		err := reviewCmd.Args(reviewCmd, []string{})
		if err != nil {
			t.Errorf("review should accept no arguments, got error: %v", err)
		}
	})

	t.Run("rejects_arguments", func(t *testing.T) {
		err := reviewCmd.Args(reviewCmd, []string{"unexpected"})
		if err == nil {
			t.Error("review should reject arguments")
		}
	})
}

// TestDevArgumentParsingDesign verifies argument parsing for design command.
func TestDevArgumentParsingDesign(t *testing.T) {
	t.Run("accepts_single_argument", func(t *testing.T) {
		err := designCmd.Args(designCmd, []string{"authentication system"})
		if err != nil {
			t.Errorf("design should accept single argument, got error: %v", err)
		}
	})

	t.Run("rejects_no_arguments", func(t *testing.T) {
		err := designCmd.Args(designCmd, []string{})
		if err == nil {
			t.Error("design should reject no arguments")
		}
	})

	t.Run("rejects_multiple_arguments", func(t *testing.T) {
		err := designCmd.Args(designCmd, []string{"arg1", "arg2"})
		if err == nil {
			t.Error("design should reject multiple arguments")
		}
	})
}

// TestDevArgumentParsingSpec verifies argument parsing for spec command.
func TestDevArgumentParsingSpec(t *testing.T) {
	t.Run("accepts_single_argument", func(t *testing.T) {
		err := specCmd.Args(specCmd, []string{"my-feature"})
		if err != nil {
			t.Errorf("spec should accept single argument, got error: %v", err)
		}
	})

	t.Run("rejects_no_arguments", func(t *testing.T) {
		err := specCmd.Args(specCmd, []string{})
		if err == nil {
			t.Error("spec should reject no arguments")
		}
	})

	t.Run("rejects_multiple_arguments", func(t *testing.T) {
		err := specCmd.Args(specCmd, []string{"arg1", "arg2"})
		if err == nil {
			t.Error("spec should reject multiple arguments")
		}
	})
}

// TestDevArgumentParsingFeature verifies argument parsing for feature command.
func TestDevArgumentParsingFeature(t *testing.T) {
	t.Run("accepts_single_argument", func(t *testing.T) {
		err := featureCmd.Args(featureCmd, []string{"my-new-feature"})
		if err != nil {
			t.Errorf("feature should accept single argument, got error: %v", err)
		}
	})

	t.Run("rejects_no_arguments", func(t *testing.T) {
		err := featureCmd.Args(featureCmd, []string{})
		if err == nil {
			t.Error("feature should reject no arguments")
		}
	})

	t.Run("rejects_multiple_arguments", func(t *testing.T) {
		err := featureCmd.Args(featureCmd, []string{"arg1", "arg2"})
		if err == nil {
			t.Error("feature should reject multiple arguments")
		}
	})
}

// TestDevArgumentParsingStatus verifies argument parsing for status command.
func TestDevArgumentParsingStatus(t *testing.T) {
	t.Run("accepts_no_arguments", func(t *testing.T) {
		err := devStatusCmd.Args(devStatusCmd, []string{})
		if err != nil {
			t.Errorf("status should accept no arguments, got error: %v", err)
		}
	})

	t.Run("rejects_arguments", func(t *testing.T) {
		err := devStatusCmd.Args(devStatusCmd, []string{"unexpected"})
		if err == nil {
			t.Error("status should reject arguments")
		}
	})
}

// TestDevSubcommandCount verifies the expected number of subcommands.
func TestDevSubcommandCount(t *testing.T) {
	expectedCount := 8 // tasks, implement, implement-all, review, design, spec, feature, status
	actualCount := len(devCmd.Commands())
	if actualCount != expectedCount {
		t.Errorf("expected %d subcommands, got %d", expectedCount, actualCount)
	}
}

// TestDevLongDescriptionContainsSubcommands verifies the long description lists all subcommands.
func TestDevLongDescriptionContainsSubcommands(t *testing.T) {
	subcommands := []string{
		"tasks",
		"implement",
		"implement-all",
		"review",
		"design",
		"spec",
		"feature",
		"status",
	}

	for _, subcmd := range subcommands {
		if !strings.Contains(devCmd.Long, subcmd) {
			t.Errorf("devCmd.Long should contain subcommand %q", subcmd)
		}
	}
}

// TestDevLongDescriptionContainsExamples verifies the long description contains examples.
func TestDevLongDescriptionContainsExamples(t *testing.T) {
	if !strings.Contains(devCmd.Long, "Examples:") {
		t.Error("devCmd.Long should contain 'Examples:'")
	}
	if !strings.Contains(devCmd.Long, "kdo dev") {
		t.Error("devCmd.Long should contain example commands starting with 'kdo dev'")
	}
}

// TestDevImplementRequiresTwoArgs verifies implement command requires exactly 2 arguments.
func TestDevImplementRequiresTwoArgs(t *testing.T) {
	testCases := []struct {
		name      string
		args      []string
		wantError bool
	}{
		{"no_args", []string{}, true},
		{"one_arg", []string{"1"}, true},
		{"two_args", []string{"1", "feature"}, false},
		{"three_args", []string{"1", "feature", "extra"}, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := implementCmd.Args(implementCmd, tc.args)
			if tc.wantError && err == nil {
				t.Errorf("expected error for args %v", tc.args)
			}
			if !tc.wantError && err != nil {
				t.Errorf("unexpected error for args %v: %v", tc.args, err)
			}
		})
	}
}

// TestDevCommandsWithSingleArgument verifies commands that require exactly 1 argument.
func TestDevCommandsWithSingleArgument(t *testing.T) {
	singleArgCommands := []struct {
		name string
		cmd  *cobra.Command
	}{
		{"implement-all", implementAllCmd},
		{"design", designCmd},
		{"spec", specCmd},
		{"feature", featureCmd},
	}

	for _, tc := range singleArgCommands {
		t.Run(tc.name, func(t *testing.T) {
			// Should accept exactly 1 argument
			err := tc.cmd.Args(tc.cmd, []string{"test-arg"})
			if err != nil {
				t.Errorf("%s should accept single argument, got error: %v", tc.name, err)
			}

			// Should reject 0 arguments
			err = tc.cmd.Args(tc.cmd, []string{})
			if err == nil {
				t.Errorf("%s should reject no arguments", tc.name)
			}

			// Should reject 2 arguments
			err = tc.cmd.Args(tc.cmd, []string{"arg1", "arg2"})
			if err == nil {
				t.Errorf("%s should reject multiple arguments", tc.name)
			}
		})
	}
}

// TestDevCommandsWithNoArguments verifies commands that require no arguments.
func TestDevCommandsWithNoArguments(t *testing.T) {
	noArgCommands := []struct {
		name string
		cmd  *cobra.Command
	}{
		{"tasks", tasksCmd},
		{"review", reviewCmd},
		{"status", devStatusCmd},
	}

	for _, tc := range noArgCommands {
		t.Run(tc.name, func(t *testing.T) {
			// Should accept 0 arguments
			err := tc.cmd.Args(tc.cmd, []string{})
			if err != nil {
				t.Errorf("%s should accept no arguments, got error: %v", tc.name, err)
			}

			// Should reject any arguments
			err = tc.cmd.Args(tc.cmd, []string{"unexpected"})
			if err == nil {
				t.Errorf("%s should reject arguments", tc.name)
			}
		})
	}
}
