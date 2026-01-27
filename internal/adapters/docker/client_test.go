package docker

import (
	"testing"

	"github.com/docker/docker/client"
)

func TestNewClient(t *testing.T) {
	// This test verifies that NewClient creates a valid Docker client.
	// Note: This test requires Docker to be available in the environment.
	cli, err := NewClient()
	if err != nil {
		t.Skipf("Docker not available: %v", err)
	}
	defer func() { _ = cli.Close() }()

	// Verify the client is not nil
	if cli == nil {
		t.Error("NewClient returned nil client")
	}
}

func TestNewClientWithOpts(t *testing.T) {
	// Test creating a client with custom options
	cli, err := NewClientWithOpts(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		t.Skipf("Docker not available: %v", err)
	}
	defer func() { _ = cli.Close() }()

	// Verify the client is not nil
	if cli == nil {
		t.Error("NewClientWithOpts returned nil client")
	}
}

func TestIsDockerRunning(t *testing.T) {
	cli, err := NewClient()
	if err != nil {
		t.Skipf("Docker not available: %v", err)
	}
	defer func() { _ = cli.Close() }()

	// Just verify the function doesn't panic
	// The result depends on whether Docker is actually running
	_ = IsDockerRunning(cli)
}
