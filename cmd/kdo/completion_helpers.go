package main

import (
	"context"

	"github.com/spf13/cobra"
)

func registerContainerNameCompletion(cmd *cobra.Command) {
	_ = cmd.RegisterFlagCompletionFunc("name", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		client, err := ensureDocker()
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		defer func() {
			_ = client.Close()
		}()

		containers, err := client.ListKDOContainers(context.Background(), true)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}

		var results []string
		for i := range containers {
			ctr := containers[i]
			if toComplete == "" || (len(ctr.Name) >= len(toComplete) && ctr.Name[:len(toComplete)] == toComplete) {
				results = append(results, ctr.Name)
			}
		}

		return results, cobra.ShellCompDirectiveNoFileComp
	})
}
