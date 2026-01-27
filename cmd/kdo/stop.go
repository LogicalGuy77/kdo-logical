package main

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"github.com/actualyze-ai/kdo/internal/adapters/cli"
	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	containeruc "github.com/actualyze-ai/kdo/internal/usecases/container"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	stopForce   bool
	stopTimeout int
	stopAll     bool
	stopName    string
	stopRemove  bool
)

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the running KodeOps container",
	Long: `Stop a running KodeOps container gracefully.

Examples:
  kdo stop
  kdo stop --force
  kdo stop --timeout 30
  kdo stop --name my-kdo
  kdo stop --all`,
	RunE: runStop,
}

func init() {
	stopCmd.Flags().BoolVarP(&stopForce, "force", "f", false, "force stop immediately")
	stopCmd.Flags().IntVar(&stopTimeout, "timeout", -1, "seconds to wait before force stop")
	stopCmd.Flags().BoolVar(&stopAll, "all", false, "stop all running KodeOps containers")
	stopCmd.Flags().StringVar(&stopName, "name", "", "stop specific container by name")
	stopCmd.Flags().BoolVar(&stopRemove, "remove", false, "remove container after stopping")
	stopCmd.Flags().BoolVar(&stopRemove, "rm", false, "remove container after stopping")
	registerContainerNameCompletion(stopCmd)
}

// runStop executes the stop command by wiring dependencies and delegating to the handler.
func runStop(cmd *cobra.Command, _ []string) error {
	ctx := cmd.Context()

	dockerClient, containerRepo, err := createStopDockerDependencies()
	if err != nil {
		return err
	}
	defer func() { _ = dockerClient.Close() }()

	targets, err := resolveStopTargets(ctx, dockerClient)
	if err != nil {
		return err
	}

	if len(targets) == 0 {
		printInfo("No running KodeOps containers found.")
		return nil
	}

	timeout := resolveStopTimeout(cmd)

	return stopTargetContainers(ctx, containerRepo, dockerClient, targets, timeout)
}

// createStopDockerDependencies creates the Docker client and container repository.
func createStopDockerDependencies() (*dockeradapter.Client, *dockeradapter.ContainerAdapter, error) {
	dockerClient, err := ensureDocker()
	if err != nil {
		return nil, nil, err
	}
	containerRepo := dockeradapter.NewContainerAdapter(dockerClient.Client())
	return dockerClient, containerRepo, nil
}

// resolveStopTargets determines which containers to stop based on flags.
func resolveStopTargets(ctx context.Context, client *dockeradapter.Client) ([]dockeradapter.ContainerInfo, error) {
	containers, err := client.ListKDOContainers(ctx, true)
	if err != nil {
		return nil, err
	}

	running := filterRunningContainers(containers)

	if len(running) == 0 {
		return nil, nil
	}

	return selectStopTargets(containers, running)
}

// filterRunningContainers filters containers to only running ones.
func filterRunningContainers(containers []dockeradapter.ContainerInfo) []dockeradapter.ContainerInfo {
	var running []dockeradapter.ContainerInfo
	for i := range containers {
		if containers[i].State == "running" {
			running = append(running, containers[i])
		}
	}
	return running
}

// selectStopTargets selects which containers to stop based on flags.
func selectStopTargets(all, running []dockeradapter.ContainerInfo) ([]dockeradapter.ContainerInfo, error) {
	if stopName != "" {
		return selectByName(all, stopName)
	}

	if stopAll {
		return running, nil
	}

	if len(running) == 1 {
		return running, nil
	}

	return promptForSelection(running)
}

// selectByName selects a container by name.
func selectByName(containers []dockeradapter.ContainerInfo, name string) ([]dockeradapter.ContainerInfo, error) {
	ctr, ok := selectContainerByName(containers, name)
	if !ok {
		return nil, internalErrors.ErrContainerNotFound
	}

	if ctr.State != "running" {
		printInfo(fmt.Sprintf("Container %s is not running.", name))
		return nil, nil
	}

	return []dockeradapter.ContainerInfo{*ctr}, nil
}

// promptForSelection prompts the user to select a container.
func promptForSelection(running []dockeradapter.ContainerInfo) ([]dockeradapter.ContainerInfo, error) {
	reader := bufio.NewReader(os.Stdin)
	selected, err := promptSelectContainer(reader, running)
	if err != nil {
		return nil, err
	}
	return []dockeradapter.ContainerInfo{*selected}, nil
}

// resolveStopTimeout determines the timeout value based on flags.
func resolveStopTimeout(cmd *cobra.Command) int {
	timeout := viper.GetInt("stop-timeout")
	if cmd.Flags().Changed("timeout") {
		timeout = stopTimeout
	}
	if stopForce {
		timeout = 0
	}
	return timeout
}

// stopTargetContainers stops all target containers using the handler.
func stopTargetContainers(
	ctx context.Context,
	repo *dockeradapter.ContainerAdapter,
	client *dockeradapter.Client,
	targets []dockeradapter.ContainerInfo,
	timeout int,
) error {
	for i := range targets {
		if err := stopSingleContainer(ctx, repo, &targets[i], timeout); err != nil {
			return err
		}

		if stopRemove {
			if err := client.RemoveContainer(ctx, targets[i].ID, true); err != nil {
				return err
			}
		}
	}
	return nil
}

// stopSingleContainer stops a single container using the handler.
func stopSingleContainer(
	ctx context.Context,
	repo *dockeradapter.ContainerAdapter,
	ctr *dockeradapter.ContainerInfo,
	timeout int,
) error {
	args := cli.StopArgs{
		ID:      ctr.ID,
		Timeout: timeout,
		Force:   stopForce,
	}

	ui := &stopUIAdapter{containerName: ctr.Name}
	result, err := executeStopHandler(ctx, repo, args, ui)
	if err != nil {
		return err
	}

	if result != nil && result.Stopped {
		printSuccess(fmt.Sprintf("Stopped container %s", ctr.Name))
	}

	return nil
}

// executeStopHandler creates and executes the stop handler.
func executeStopHandler(
	ctx context.Context,
	repo *dockeradapter.ContainerAdapter,
	args cli.StopArgs,
	ui *stopUIAdapter,
) (*cli.StopResult, error) {
	useCase := containeruc.NewStopUseCase(repo)
	handler := cli.NewStopHandler(useCase, ui)

	if err := handler.Handle(ctx, args); err != nil {
		return nil, err
	}

	return ui.lastResult, nil
}

// stopUIAdapter implements cli.StopUIAdapter for the stop command.
type stopUIAdapter struct {
	containerName string
	lastResult    *cli.StopResult
	lastError     error
}

// RenderStopSuccess stores the result for later processing.
func (a *stopUIAdapter) RenderStopSuccess(result cli.StopResult) error {
	a.lastResult = &result
	return nil
}

// RenderError stores the error for later processing.
func (a *stopUIAdapter) RenderError(err error) error {
	a.lastError = err
	return err
}
