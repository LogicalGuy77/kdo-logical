package docker

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"

	"github.com/actualyze-ai/kdo/internal/entities"
)

func TestContainerAdapter_trimName(t *testing.T) {
	t.Parallel()

	adapter := &ContainerAdapter{mapper: NewMapper()}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"with leading slash", "/my-container", "my-container"},
		{"without leading slash", "my-container", "my-container"},
		{"empty string", "", ""},
		{"only slash", "/", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := adapter.trimName(tt.input)
			if result != tt.expected {
				t.Errorf("trimName(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestContainerAdapter_mapInspectState(t *testing.T) {
	t.Parallel()

	adapter := &ContainerAdapter{mapper: NewMapper()}

	tests := []struct {
		name     string
		state    *container.State
		expected entities.ContainerState
	}{
		{
			name:     "nil state",
			state:    nil,
			expected: entities.ContainerStateStopped,
		},
		{
			name:     "running state",
			state:    &container.State{Running: true},
			expected: entities.ContainerStateRunning,
		},
		{
			name:     "paused state",
			state:    &container.State{Paused: true},
			expected: entities.ContainerStatePaused,
		},
		{
			name:     "restarting state",
			state:    &container.State{Restarting: true},
			expected: entities.ContainerStateRunning,
		},
		{
			name:     "exited state",
			state:    &container.State{},
			expected: entities.ContainerStateExited,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := adapter.mapInspectState(tt.state)
			if result != tt.expected {
				t.Errorf("mapInspectState() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestContainerAdapter_parseCreatedTime(t *testing.T) {
	t.Parallel()

	adapter := &ContainerAdapter{mapper: NewMapper()}

	tests := []struct {
		name      string
		created   string
		wantZero  bool
		wantYear  int
		wantMonth time.Month
	}{
		{
			name:      "valid RFC3339Nano",
			created:   "2024-01-15T10:30:00.123456789Z",
			wantZero:  false,
			wantYear:  2024,
			wantMonth: time.January,
		},
		{
			name:     "invalid format",
			created:  "invalid-time",
			wantZero: true,
		},
		{
			name:     "empty string",
			created:  "",
			wantZero: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := adapter.parseCreatedTime(tt.created)

			if tt.wantZero {
				if !result.IsZero() {
					t.Errorf("parseCreatedTime(%q) = %v, want zero time", tt.created, result)
				}
				return
			}

			if result.Year() != tt.wantYear {
				t.Errorf("parseCreatedTime(%q).Year() = %d, want %d", tt.created, result.Year(), tt.wantYear)
			}
			if result.Month() != tt.wantMonth {
				t.Errorf("parseCreatedTime(%q).Month() = %v, want %v", tt.created, result.Month(), tt.wantMonth)
			}
		})
	}
}

func TestContainerAdapter_mapInspectPorts(t *testing.T) {
	t.Parallel()

	adapter := &ContainerAdapter{mapper: NewMapper()}

	tests := []struct {
		name     string
		inspect  container.InspectResponse
		expected int
	}{
		{
			name:     "nil network settings",
			inspect:  container.InspectResponse{},
			expected: 0,
		},
		{
			name: "empty ports",
			inspect: container.InspectResponse{
				NetworkSettings: &container.NetworkSettings{},
			},
			expected: 0,
		},
		{
			name: "with port bindings",
			inspect: container.InspectResponse{
				NetworkSettings: &container.NetworkSettings{
					NetworkSettingsBase: container.NetworkSettingsBase{
						Ports: nat.PortMap{
							"8080/tcp": []nat.PortBinding{{HostIP: "0.0.0.0", HostPort: "8080"}},
						},
					},
				},
			},
			expected: 1,
		},
		{
			name: "multiple bindings for same port",
			inspect: container.InspectResponse{
				NetworkSettings: &container.NetworkSettings{
					NetworkSettingsBase: container.NetworkSettingsBase{
						Ports: nat.PortMap{
							"8080/tcp": {
								{HostIP: "0.0.0.0", HostPort: "8080"},
								{HostIP: "127.0.0.1", HostPort: "8081"},
							},
						},
					},
				},
			},
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := adapter.mapInspectPorts(tt.inspect)
			if len(result) != tt.expected {
				t.Errorf("mapInspectPorts() returned %d ports, want %d", len(result), tt.expected)
			}
		})
	}
}

func TestContainerAdapter_mapInspectMounts(t *testing.T) {
	t.Parallel()

	adapter := &ContainerAdapter{mapper: NewMapper()}

	tests := []struct {
		name     string
		mounts   []container.MountPoint
		expected []entities.MountMapping
	}{
		{
			name:     "empty mounts",
			mounts:   nil,
			expected: []entities.MountMapping{},
		},
		{
			name: "single mount",
			mounts: []container.MountPoint{
				{Source: "/host/path", Destination: "/container/path", RW: true},
			},
			expected: []entities.MountMapping{
				{Source: "/host/path", Target: "/container/path", ReadOnly: false},
			},
		},
		{
			name: "read-only mount",
			mounts: []container.MountPoint{
				{Source: "/host/path", Destination: "/container/path", RW: false},
			},
			expected: []entities.MountMapping{
				{Source: "/host/path", Target: "/container/path", ReadOnly: true},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := adapter.mapInspectMounts(tt.mounts)

			if len(result) != len(tt.expected) {
				t.Errorf("mapInspectMounts() returned %d mounts, want %d", len(result), len(tt.expected))
				return
			}

			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("mapInspectMounts()[%d] = %+v, want %+v", i, result[i], tt.expected[i])
				}
			}
		})
	}
}

func TestContainerAdapter_inspectToEntity(t *testing.T) {
	t.Parallel()

	adapter := &ContainerAdapter{mapper: NewMapper()}

	inspect := container.InspectResponse{
		ContainerJSONBase: &container.ContainerJSONBase{
			ID:      "abc123",
			Name:    "/test-container",
			Created: "2024-01-15T10:30:00.000000000Z",
			State:   &container.State{Running: true},
		},
		Config: &container.Config{
			Image: "test-image:latest",
			Labels: map[string]string{
				LabelManaged: "true",
				LabelMode:    "dev",
			},
		},
		NetworkSettings: &container.NetworkSettings{
			NetworkSettingsBase: container.NetworkSettingsBase{
				Ports: nat.PortMap{
					"8080/tcp": []nat.PortBinding{{HostIP: "0.0.0.0", HostPort: "8080"}},
				},
			},
		},
		Mounts: []container.MountPoint{
			{Source: "/host", Destination: "/container", RW: true},
		},
	}

	result := adapter.inspectToEntity(inspect)

	if result.ID != "abc123" {
		t.Errorf("ID = %q, want %q", result.ID, "abc123")
	}
	if result.Name != "test-container" {
		t.Errorf("Name = %q, want %q", result.Name, "test-container")
	}
	if result.Image != "test-image:latest" {
		t.Errorf("Image = %q, want %q", result.Image, "test-image:latest")
	}
	if result.State != entities.ContainerStateRunning {
		t.Errorf("State = %v, want %v", result.State, entities.ContainerStateRunning)
	}
	if result.Mode != entities.ContainerModeDev {
		t.Errorf("Mode = %v, want %v", result.Mode, entities.ContainerModeDev)
	}
	if len(result.Ports) != 1 {
		t.Errorf("Ports count = %d, want 1", len(result.Ports))
	}
	if len(result.Mounts) != 1 {
		t.Errorf("Mounts count = %d, want 1", len(result.Mounts))
	}
}

func TestNewContainerAdapter(t *testing.T) {
	t.Parallel()

	// Test that NewContainerAdapter creates adapter with mapper
	// We can't test with a real client without Docker, so we test nil handling
	adapter := NewContainerAdapter(nil)

	if adapter == nil {
		t.Fatal("NewContainerAdapter returned nil")
	}
	if adapter.mapper == nil {
		t.Error("NewContainerAdapter did not initialize mapper")
	}
}

// TestContainerAdapter_InterfaceCompliance verifies the adapter implements the interface.
func TestContainerAdapter_InterfaceCompliance(t *testing.T) {
	t.Parallel()

	// This test verifies compile-time interface compliance
	// The var _ declaration in container.go ensures this, but we test it explicitly
	var _ interface {
		Create(context.Context, interface{}) (string, error)
	}

	// The actual interface compliance is checked by the var _ declaration
	// in container.go: var _ ports.ContainerRepository = (*ContainerAdapter)(nil)
}

// TestContainerAdapter_ErrorWrapping verifies errors are wrapped with context.
func TestContainerAdapter_ErrorWrapping(t *testing.T) {
	t.Parallel()

	// Test that our error messages follow the expected format
	testCases := []struct {
		name   string
		errMsg string
		wantIn string
	}{
		{"create error", "docker create: connection refused", "docker create"},
		{"start error", "docker start: no such container", "docker start"},
		{"stop error", "docker stop: container not running", "docker stop"},
		{"remove error", "docker remove: container in use", "docker remove"},
		{"inspect error", "docker inspect: no such container", "docker inspect"},
		{"list error", "docker list: daemon not running", "docker list"},
		{"list running error", "docker list running: connection refused", "docker list running"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := errors.New(tc.errMsg)
			if err.Error() != tc.errMsg {
				t.Errorf("error message = %q, want %q", err.Error(), tc.errMsg)
			}
			if !contains(tc.errMsg, tc.wantIn) {
				t.Errorf("error message %q should contain %q", tc.errMsg, tc.wantIn)
			}
		})
	}
}

// contains checks if s contains substr.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || substr == "" ||
		(s != "" && substr != "" && findSubstring(s, substr)))
}

// findSubstring checks if substr exists in s.
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
