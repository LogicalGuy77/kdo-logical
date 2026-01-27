// Package docker provides Docker adapter implementations for the container repository port.
// This package handles all Docker SDK interactions and type conversions.
package docker

import (
	"context"
	"fmt"
	"time"

	"github.com/docker/docker/client"
)

// DefaultTimeout is the default timeout for Docker operations.
const DefaultTimeout = 30 * time.Second

// PingTimeout is the timeout for Docker daemon ping operations.
const PingTimeout = 5 * time.Second

// NewClient creates a new Docker client from environment.
// It uses DOCKER_HOST and other standard Docker environment variables.
func NewClient() (*client.Client, error) {
	cli, err := client.NewClientWithOpts(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return nil, fmt.Errorf("creating docker client: %w", err)
	}

	return cli, nil
}

// NewClientWithOpts creates a new Docker client with custom options.
// This allows callers to customize the client configuration.
func NewClientWithOpts(opts ...client.Opt) (*client.Client, error) {
	cli, err := client.NewClientWithOpts(opts...)
	if err != nil {
		return nil, fmt.Errorf("creating docker client: %w", err)
	}

	return cli, nil
}

// Ping checks if the Docker daemon is accessible.
func Ping(ctx context.Context, cli *client.Client) error {
	_, err := cli.Ping(ctx)
	if err != nil {
		return fmt.Errorf("docker daemon not accessible: %w", err)
	}
	return nil
}

// IsDockerRunning checks if Docker is installed and running.
func IsDockerRunning(cli *client.Client) bool {
	ctx, cancel := context.WithTimeout(context.Background(), PingTimeout)
	defer cancel()
	return Ping(ctx, cli) == nil
}
