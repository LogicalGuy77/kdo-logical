// Package entities contains domain models and business rules.
// This package has no external dependencies - only standard library imports.
package entities

import "time"

// ContainerState represents the lifecycle state of a container.
type ContainerState string

const (
	// ContainerStateCreated indicates the container has been created but not started.
	ContainerStateCreated ContainerState = "created"

	// ContainerStateRunning indicates the container is currently running.
	ContainerStateRunning ContainerState = "running"

	// ContainerStatePaused indicates the container is paused.
	ContainerStatePaused ContainerState = "paused"

	// ContainerStateStopped indicates the container has been stopped.
	ContainerStateStopped ContainerState = "stopped"

	// ContainerStateExited indicates the container has exited.
	ContainerStateExited ContainerState = "exited"

	// ContainerStateRemoving indicates the container is being removed.
	ContainerStateRemoving ContainerState = "removing"
)

// ContainerMode represents the operational mode.
type ContainerMode string

const (
	// ContainerModeProd indicates production mode.
	ContainerModeProd ContainerMode = "prod"

	// ContainerModeDev indicates development mode with hot-reload.
	ContainerModeDev ContainerMode = "dev"
)

// PortMapping represents a port binding between host and container.
type PortMapping struct {
	HostPort      string
	ContainerPort string
	Protocol      string
}

// MountMapping represents a volume mount between host and container.
type MountMapping struct {
	Source   string
	Target   string
	ReadOnly bool
}

// Container represents a KDO-managed container.
type Container struct {
	ID        string
	Name      string
	Image     string
	State     ContainerState
	Mode      ContainerMode
	CreatedAt time.Time
	Ports     []PortMapping
	Mounts    []MountMapping
}

// IsRunning returns true if the container is in running state.
func (c *Container) IsRunning() bool {
	return c.State == ContainerStateRunning
}

// IsManaged returns true if this is a KDO-managed container.
// A container is considered managed if it has both a name and mode set.
func (c *Container) IsManaged() bool {
	return c.Name != "" && c.Mode != ""
}

// Validate checks container invariants.
// Returns a ValidationError if any required field is missing.
func (c *Container) Validate() error {
	if c.Name == "" {
		return &ValidationError{Field: "name", Message: "cannot be empty"}
	}
	if c.Image == "" {
		return &ValidationError{Field: "image", Message: "cannot be empty"}
	}
	return nil
}

// Equal compares two containers for equality.
// Used primarily for testing purposes.
func (c *Container) Equal(other *Container) bool {
	if c == nil || other == nil {
		return c == other
	}

	if c.ID != other.ID ||
		c.Name != other.Name ||
		c.Image != other.Image ||
		c.State != other.State ||
		c.Mode != other.Mode {
		return false
	}

	// Compare CreatedAt with second precision to avoid nanosecond differences
	if !c.CreatedAt.Truncate(time.Second).Equal(other.CreatedAt.Truncate(time.Second)) {
		return false
	}

	if !equalPortMappings(c.Ports, other.Ports) {
		return false
	}

	return equalMountMappings(c.Mounts, other.Mounts)
}

// equalPortMappings compares two slices of PortMapping for equality.
func equalPortMappings(a, b []PortMapping) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// equalMountMappings compares two slices of MountMapping for equality.
func equalMountMappings(a, b []MountMapping) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
