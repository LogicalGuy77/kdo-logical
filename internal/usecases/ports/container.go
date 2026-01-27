// Package ports defines interfaces for external dependencies.
// Port interfaces use only domain types from the entities package,
// ensuring the use cases layer remains independent of infrastructure concerns.
package ports

import (
	"context"

	"github.com/actualyze-ai/kdo/internal/entities"
)

// ContainerRepository defines operations for container persistence.
// This port abstracts the underlying container runtime (Docker) from the use cases layer.
type ContainerRepository interface {
	// Create creates a new container and returns its ID.
	// The container is created but not started.
	Create(ctx context.Context, cfg CreateContainerInput) (string, error)

	// Start starts a container by ID.
	// Returns an error if the container doesn't exist or is already running.
	Start(ctx context.Context, id string) error

	// Stop stops a container with the specified timeout in seconds.
	// If timeout is 0, the container is stopped immediately.
	Stop(ctx context.Context, id string, timeout int) error

	// Remove removes a container by ID.
	// If force is true, the container is removed even if running.
	Remove(ctx context.Context, id string, force bool) error

	// Get retrieves a container by ID.
	// Returns nil if the container doesn't exist.
	Get(ctx context.Context, id string) (*entities.Container, error)

	// List returns all KDO-managed containers.
	// If all is true, includes stopped containers; otherwise only running containers.
	List(ctx context.Context, all bool) ([]entities.Container, error)

	// GetRunning returns the running KDO container if one exists.
	// Returns nil if no KDO container is currently running.
	GetRunning(ctx context.Context) (*entities.Container, error)
}

// CreateContainerInput holds parameters for container creation.
// All types are domain types from the entities package or primitives.
type CreateContainerInput struct {
	// Name is the container name (required).
	Name string

	// Image is the container image reference (required).
	Image string

	// Mode is the operational mode (prod or dev).
	Mode entities.ContainerMode

	// Interactive enables stdin attachment for interactive sessions.
	Interactive bool

	// Detached runs the container in the background.
	Detached bool

	// WorkDir is the working directory inside the container.
	WorkDir string

	// EnvVars are environment variables to set in the container.
	EnvVars map[string]string

	// Mounts are volume mounts between host and container.
	Mounts []entities.MountMapping

	// Ports are port mappings between host and container.
	Ports []entities.PortMapping

	// User is the username or UID to run as inside the container.
	User string

	// UID is the numeric user ID to run as inside the container.
	UID int

	// GID is the numeric group ID to run as inside the container.
	GID int
}
