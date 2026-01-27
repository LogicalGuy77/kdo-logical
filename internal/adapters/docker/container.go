// Package docker provides Docker adapter implementations for the container repository port.
// This package handles all Docker SDK interactions and type conversions.
package docker

import (
	"context"
	"fmt"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// ContainerAdapter implements ports.ContainerRepository using Docker SDK.
type ContainerAdapter struct {
	client *client.Client
	mapper *Mapper
}

// NewContainerAdapter creates a new ContainerAdapter.
func NewContainerAdapter(cli *client.Client) *ContainerAdapter {
	return &ContainerAdapter{
		client: cli,
		mapper: NewMapper(),
	}
}

// Create creates a new container and returns its ID.
func (a *ContainerAdapter) Create(ctx context.Context, input ports.CreateContainerInput) (string, error) {
	containerCfg := a.mapper.ToDockerConfig(input)
	hostCfg := a.mapper.ToHostConfig(input)

	resp, err := a.client.ContainerCreate(ctx, containerCfg, hostCfg, nil, nil, input.Name)
	if err != nil {
		return "", fmt.Errorf("docker create: %w", err)
	}

	return resp.ID, nil
}

// Start starts a container by ID.
func (a *ContainerAdapter) Start(ctx context.Context, id string) error {
	if err := a.client.ContainerStart(ctx, id, container.StartOptions{}); err != nil {
		return fmt.Errorf("docker start: %w", err)
	}
	return nil
}

// Stop stops a container with the specified timeout in seconds.
func (a *ContainerAdapter) Stop(ctx context.Context, id string, timeout int) error {
	if err := a.client.ContainerStop(ctx, id, container.StopOptions{Timeout: &timeout}); err != nil {
		return fmt.Errorf("docker stop: %w", err)
	}
	return nil
}

// Remove removes a container by ID.
func (a *ContainerAdapter) Remove(ctx context.Context, id string, force bool) error {
	opts := container.RemoveOptions{Force: force}
	if err := a.client.ContainerRemove(ctx, id, opts); err != nil {
		return fmt.Errorf("docker remove: %w", err)
	}
	return nil
}

// Get retrieves a container by ID.
func (a *ContainerAdapter) Get(ctx context.Context, id string) (*entities.Container, error) {
	inspect, err := a.client.ContainerInspect(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("docker inspect: %w", err)
	}

	return a.inspectToEntity(inspect), nil
}

// inspectToEntity converts Docker inspect response to domain entity.
func (a *ContainerAdapter) inspectToEntity(inspect container.InspectResponse) *entities.Container {
	return &entities.Container{
		ID:        inspect.ID,
		Name:      a.trimName(inspect.Name),
		Image:     inspect.Config.Image,
		State:     a.mapInspectState(inspect.State),
		Mode:      a.mapper.mapMode(inspect.Config.Labels),
		CreatedAt: a.parseCreatedTime(inspect.Created),
		Ports:     a.mapInspectPorts(inspect),
		Mounts:    a.mapInspectMounts(inspect.Mounts),
	}
}

// trimName removes the leading slash from Docker container name.
func (a *ContainerAdapter) trimName(name string) string {
	if name != "" && name[0] == '/' {
		return name[1:]
	}
	return name
}

// mapInspectState converts Docker inspect state to domain ContainerState.
func (a *ContainerAdapter) mapInspectState(state *container.State) entities.ContainerState {
	if state == nil {
		return entities.ContainerStateStopped
	}

	switch {
	case state.Running:
		return entities.ContainerStateRunning
	case state.Paused:
		return entities.ContainerStatePaused
	case state.Restarting:
		return entities.ContainerStateRunning
	default:
		return entities.ContainerStateExited
	}
}

// parseCreatedTime parses Docker's created time string.
func (a *ContainerAdapter) parseCreatedTime(created string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return time.Time{}
	}
	return t
}

// mapInspectPorts extracts port mappings from inspect response.
func (a *ContainerAdapter) mapInspectPorts(inspect container.InspectResponse) []entities.PortMapping {
	if inspect.NetworkSettings == nil {
		return nil
	}

	var result []entities.PortMapping
	for port, bindings := range inspect.NetworkSettings.Ports {
		for _, binding := range bindings {
			result = append(result, entities.PortMapping{
				HostPort:      binding.HostPort,
				ContainerPort: port.Port(),
				Protocol:      port.Proto(),
			})
		}
	}
	return result
}

// mapInspectMounts converts Docker mount points to domain MountMapping.
func (a *ContainerAdapter) mapInspectMounts(mounts []container.MountPoint) []entities.MountMapping {
	result := make([]entities.MountMapping, 0, len(mounts))
	for _, mnt := range mounts {
		result = append(result, entities.MountMapping{
			Source:   mnt.Source,
			Target:   mnt.Destination,
			ReadOnly: !mnt.RW,
		})
	}
	return result
}

// List returns all KDO-managed containers.
func (a *ContainerAdapter) List(ctx context.Context, all bool) ([]entities.Container, error) {
	containers, err := a.listWithFilter(ctx, all)
	if err != nil {
		return nil, fmt.Errorf("docker list: %w", err)
	}

	return a.mapper.ToEntities(containers), nil
}

// listWithFilter lists containers with KDO label filter.
func (a *ContainerAdapter) listWithFilter(ctx context.Context, all bool) ([]container.Summary, error) {
	filterArgs := filters.NewArgs()
	filterArgs.Add("label", LabelManaged+"=true")

	return a.client.ContainerList(ctx, container.ListOptions{
		All:     all,
		Filters: filterArgs,
	})
}

// GetRunning returns the running KDO container if one exists.
func (a *ContainerAdapter) GetRunning(ctx context.Context) (*entities.Container, error) {
	containers, err := a.listRunningKDO(ctx)
	if err != nil {
		return nil, fmt.Errorf("docker list running: %w", err)
	}

	if len(containers) == 0 {
		return nil, nil
	}

	entity := a.mapper.ToEntity(containers[0])
	return &entity, nil
}

// listRunningKDO lists running KDO-managed containers.
func (a *ContainerAdapter) listRunningKDO(ctx context.Context) ([]container.Summary, error) {
	filterArgs := filters.NewArgs()
	filterArgs.Add("label", LabelManaged+"=true")
	filterArgs.Add("status", "running")

	return a.client.ContainerList(ctx, container.ListOptions{
		Filters: filterArgs,
	})
}

// Ensure interface compliance at compile time.
var _ ports.ContainerRepository = (*ContainerAdapter)(nil)
