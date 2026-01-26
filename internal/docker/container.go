package docker

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/pkg/stdcopy"

	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
)

// buildEnvVarsWithUserInfo adds user info to environment variables for the entrypoint.
func buildEnvVarsWithUserInfo(cfg ContainerConfig) map[string]string {
	envVars := cfg.EnvVars
	if envVars == nil {
		envVars = make(map[string]string)
	}
	if cfg.User != "" {
		envVars["KDO_USER"] = cfg.User
	}
	if cfg.UID > 0 {
		envVars["KDO_UID"] = fmt.Sprintf("%d", cfg.UID)
	}
	if cfg.GID > 0 {
		envVars["KDO_GID"] = fmt.Sprintf("%d", cfg.GID)
	}
	return envVars
}

// CreateContainer creates a new KDO container.
func (c *Client) CreateContainer(ctx context.Context, cfg ContainerConfig) (string, error) {
	exposedPorts, portBindings := buildPortBindings(cfg.Ports)
	envVars := buildEnvVarsWithUserInfo(cfg)

	containerCfg := &container.Config{
		Image:        cfg.Image,
		Tty:          cfg.Interactive,
		OpenStdin:    cfg.Interactive,
		AttachStdin:  cfg.Interactive,
		AttachStdout: true,
		AttachStderr: true,
		Env:          buildEnvSlice(envVars),
		WorkingDir:   "/workspace",
		Cmd:          cfg.Cmd,
		Entrypoint:   cfg.Entrypoint,
		ExposedPorts: exposedPorts,
		Labels: map[string]string{
			"com.kodeops.managed": "true",
			"com.kodeops.mode":    modeLabel(cfg.DevMode),
		},
	}

	hostCfg := &container.HostConfig{
		Mounts:       buildMounts(cfg.Mounts),
		PortBindings: portBindings,
	}

	resp, err := c.api.ContainerCreate(ctx, containerCfg, hostCfg, nil, nil, cfg.Name)
	if err != nil {
		return "", fmt.Errorf("failed to create container: %w", err)
	}

	return resp.ID, nil
}

// StartContainer starts a container by ID.
func (c *Client) StartContainer(ctx context.Context, containerID string) error {
	return c.api.ContainerStart(ctx, containerID, container.StartOptions{})
}

// StopContainer stops a container with timeout.
func (c *Client) StopContainer(ctx context.Context, containerID string, timeout int) error {
	timeoutSec := timeout
	return c.api.ContainerStop(ctx, containerID, container.StopOptions{
		Timeout: &timeoutSec,
	})
}

// RemoveContainer removes a container.
func (c *Client) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	return c.api.ContainerRemove(ctx, containerID, container.RemoveOptions{Force: force})
}

// ListKDOContainers lists all KDO-managed containers.
func (c *Client) ListKDOContainers(ctx context.Context, all bool) ([]ContainerInfo, error) {
	filterArgs := filters.NewArgs()
	filterArgs.Add("label", "com.kodeops.managed=true")

	containers, err := c.api.ContainerList(ctx, container.ListOptions{
		All:     all,
		Filters: filterArgs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
	}

	var result []ContainerInfo
	for i := range containers {
		ctr := containers[i]
		ports := make([]container.Port, 0, len(ctr.Ports))
		for _, port := range ctr.Ports {
			ports = append(ports, container.Port{
				IP:          port.IP,
				PrivatePort: port.PrivatePort,
				PublicPort:  port.PublicPort,
				Type:        port.Type,
			})
		}

		info := ContainerInfo{
			ID:      ctr.ID,
			Name:    trimContainerName(ctr.Names),
			Image:   ctr.Image,
			Status:  ctr.Status,
			State:   ctr.State,
			Created: formatCreatedTime(ctr.Created),
			Ports:   formatPorts(ports),
			Mode:    ctr.Labels["com.kodeops.mode"],
		}
		result = append(result, info)
	}

	return result, nil
}

// InspectContainer returns detailed container information.
func (c *Client) InspectContainer(ctx context.Context, containerID string) (container.InspectResponse, error) {
	return c.api.ContainerInspect(ctx, containerID)
}

// GetContainerLogs retrieves container logs.
func (c *Client) GetContainerLogs(ctx context.Context, containerID string, opts LogOptions) (io.ReadCloser, error) {
	return c.api.ContainerLogs(ctx, containerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     opts.Follow,
		Tail:       opts.Tail,
		Since:      opts.Since,
		Timestamps: opts.Timestamps,
	})
}

// AttachContainer attaches to a running container.
func (c *Client) AttachContainer(ctx context.Context, containerID string) (types.HijackedResponse, error) {
	return c.api.ContainerAttach(ctx, containerID, container.AttachOptions{
		Stream: true,
		Stdin:  true,
		Stdout: true,
		Stderr: true,
	})
}

// ExecInContainer executes a command in a running container.
func (c *Client) ExecInContainer(ctx context.Context, containerID string, cmd []string, opts ExecOptions) error {
	execCfg := container.ExecOptions{
		Cmd:          cmd,
		AttachStdin:  opts.Interactive,
		AttachStdout: true,
		AttachStderr: true,
		Tty:          opts.TTY,
		WorkingDir:   opts.WorkDir,
		User:         opts.User,
	}

	execID, err := c.api.ContainerExecCreate(ctx, containerID, execCfg)
	if err != nil {
		return fmt.Errorf("failed to create exec: %w", err)
	}

	resp, err := c.api.ContainerExecAttach(ctx, execID.ID, container.ExecAttachOptions{
		Tty: opts.TTY,
	})
	if err != nil {
		return fmt.Errorf("failed to attach to exec: %w", err)
	}
	defer resp.Close()

	if opts.Interactive {
		go func() {
			_, _ = io.Copy(resp.Conn, os.Stdin)
		}()
	}

	if opts.TTY {
		_, err = io.Copy(os.Stdout, resp.Reader)
	} else {
		_, err = stdcopy.StdCopy(os.Stdout, os.Stderr, resp.Reader)
	}

	return err
}

// RunCommand executes a command in a container with configurable output streams.
// This method wraps docker exec and supports streaming output via io.Writer.
func (c *Client) RunCommand(ctx context.Context, containerID string, cmd []string, opts RunOptions) error {
	execID, err := c.createExec(ctx, containerID, cmd, opts)
	if err != nil {
		return err
	}

	resp, err := c.attachExec(ctx, execID, opts.TTY)
	if err != nil {
		return err
	}
	defer resp.Close()

	c.handleStdin(resp, opts.Stdin)

	if err := c.streamOutput(resp, opts); err != nil {
		return err
	}

	return c.checkExecExitCode(ctx, execID)
}

// createExec creates an exec instance in the container.
func (c *Client) createExec(ctx context.Context, containerID string, cmd []string, opts RunOptions) (string, error) {
	execCfg := container.ExecOptions{
		Cmd:          cmd,
		AttachStdin:  opts.Stdin != nil,
		AttachStdout: true,
		AttachStderr: true,
		Tty:          opts.TTY,
		WorkingDir:   opts.WorkDir,
		User:         opts.User,
		Env:          opts.Env,
	}

	execID, err := c.api.ContainerExecCreate(ctx, containerID, execCfg)
	if err != nil {
		return "", fmt.Errorf("creating exec: %w", err)
	}

	return execID.ID, nil
}

// attachExec attaches to an exec instance.
func (c *Client) attachExec(ctx context.Context, execID string, tty bool) (types.HijackedResponse, error) {
	resp, err := c.api.ContainerExecAttach(ctx, execID, container.ExecAttachOptions{
		Tty: tty,
	})
	if err != nil {
		return types.HijackedResponse{}, fmt.Errorf("attaching to exec: %w", err)
	}

	return resp, nil
}

// handleStdin handles stdin in a separate goroutine if provided.
func (c *Client) handleStdin(resp types.HijackedResponse, stdin io.Reader) {
	if stdin == nil {
		return
	}

	go func() {
		_, _ = io.Copy(resp.Conn, stdin)
		if closer, ok := resp.Conn.(interface{ CloseWrite() error }); ok {
			_ = closer.CloseWrite()
		}
	}()
}

// streamOutput streams output to the provided writers.
func (c *Client) streamOutput(resp types.HijackedResponse, opts RunOptions) error {
	stdout := opts.Stdout
	stderr := opts.Stderr

	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}

	var err error
	if opts.TTY {
		_, err = io.Copy(stdout, resp.Reader)
	} else {
		_, err = stdcopy.StdCopy(stdout, stderr, resp.Reader)
	}

	if err != nil {
		return fmt.Errorf("streaming output: %w", err)
	}

	return nil
}

// checkExecExitCode checks the exit code of an exec instance.
func (c *Client) checkExecExitCode(ctx context.Context, execID string) error {
	inspectResp, err := c.api.ContainerExecInspect(ctx, execID)
	if err != nil {
		return fmt.Errorf("inspecting exec result: %w", err)
	}

	if inspectResp.ExitCode != 0 {
		return &ExecError{ExitCode: inspectResp.ExitCode}
	}

	return nil
}

// GetRunningKDOContainer returns the running KDO container if one exists.
// Returns nil if no KDO container is currently running.
func (c *Client) GetRunningKDOContainer(ctx context.Context) (*ContainerInfo, error) {
	filterArgs := filters.NewArgs()
	filterArgs.Add("label", "com.kodeops.managed=true")
	filterArgs.Add("status", "running")

	containers, err := c.api.ContainerList(ctx, container.ListOptions{
		Filters: filterArgs,
	})
	if err != nil {
		return nil, fmt.Errorf("listing running containers: %w", err)
	}

	if len(containers) == 0 {
		return nil, nil
	}

	// Return the first running KDO container (singleton pattern)
	ctr := containers[0]
	info := &ContainerInfo{
		ID:      ctr.ID,
		Name:    trimContainerName(ctr.Names),
		Image:   ctr.Image,
		Status:  ctr.Status,
		State:   ctr.State,
		Created: formatCreatedTime(ctr.Created),
		Mode:    ctr.Labels["com.kodeops.mode"],
	}

	return info, nil
}

// EnsureContainer ensures a KDO container is running, starting one if needed.
// Returns the container ID, whether it was newly started, and any error.
// This method enforces the singleton pattern - only one KDO container can run at a time.
// Returns ErrImageNotFound if the specified image is not available locally.
func (c *Client) EnsureContainer(ctx context.Context, cfg ContainerConfig) (containerID string, isNew bool, err error) {
	// Check for existing running KDO container
	existing, err := c.GetRunningKDOContainer(ctx)
	if err != nil {
		return "", false, fmt.Errorf("checking for running container: %w", err)
	}

	// If a container is already running, use it (singleton pattern)
	if existing != nil {
		return existing.ID, false, nil
	}

	// Validate that the image exists before attempting to create a container
	if cfg.Image != "" {
		exists, imageErr := c.ImageExists(ctx, cfg.Image)
		if imageErr != nil {
			return "", false, fmt.Errorf("checking image: %w", imageErr)
		}
		if !exists {
			return "", false, fmt.Errorf("%w: %s", internalErrors.ErrImageNotFound, cfg.Image)
		}
	}

	// No running container, create and start a new one
	containerID, err = c.CreateContainer(ctx, cfg)
	if err != nil {
		return "", false, fmt.Errorf("creating container: %w", err)
	}

	if err = c.StartContainer(ctx, containerID); err != nil {
		// Clean up the created container on start failure
		_ = c.RemoveContainer(ctx, containerID, true)
		return "", false, fmt.Errorf("starting container: %w", err)
	}

	return containerID, true, nil
}
