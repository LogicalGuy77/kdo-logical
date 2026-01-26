package docker

import (
	"fmt"
	"io"
)

// ContainerConfig holds configuration for creating a container.
type ContainerConfig struct {
	Name        string
	Image       string
	Cmd         []string
	Entrypoint  []string // Override image entrypoint (empty slice disables it)
	DevMode     bool
	Detached    bool
	WorkDir     string
	EnvVars     map[string]string
	Mounts      []MountConfig
	Interactive bool
	Ports       []PortBinding // Port bindings (host:container)
	User        string        // Username to run as inside container
	UID         int           // User ID to run as inside container
	GID         int           // Group ID to run as inside container
}

// PortBinding represents a port mapping between host and container.
type PortBinding struct {
	HostPort      string
	ContainerPort string
	Protocol      string // "tcp" or "udp", defaults to "tcp"
}

// MountConfig represents a volume mount.
type MountConfig struct {
	Source   string
	Target   string
	ReadOnly bool
	TmpFS    bool // If true, mount as tmpfs (ignores Source)
}

// ContainerInfo holds information about a container.
type ContainerInfo struct {
	ID       string
	Name     string
	Image    string
	Status   string
	State    string
	Created  string
	Ports    string
	Mode     string // "dev" or "prod"
	CPUUsage string
	MemUsage string
}

// LogOptions holds log options.
type LogOptions struct {
	Follow     bool
	Tail       string
	Since      string
	Timestamps bool
}

// ExecOptions holds exec options.
type ExecOptions struct {
	Interactive bool
	TTY         bool
	WorkDir     string
	User        string
}

// RunOptions holds options for running commands in a container.
// It extends ExecOptions with output streaming capabilities.
type RunOptions struct {
	// TTY allocates a pseudo-TTY for the command.
	TTY bool
	// WorkDir sets the working directory inside the container.
	WorkDir string
	// User sets the user to run the command as.
	User string
	// Stdout is the writer for standard output. If nil, output is discarded.
	Stdout io.Writer
	// Stderr is the writer for standard error. If nil, errors are discarded.
	Stderr io.Writer
	// Stdin is the reader for standard input. If nil, no input is provided.
	Stdin io.Reader
	// Env sets additional environment variables for the command.
	Env []string
}

// ImageInfo holds information about a Docker image.
type ImageInfo struct {
	ID        string
	Size      string
	SizeBytes int64
	Created   string
	Tags      []string
}

// PullProgress represents image pull progress.
type PullProgress struct {
	Status         string `json:"status"`
	Progress       string `json:"progress"`
	ProgressDetail struct {
		Current int64 `json:"current"`
		Total   int64 `json:"total"`
	} `json:"progressDetail"`
	ID string `json:"id"`
}

// ExecError represents a non-zero exit code from a command execution.
type ExecError struct {
	ExitCode int
}

// Error implements the error interface.
func (e *ExecError) Error() string {
	return fmt.Sprintf("command exited with code %d", e.ExitCode)
}
