package main

import (
	"context"
	"os"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	execWorkdir string
	execUser    string
	execNoTTY   bool
	execName    string
)

var execCmd = &cobra.Command{
	Use:   "exec [command]",
	Short: "Execute a command inside the container",
	Long: `Execute a command inside the running KodeOps container.

Examples:
  kdo exec
  kdo exec ls -la
  kdo exec --workdir /workspace ls
  kdo exec --user root bash`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := ensureDocker()
		if err != nil {
			return err
		}
		defer func() {
			_ = client.Close()
		}()

		ctx := context.Background()
		containers, err := client.ListKDOContainers(ctx, false)
		if err != nil {
			return err
		}
		if len(containers) == 0 {
			return internalErrors.ErrContainerNotRunning
		}

		var target *dockeradapter.ContainerInfo
		if execName != "" {
			if ctr, ok := selectContainerByName(containers, execName); ok {
				target = ctr
			} else {
				return internalErrors.ErrContainerNotRunning
			}
		} else {
			target = &containers[0]
		}

		command := execCommand(args)

		options := dockeradapter.ExecOptions{
			Interactive: true,
			TTY:         !execNoTTY,
			WorkDir:     execWorkdir,
			User:        execUser,
		}

		if options.TTY && term.IsTerminal(int(os.Stdin.Fd())) {
			state, err := term.MakeRaw(int(os.Stdin.Fd()))
			if err != nil {
				return err
			}
			defer func() {
				_ = term.Restore(int(os.Stdin.Fd()), state)
			}()
		}

		return client.ExecInContainer(ctx, target.ID, command, options)
	},
}

func init() {
	execCmd.Flags().StringVar(&execWorkdir, "workdir", "", "working directory inside container")
	execCmd.Flags().StringVar(&execUser, "user", "", "user to run command as")
	execCmd.Flags().BoolVar(&execNoTTY, "no-tty", false, "disable TTY allocation")
	execCmd.Flags().StringVar(&execName, "name", "", "container name")
	registerContainerNameCompletion(execCmd)
}

func execCommand(args []string) []string {
	if len(args) == 0 {
		return []string{"/bin/bash"}
	}
	return args
}
