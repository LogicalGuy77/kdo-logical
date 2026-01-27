// Package docker provides Docker adapter implementations for the container repository port.
package docker

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"

	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
)

// Client provides backward-compatible interface matching internal/docker.Client.
// This allows gradual migration from the old package to the new adapter.
type Client struct {
	raw       *client.Client
	container *ContainerAdapter
	image     *ImageAdapter
	exec      *ExecAdapter
	logs      *LogsAdapter
	timeout   time.Duration
}

// NewCompatClient creates a new backward-compatible Docker client.
func NewCompatClient() (*Client, error) {
	cli, err := NewClient()
	if err != nil {
		return nil, err
	}
	return &Client{
		raw:       cli,
		container: NewContainerAdapter(cli),
		image:     NewImageAdapter(cli),
		exec:      NewExecAdapter(cli),
		logs:      NewLogsAdapter(cli),
		timeout:   DefaultTimeout,
	}, nil
}

// NewDockerClient is an alias for NewCompatClient for backward compatibility.
//
// Deprecated: Use NewCompatClient instead.
func NewDockerClient() (*Client, error) {
	return NewCompatClient()
}

// Close closes the Docker client connection.
func (c *Client) Close() error {
	return c.raw.Close()
}

// Ping checks if Docker daemon is accessible.
func (c *Client) Ping(ctx context.Context) error {
	return Ping(ctx, c.raw)
}

// IsDockerRunning checks if Docker is installed and running.
func (c *Client) IsDockerRunning() bool {
	return IsDockerRunning(c.raw)
}

// Client returns the underlying Docker SDK client.
func (c *Client) Client() *client.Client {
	return c.raw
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
			LabelManaged: "true",
			LabelMode:    modeLabel(cfg.DevMode),
		},
	}

	hostCfg := &container.HostConfig{
		Mounts:       buildMounts(cfg.Mounts),
		PortBindings: portBindings,
	}

	resp, err := c.raw.ContainerCreate(ctx, containerCfg, hostCfg, nil, nil, cfg.Name)
	if err != nil {
		return "", fmt.Errorf("creating container: %w", err)
	}
	return resp.ID, nil
}

// StartContainer starts a container by ID.
func (c *Client) StartContainer(ctx context.Context, containerID string) error {
	return c.container.Start(ctx, containerID)
}

// StopContainer stops a container with timeout.
func (c *Client) StopContainer(ctx context.Context, containerID string, timeout int) error {
	return c.container.Stop(ctx, containerID, timeout)
}

// RemoveContainer removes a container.
func (c *Client) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	return c.container.Remove(ctx, containerID, force)
}

// ListKDOContainers lists all KDO-managed containers.
func (c *Client) ListKDOContainers(ctx context.Context, all bool) ([]ContainerInfo, error) {
	filterArgs := filters.NewArgs()
	filterArgs.Add("label", LabelManaged+"=true")

	containers, err := c.raw.ContainerList(ctx, container.ListOptions{
		All:     all,
		Filters: filterArgs,
	})
	if err != nil {
		return nil, fmt.Errorf("listing containers: %w", err)
	}

	return c.containersToInfo(containers), nil
}

// containersToInfo converts container summaries to ContainerInfo.
func (c *Client) containersToInfo(containers []container.Summary) []ContainerInfo {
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
		result = append(result, ContainerInfo{
			ID:      ctr.ID,
			Name:    trimContainerName(ctr.Names),
			Image:   ctr.Image,
			Status:  ctr.Status,
			State:   ctr.State,
			Created: formatCreatedTime(ctr.Created),
			Ports:   formatPorts(ports),
			Mode:    ctr.Labels[LabelMode],
		})
	}
	return result
}

// InspectContainer returns detailed container information.
func (c *Client) InspectContainer(ctx context.Context, containerID string) (container.InspectResponse, error) {
	return c.logs.Inspect(ctx, containerID)
}

// GetContainerLogs retrieves container logs.
func (c *Client) GetContainerLogs(ctx context.Context, containerID string, opts LogOptions) (io.ReadCloser, error) {
	return c.logs.GetLogs(ctx, containerID, opts)
}

// AttachContainer attaches to a running container.
func (c *Client) AttachContainer(ctx context.Context, containerID string) (types.HijackedResponse, error) {
	return c.logs.Attach(ctx, containerID)
}

// ExecInContainer executes a command in a running container.
func (c *Client) ExecInContainer(ctx context.Context, containerID string, cmd []string, opts ExecOptions) error {
	return c.exec.Exec(ctx, containerID, cmd, opts)
}

// RunCommand executes a command with configurable output streams.
func (c *Client) RunCommand(ctx context.Context, containerID string, cmd []string, opts RunOptions) error {
	return c.exec.Run(ctx, containerID, cmd, opts)
}

// GetRunningKDOContainer returns the running KDO container if one exists.
func (c *Client) GetRunningKDOContainer(ctx context.Context) (*ContainerInfo, error) {
	filterArgs := filters.NewArgs()
	filterArgs.Add("label", LabelManaged+"=true")
	filterArgs.Add("status", "running")

	containers, err := c.raw.ContainerList(ctx, container.ListOptions{Filters: filterArgs})
	if err != nil {
		return nil, fmt.Errorf("listing running containers: %w", err)
	}

	if len(containers) == 0 {
		return nil, nil
	}

	ctr := containers[0]
	return &ContainerInfo{
		ID:      ctr.ID,
		Name:    trimContainerName(ctr.Names),
		Image:   ctr.Image,
		Status:  ctr.Status,
		State:   ctr.State,
		Created: formatCreatedTime(ctr.Created),
		Mode:    ctr.Labels[LabelMode],
	}, nil
}

// EnsureContainer ensures a KDO container is running.
func (c *Client) EnsureContainer(ctx context.Context, cfg ContainerConfig) (containerID string, created bool, err error) {
	existing, err := c.GetRunningKDOContainer(ctx)
	if err != nil {
		return "", false, fmt.Errorf("checking for running container: %w", err)
	}

	if existing != nil {
		return existing.ID, false, nil
	}

	if cfg.Image != "" {
		exists, imageErr := c.image.Exists(ctx, cfg.Image)
		if imageErr != nil {
			return "", false, fmt.Errorf("checking image: %w", imageErr)
		}
		if !exists {
			return "", false, fmt.Errorf("%w: %s", internalErrors.ErrImageNotFound, cfg.Image)
		}
	}

	containerID, err = c.CreateContainer(ctx, cfg)
	if err != nil {
		return "", false, fmt.Errorf("creating container: %w", err)
	}

	if err = c.StartContainer(ctx, containerID); err != nil {
		_ = c.RemoveContainer(ctx, containerID, true)
		return "", false, fmt.Errorf("starting container: %w", err)
	}

	return containerID, true, nil
}

// ImageExists checks if an image exists locally.
func (c *Client) ImageExists(ctx context.Context, imageName string) (bool, error) {
	return c.image.Exists(ctx, imageName)
}

// PullImage pulls a Docker image with progress reporting.
func (c *Client) PullImage(ctx context.Context, imageName string, progressFn func(PullProgress)) error {
	return c.image.Pull(ctx, imageName, progressFn)
}

// GetImageInfo returns information about an image.
func (c *Client) GetImageInfo(ctx context.Context, imageName string) (*ImageInfo, error) {
	return c.image.GetInfo(ctx, imageName)
}

// RemoveImage removes a Docker image.
func (c *Client) RemoveImage(ctx context.Context, imageName string, force bool) error {
	return c.image.Remove(ctx, imageName, force)
}

// ListKDOImages lists KDO-related images.
func (c *Client) ListKDOImages(ctx context.Context) ([]ImageInfo, error) {
	return c.image.ListKDO(ctx)
}

// ContainerStats returns CPU and memory usage for a running container.
func (c *Client) ContainerStats(ctx context.Context, containerID string) (cpuUsage, memUsage string, err error) {
	stats, err := c.logs.GetStats(ctx, containerID)
	if err != nil {
		return "", "", err
	}
	return stats.CPUString, stats.MemoryString, nil
}
