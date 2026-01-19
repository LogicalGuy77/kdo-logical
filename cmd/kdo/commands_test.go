package main

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestCommandsHaveHelp(t *testing.T) {
	commands := collectCommands(rootCmd)
	for _, cmd := range commands {
		if cmd.Hidden || cmd.Name() == "help" || cmd.IsAdditionalHelpTopicCommand() {
			continue
		}
		if cmd.Use == "" {
			t.Fatalf("command missing Use: %v", cmd.CommandPath())
		}
		if cmd.Short == "" {
			t.Fatalf("command missing Short: %v", cmd.CommandPath())
		}
		if cmd.Long == "" {
			t.Fatalf("command missing Long: %v", cmd.CommandPath())
		}
		hasExample := cmd.Example != "" || strings.Contains(cmd.Long, "Examples:")
		if !hasExample {
			t.Fatalf("command missing Examples: %v", cmd.CommandPath())
		}
	}
}

func collectCommands(cmd *cobra.Command) []*cobra.Command {
	var all []*cobra.Command
	all = append(all, cmd)
	for _, sub := range cmd.Commands() {
		all = append(all, collectCommands(sub)...)
	}
	return all
}
