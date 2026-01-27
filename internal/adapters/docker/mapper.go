// Package docker provides Docker adapter implementations for the container repository port.
// This package handles all Docker SDK interactions and type conversions.
package docker

import (
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/go-connections/nat"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

// Label constants for KDO-managed containers.
const (
	LabelManaged = "com.kodeops.managed"
	LabelMode    = "com.kodeops.mode"
)

// Mapper handles conversion between domain and Docker types.
type Mapper struct{}

// NewMapper creates a new Mapper instance.
func NewMapper() *Mapper {
	return &Mapper{}
}

// ToDockerConfig converts CreateContainerInput to Docker container.Config.
func (m *Mapper) ToDockerConfig(input ports.CreateContainerInput) *container.Config {
	exposedPorts, _ := m.buildPortBindings(input.Ports)

	return &container.Config{
		Image:        input.Image,
		Tty:          input.Interactive,
		OpenStdin:    input.Interactive,
		AttachStdin:  input.Interactive,
		AttachStdout: true,
		AttachStderr: true,
		Env:          m.buildEnvSlice(input.EnvVars, input.User, input.UID, input.GID),
		WorkingDir:   m.resolveWorkDir(input.WorkDir),
		ExposedPorts: exposedPorts,
		Labels:       m.buildLabels(input.Mode),
	}
}

// ToHostConfig converts CreateContainerInput to Docker container.HostConfig.
func (m *Mapper) ToHostConfig(input ports.CreateContainerInput) *container.HostConfig {
	_, portBindings := m.buildPortBindings(input.Ports)

	return &container.HostConfig{
		Mounts:       m.buildMounts(input.Mounts),
		PortBindings: portBindings,
	}
}

// ToEntity converts a Docker container.Summary to domain Container entity.
func (m *Mapper) ToEntity(c container.Summary) entities.Container {
	return entities.Container{
		ID:        c.ID,
		Name:      m.trimContainerName(c.Names),
		Image:     c.Image,
		State:     m.mapState(c.State),
		Mode:      m.mapMode(c.Labels),
		CreatedAt: time.Unix(c.Created, 0),
		Ports:     m.mapPorts(c.Ports),
		Mounts:    m.mapMounts(c.Mounts),
	}
}

// ToEntities converts multiple Docker containers to domain entities.
func (m *Mapper) ToEntities(containers []container.Summary) []entities.Container {
	result := make([]entities.Container, len(containers))
	for i := range containers {
		result[i] = m.ToEntity(containers[i])
	}
	return result
}

// buildEnvSlice converts environment variables map to Docker env slice format.
// Also adds user info environment variables for the entrypoint.
func (m *Mapper) buildEnvSlice(envMap map[string]string, user string, uid, gid int) []string {
	env := make(map[string]string)
	maps.Copy(env, envMap)

	m.addUserEnvVars(env, user, uid, gid)

	return m.mapToSlice(env)
}

// addUserEnvVars adds user-related environment variables.
func (m *Mapper) addUserEnvVars(env map[string]string, user string, uid, gid int) {
	if user != "" {
		env["KDO_USER"] = user
	}
	if uid > 0 {
		env["KDO_UID"] = fmt.Sprintf("%d", uid)
	}
	if gid > 0 {
		env["KDO_GID"] = fmt.Sprintf("%d", gid)
	}
}

// mapToSlice converts a map to KEY=VALUE slice format.
func (m *Mapper) mapToSlice(env map[string]string) []string {
	result := make([]string, 0, len(env))
	for k, v := range env {
		result = append(result, fmt.Sprintf("%s=%s", k, v))
	}
	return result
}

// resolveWorkDir returns the container's working directory.
// The working directory inside the container should always be /workspace
// since that's where the host directory is mounted, regardless of the
// host path that was provided.
func (m *Mapper) resolveWorkDir(_ string) string {
	return "/workspace"
}

// buildLabels creates the standard KDO container labels.
func (m *Mapper) buildLabels(mode entities.ContainerMode) map[string]string {
	return map[string]string{
		LabelManaged: "true",
		LabelMode:    string(mode),
	}
}

// buildMounts converts domain MountMapping slice to Docker mount.Mount slice.
func (m *Mapper) buildMounts(mounts []entities.MountMapping) []mount.Mount {
	result := make([]mount.Mount, 0, len(mounts))
	for _, mnt := range mounts {
		result = append(result, mount.Mount{
			Type:     mount.TypeBind,
			Source:   mnt.Source,
			Target:   mnt.Target,
			ReadOnly: mnt.ReadOnly,
		})
	}
	return result
}

// buildPortBindings converts domain PortMapping slice to Docker port binding format.
func (m *Mapper) buildPortBindings(portMappings []entities.PortMapping) (nat.PortSet, nat.PortMap) {
	if len(portMappings) == 0 {
		return nil, nil
	}

	exposedPorts := nat.PortSet{}
	portBindings := nat.PortMap{}

	for _, p := range portMappings {
		containerPort := m.formatContainerPort(p)
		exposedPorts[containerPort] = struct{}{}
		portBindings[containerPort] = []nat.PortBinding{
			{HostIP: "0.0.0.0", HostPort: p.HostPort},
		}
	}

	return exposedPorts, portBindings
}

// formatContainerPort formats a port mapping as a nat.Port.
func (m *Mapper) formatContainerPort(p entities.PortMapping) nat.Port {
	protocol := p.Protocol
	if protocol == "" {
		protocol = "tcp"
	}
	return nat.Port(fmt.Sprintf("%s/%s", p.ContainerPort, protocol))
}

// mapState converts Docker state string to domain ContainerState.
func (m *Mapper) mapState(state string) entities.ContainerState {
	switch strings.ToLower(state) {
	case "created":
		return entities.ContainerStateCreated
	case "running":
		return entities.ContainerStateRunning
	case "paused":
		return entities.ContainerStatePaused
	case "exited":
		return entities.ContainerStateExited
	case "removing":
		return entities.ContainerStateRemoving
	default:
		return entities.ContainerStateStopped
	}
}

// mapMode extracts ContainerMode from Docker labels.
func (m *Mapper) mapMode(labels map[string]string) entities.ContainerMode {
	mode := labels[LabelMode]
	switch mode {
	case "dev":
		return entities.ContainerModeDev
	default:
		return entities.ContainerModeProd
	}
}

// mapPorts converts Docker port slice to domain PortMapping slice.
func (m *Mapper) mapPorts(containerPorts []container.Port) []entities.PortMapping {
	result := make([]entities.PortMapping, 0, len(containerPorts))
	for _, p := range containerPorts {
		result = append(result, entities.PortMapping{
			HostPort:      fmt.Sprintf("%d", p.PublicPort),
			ContainerPort: fmt.Sprintf("%d", p.PrivatePort),
			Protocol:      p.Type,
		})
	}
	return result
}

// mapMounts converts Docker mount points to domain MountMapping slice.
func (m *Mapper) mapMounts(mounts []container.MountPoint) []entities.MountMapping {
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

// trimContainerName removes the leading slash from Docker container names.
func (m *Mapper) trimContainerName(names []string) string {
	if len(names) == 0 {
		return ""
	}
	name := names[0]
	if name != "" && name[0] == '/' {
		return name[1:]
	}
	return name
}
