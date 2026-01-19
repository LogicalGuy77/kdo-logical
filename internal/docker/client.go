package docker

import (
	"context"
	"fmt"
	"time"

	"github.com/docker/docker/client"
)

// Client wraps the Docker API client with KDO-specific operations.
type Client struct {
	api     *client.Client
	timeout time.Duration
}

// NewClient creates a new Docker client from environment.
func NewClient() (*Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}

	return &Client{
		api:     cli,
		timeout: 30 * time.Second,
	}, nil
}

// Close closes the Docker client connection.
func (c *Client) Close() error {
	return c.api.Close()
}

// Ping checks if Docker daemon is accessible.
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.api.Ping(ctx)
	if err != nil {
		return fmt.Errorf("Docker daemon not accessible: %w", err)
	}
	return nil
}

// IsDockerRunning checks if Docker is installed and running.
func (c *Client) IsDockerRunning() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.Ping(ctx) == nil
}
