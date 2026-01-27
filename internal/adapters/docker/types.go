// Package docker provides Docker adapter implementations for the container repository port.
package docker

import (
	"fmt"
	"io"
)

// LogOptions holds options for retrieving container logs.
type LogOptions struct {
	Follow     bool
	Tail       string
	Since      string
	Timestamps bool
}

// ExecOptions holds options for executing commands in a container.
type ExecOptions struct {
	Interactive bool
	TTY         bool
	WorkDir     string
	User        string
}

// RunOptions holds options for running commands with I/O streaming.
type RunOptions struct {
	TTY     bool
	WorkDir string
	User    string
	Env     []string
	Stdin   io.Reader
	Stdout  io.Writer
	Stderr  io.Writer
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

// ContainerStats holds container resource usage statistics.
type ContainerStats struct {
	CPUPercent    float64
	MemoryUsage   uint64
	MemoryLimit   uint64
	MemoryPercent float64
	CPUString     string
	MemoryString  string
}

// ExecError represents a non-zero exit code from command execution.
type ExecError struct {
	ExitCode int
}

// Error implements the error interface.
func (e *ExecError) Error() string {
	return fmt.Sprintf("command exited with code %d", e.ExitCode)
}

// ContainerConfig holds configuration for creating a container.
// This provides backward compatibility with the old docker package.
type ContainerConfig struct {
	Name        string
	Image       string
	Cmd         []string
	Entrypoint  []string
	DevMode     bool
	Detached    bool
	WorkDir     string
	EnvVars     map[string]string
	Mounts      []MountConfig
	Interactive bool
	Ports       []PortBinding
	User        string
	UID         int
	GID         int
}

// PortBinding represents a port mapping between host and container.
type PortBinding struct {
	HostPort      string
	ContainerPort string
	Protocol      string
}

// MountConfig represents a volume mount configuration.
type MountConfig struct {
	Source   string
	Target   string
	ReadOnly bool
	TmpFS    bool
}

// ContainerInfo holds information about a container.
// This provides backward compatibility with the old docker package.
type ContainerInfo struct {
	ID       string
	Name     string
	Image    string
	Status   string
	State    string
	Created  string
	Ports    string
	Mode     string
	CPUUsage string
	MemUsage string
}
