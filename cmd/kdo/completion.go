package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion",
	Short: "Generate shell completion scripts",
	Long: `Generate completion scripts for supported shells.

Examples:
  kdo completion bash
  kdo completion zsh
  kdo completion fish
  kdo completion powershell`,
}

func init() {
	completionCmd.AddCommand(completionBashCmd)
	completionCmd.AddCommand(completionZshCmd)
	completionCmd.AddCommand(completionFishCmd)
	completionCmd.AddCommand(completionPowerShellCmd)
}

var completionBashCmd = &cobra.Command{
	Use:   "bash",
	Short: "Generate bash completion",
	Long: `Generate bash completion script.

To install on bash:
  kdo completion bash > /etc/bash_completion.d/kdo

Or for the current session:
  source <(kdo completion bash)`,
	Example: "kdo completion bash",
	RunE: func(cmd *cobra.Command, args []string) error {
		return rootCmd.GenBashCompletion(os.Stdout)
	},
}

var completionZshCmd = &cobra.Command{
	Use:   "zsh",
	Short: "Generate zsh completion",
	Long: `Generate zsh completion script.

To install on zsh:
  mkdir -p ~/.zsh/completion
  kdo completion zsh > ~/.zsh/completion/_kdo
  echo 'fpath+=(~/.zsh/completion)' >> ~/.zshrc
  autoload -U compinit && compinit`,
	Example: "kdo completion zsh",
	RunE: func(cmd *cobra.Command, args []string) error {
		return rootCmd.GenZshCompletion(os.Stdout)
	},
}

var completionFishCmd = &cobra.Command{
	Use:   "fish",
	Short: "Generate fish completion",
	Long: `Generate fish completion script.

To install on fish:
  kdo completion fish > ~/.config/fish/completions/kdo.fish`,
	Example: "kdo completion fish",
	RunE: func(cmd *cobra.Command, args []string) error {
		return rootCmd.GenFishCompletion(os.Stdout, true)
	},
}

var completionPowerShellCmd = &cobra.Command{
	Use:   "powershell",
	Short: "Generate PowerShell completion",
	Long: `Generate PowerShell completion script.

To install on PowerShell:
  kdo completion powershell > kdo.ps1
  . ./kdo.ps1`,
	Example: "kdo completion powershell",
	RunE: func(cmd *cobra.Command, args []string) error {
		_, _ = fmt.Fprint(os.Stdout, "# PowerShell completion\n")
		return rootCmd.GenPowerShellCompletionWithDesc(os.Stdout)
	},
}
