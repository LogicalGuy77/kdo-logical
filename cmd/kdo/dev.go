package main

import (
	"github.com/spf13/cobra"
)

var devCmd = &cobra.Command{
	Use:   "dev",
	Short: "Development workflow commands",
	Long: `Run development workflow commands for implementation and review.

The dev command group provides access to OpenCode slash commands that automate
development workflows including task management, implementation, and code review.

Available subcommands:
  tasks         List tasks for a feature
  implement     Implement a specific task
  implement-all Implement all tasks for a feature
  review        Review code changes
  design        Generate technical design documentation
  spec          Generate a feature specification
  feature       Create a new feature
  status        Show development status

Examples:
  kdo dev tasks
  kdo dev implement 1 my-feature
  kdo dev implement-all my-feature
  kdo dev review
  kdo dev design "authentication system"
  kdo dev spec my-feature
  kdo dev feature my-new-feature
  kdo dev status`,
}

// tasksCmd lists development tasks.
var tasksCmd = &cobra.Command{
	Use:   "tasks",
	Short: "List development tasks",
	Long: `List development tasks for the current project.

The tasks command displays all available development tasks that can be
implemented using the implement or implement-all commands.

Examples:
  kdo dev tasks`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("dev", "tasks", []string{})
	},
}

// implementCmd implements a specific task for a feature.
var implementCmd = &cobra.Command{
	Use:   "implement <task-id> <feature>",
	Short: "Implement a specific task for a feature",
	Long: `Implement a specific task for a feature.

The implement command executes the implementation of a single task identified
by its task ID within the context of a feature specification.

Arguments:
  task-id   The ID of the task to implement (e.g., "1", "2.1", "3")
  feature   The name of the feature containing the task

Examples:
  kdo dev implement 1 my-feature
  kdo dev implement 2.1 user-authentication
  kdo dev implement 3 api-endpoints`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("dev", "implement", args)
	},
}

// implementAllCmd implements all tasks for a feature.
var implementAllCmd = &cobra.Command{
	Use:   "implement-all <feature>",
	Short: "Implement all tasks for a feature",
	Long: `Implement all tasks for a feature.

The implement-all command executes the implementation of all tasks within
a feature specification in sequence.

Arguments:
  feature   The name of the feature to implement all tasks for

Examples:
  kdo dev implement-all my-feature
  kdo dev implement-all user-authentication
  kdo dev implement-all api-endpoints`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("dev", "implement-all", args)
	},
}

// reviewCmd reviews code changes.
var reviewCmd = &cobra.Command{
	Use:   "review",
	Short: "Review code changes",
	Long: `Review code changes in the current project.

The review command analyzes code changes and provides feedback on code quality,
potential issues, and suggestions for improvement.

Examples:
  kdo dev review`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("dev", "review", []string{})
	},
}

// designCmd generates technical design documentation.
var designCmd = &cobra.Command{
	Use:   "design <topic>",
	Short: "Generate technical design documentation",
	Long: `Generate technical design documentation for a topic.

The design command creates detailed technical design documentation including
architecture decisions, component interactions, and implementation guidelines.

Arguments:
  topic   The topic or feature to design

Examples:
  kdo dev design "authentication system"
  kdo dev design "API rate limiting"
  kdo dev design "database schema"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("dev", "design", args)
	},
}

// specCmd generates a feature specification.
var specCmd = &cobra.Command{
	Use:   "spec <feature>",
	Short: "Generate a feature specification",
	Long: `Generate a feature specification document.

The spec command creates a detailed specification for a feature including
requirements, acceptance criteria, and implementation details.

Arguments:
  feature   The name of the feature to specify

Examples:
  kdo dev spec my-feature
  kdo dev spec user-authentication
  kdo dev spec api-endpoints`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("dev", "spec", args)
	},
}

// featureCmd creates a new feature.
var featureCmd = &cobra.Command{
	Use:   "feature <name>",
	Short: "Create a new feature",
	Long: `Create a new feature with the specified name.

The feature command initializes a new feature including its specification
structure and initial documentation.

Arguments:
  name   The name of the feature to create

Examples:
  kdo dev feature my-new-feature
  kdo dev feature user-authentication
  kdo dev feature api-endpoints`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("dev", "feature", args)
	},
}

// devStatusCmd shows development status.
var devStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show development status",
	Long: `Show the current development status.

The status command displays information about the current development state
including active tasks, progress, and any pending items.

Examples:
  kdo dev status`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("dev", "status", []string{})
	},
}

func init() {
	rootCmd.AddCommand(devCmd)
	devCmd.AddCommand(tasksCmd)
	devCmd.AddCommand(implementCmd)
	devCmd.AddCommand(implementAllCmd)
	devCmd.AddCommand(reviewCmd)
	devCmd.AddCommand(designCmd)
	devCmd.AddCommand(specCmd)
	devCmd.AddCommand(featureCmd)
	devCmd.AddCommand(devStatusCmd)
}
