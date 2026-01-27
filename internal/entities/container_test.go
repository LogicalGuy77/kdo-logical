package entities

import (
	"testing"
	"time"
)

func TestContainerState_Constants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		state    ContainerState
		expected string
	}{
		{"created state", ContainerStateCreated, "created"},
		{"running state", ContainerStateRunning, "running"},
		{"paused state", ContainerStatePaused, "paused"},
		{"stopped state", ContainerStateStopped, "stopped"},
		{"exited state", ContainerStateExited, "exited"},
		{"removing state", ContainerStateRemoving, "removing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if string(tt.state) != tt.expected {
				t.Errorf("ContainerState = %q, want %q", tt.state, tt.expected)
			}
		})
	}
}

func TestContainerMode_Constants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		mode     ContainerMode
		expected string
	}{
		{"prod mode", ContainerModeProd, "prod"},
		{"dev mode", ContainerModeDev, "dev"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if string(tt.mode) != tt.expected {
				t.Errorf("ContainerMode = %q, want %q", tt.mode, tt.expected)
			}
		})
	}
}

func TestContainer_IsRunning(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		state    ContainerState
		expected bool
	}{
		{"running state returns true", ContainerStateRunning, true},
		{"created state returns false", ContainerStateCreated, false},
		{"paused state returns false", ContainerStatePaused, false},
		{"stopped state returns false", ContainerStateStopped, false},
		{"exited state returns false", ContainerStateExited, false},
		{"removing state returns false", ContainerStateRemoving, false},
		{"empty state returns false", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c := &Container{State: tt.state}
			if got := c.IsRunning(); got != tt.expected {
				t.Errorf("IsRunning() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestContainer_IsManaged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		c        *Container
		expected bool
	}{
		{
			name:     "both name and mode set returns true",
			c:        &Container{Name: "kdo-container", Mode: ContainerModeProd},
			expected: true,
		},
		{
			name:     "dev mode with name returns true",
			c:        &Container{Name: "kdo-dev", Mode: ContainerModeDev},
			expected: true,
		},
		{
			name:     "empty name returns false",
			c:        &Container{Name: "", Mode: ContainerModeProd},
			expected: false,
		},
		{
			name:     "empty mode returns false",
			c:        &Container{Name: "kdo-container", Mode: ""},
			expected: false,
		},
		{
			name:     "both empty returns false",
			c:        &Container{Name: "", Mode: ""},
			expected: false,
		},
		{
			name:     "zero value container returns false",
			c:        &Container{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.c.IsManaged(); got != tt.expected {
				t.Errorf("IsManaged() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestContainer_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		c           *Container
		wantErr     bool
		errField    string
		errContains string
	}{
		{
			name: "valid container with all fields",
			c: &Container{
				ID:        "abc123",
				Name:      "kdo-container",
				Image:     "ghcr.io/actualyze-ai/kdo:latest",
				State:     ContainerStateRunning,
				Mode:      ContainerModeProd,
				CreatedAt: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "valid container with minimal fields",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
			},
			wantErr: false,
		},
		{
			name: "empty name returns error",
			c: &Container{
				Name:  "",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
			},
			wantErr:     true,
			errField:    "name",
			errContains: "cannot be empty",
		},
		{
			name: "empty image returns error",
			c: &Container{
				Name:  "kdo-container",
				Image: "",
			},
			wantErr:     true,
			errField:    "image",
			errContains: "cannot be empty",
		},
		{
			name:        "zero value container returns name error first",
			c:           &Container{},
			wantErr:     true,
			errField:    "name",
			errContains: "cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.c.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				valErr, ok := err.(*ValidationError)
				if !ok {
					t.Errorf("Validate() error type = %T, want *ValidationError", err)
					return
				}
				if valErr.Field != tt.errField {
					t.Errorf("ValidationError.Field = %q, want %q", valErr.Field, tt.errField)
				}
				if valErr.Message != tt.errContains {
					t.Errorf("ValidationError.Message = %q, want %q", valErr.Message, tt.errContains)
				}
			}
		})
	}
}

func TestContainer_Equal(t *testing.T) {
	t.Parallel()

	now := time.Now().Truncate(time.Second)

	tests := []struct {
		name     string
		c        *Container
		other    *Container
		expected bool
	}{
		{
			name:     "both nil returns true",
			c:        nil,
			other:    nil,
			expected: true,
		},
		{
			name:     "first nil returns false",
			c:        nil,
			other:    &Container{Name: "test"},
			expected: false,
		},
		{
			name:     "second nil returns false",
			c:        &Container{Name: "test"},
			other:    nil,
			expected: false,
		},
		{
			name: "identical containers returns true",
			c: &Container{
				ID:        "abc123",
				Name:      "kdo-container",
				Image:     "ghcr.io/actualyze-ai/kdo:latest",
				State:     ContainerStateRunning,
				Mode:      ContainerModeProd,
				CreatedAt: now,
			},
			other: &Container{
				ID:        "abc123",
				Name:      "kdo-container",
				Image:     "ghcr.io/actualyze-ai/kdo:latest",
				State:     ContainerStateRunning,
				Mode:      ContainerModeProd,
				CreatedAt: now,
			},
			expected: true,
		},
		{
			name: "different ID returns false",
			c: &Container{
				ID:    "abc123",
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
			},
			other: &Container{
				ID:    "xyz789",
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
			},
			expected: false,
		},
		{
			name: "different Name returns false",
			c: &Container{
				Name:  "kdo-container-1",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
			},
			other: &Container{
				Name:  "kdo-container-2",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
			},
			expected: false,
		},
		{
			name: "different Image returns false",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:v1",
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:v2",
			},
			expected: false,
		},
		{
			name: "different State returns false",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				State: ContainerStateRunning,
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				State: ContainerStateStopped,
			},
			expected: false,
		},
		{
			name: "different Mode returns false",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Mode:  ContainerModeProd,
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Mode:  ContainerModeDev,
			},
			expected: false,
		},
		{
			name: "different CreatedAt returns false",
			c: &Container{
				Name:      "kdo-container",
				Image:     "ghcr.io/actualyze-ai/kdo:latest",
				CreatedAt: now,
			},
			other: &Container{
				Name:      "kdo-container",
				Image:     "ghcr.io/actualyze-ai/kdo:latest",
				CreatedAt: now.Add(time.Hour),
			},
			expected: false,
		},
		{
			name: "same time with nanosecond difference returns true",
			c: &Container{
				Name:      "kdo-container",
				Image:     "ghcr.io/actualyze-ai/kdo:latest",
				CreatedAt: now,
			},
			other: &Container{
				Name:      "kdo-container",
				Image:     "ghcr.io/actualyze-ai/kdo:latest",
				CreatedAt: now.Add(100 * time.Millisecond),
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.c.Equal(tt.other); got != tt.expected {
				t.Errorf("Equal() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestContainer_Equal_Ports(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		c        *Container
		other    *Container
		expected bool
	}{
		{
			name: "same ports returns true",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Ports: []PortMapping{
					{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"},
				},
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Ports: []PortMapping{
					{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"},
				},
			},
			expected: true,
		},
		{
			name: "different port count returns false",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Ports: []PortMapping{
					{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"},
				},
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Ports: []PortMapping{
					{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"},
					{HostPort: "443", ContainerPort: "443", Protocol: "tcp"},
				},
			},
			expected: false,
		},
		{
			name: "different port values returns false",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Ports: []PortMapping{
					{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"},
				},
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Ports: []PortMapping{
					{HostPort: "9090", ContainerPort: "80", Protocol: "tcp"},
				},
			},
			expected: false,
		},
		{
			name: "both empty ports returns true",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Ports: []PortMapping{},
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Ports: []PortMapping{},
			},
			expected: true,
		},
		{
			name: "both nil ports returns true",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Ports: nil,
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Ports: nil,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.c.Equal(tt.other); got != tt.expected {
				t.Errorf("Equal() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestContainer_Equal_Mounts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		c        *Container
		other    *Container
		expected bool
	}{
		{
			name: "same mounts returns true",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Mounts: []MountMapping{
					{Source: "/host/path", Target: "/container/path", ReadOnly: false},
				},
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Mounts: []MountMapping{
					{Source: "/host/path", Target: "/container/path", ReadOnly: false},
				},
			},
			expected: true,
		},
		{
			name: "different mount count returns false",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Mounts: []MountMapping{
					{Source: "/host/path", Target: "/container/path", ReadOnly: false},
				},
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Mounts: []MountMapping{
					{Source: "/host/path", Target: "/container/path", ReadOnly: false},
					{Source: "/host/path2", Target: "/container/path2", ReadOnly: true},
				},
			},
			expected: false,
		},
		{
			name: "different mount values returns false",
			c: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Mounts: []MountMapping{
					{Source: "/host/path", Target: "/container/path", ReadOnly: false},
				},
			},
			other: &Container{
				Name:  "kdo-container",
				Image: "ghcr.io/actualyze-ai/kdo:latest",
				Mounts: []MountMapping{
					{Source: "/host/path", Target: "/container/path", ReadOnly: true},
				},
			},
			expected: false,
		},
		{
			name: "both empty mounts returns true",
			c: &Container{
				Name:   "kdo-container",
				Image:  "ghcr.io/actualyze-ai/kdo:latest",
				Mounts: []MountMapping{},
			},
			other: &Container{
				Name:   "kdo-container",
				Image:  "ghcr.io/actualyze-ai/kdo:latest",
				Mounts: []MountMapping{},
			},
			expected: true,
		},
		{
			name: "both nil mounts returns true",
			c: &Container{
				Name:   "kdo-container",
				Image:  "ghcr.io/actualyze-ai/kdo:latest",
				Mounts: nil,
			},
			other: &Container{
				Name:   "kdo-container",
				Image:  "ghcr.io/actualyze-ai/kdo:latest",
				Mounts: nil,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.c.Equal(tt.other); got != tt.expected {
				t.Errorf("Equal() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestPortMapping_Struct(t *testing.T) {
	t.Parallel()

	pm := PortMapping{
		HostPort:      "8080",
		ContainerPort: "80",
		Protocol:      "tcp",
	}

	if pm.HostPort != "8080" {
		t.Errorf("HostPort = %q, want %q", pm.HostPort, "8080")
	}
	if pm.ContainerPort != "80" {
		t.Errorf("ContainerPort = %q, want %q", pm.ContainerPort, "80")
	}
	if pm.Protocol != "tcp" {
		t.Errorf("Protocol = %q, want %q", pm.Protocol, "tcp")
	}
}

func TestMountMapping_Struct(t *testing.T) {
	t.Parallel()

	mm := MountMapping{
		Source:   "/host/path",
		Target:   "/container/path",
		ReadOnly: true,
	}

	if mm.Source != "/host/path" {
		t.Errorf("Source = %q, want %q", mm.Source, "/host/path")
	}
	if mm.Target != "/container/path" {
		t.Errorf("Target = %q, want %q", mm.Target, "/container/path")
	}
	if !mm.ReadOnly {
		t.Error("ReadOnly = false, want true")
	}
}

func TestEqualPortMappings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		a        []PortMapping
		b        []PortMapping
		expected bool
	}{
		{
			name:     "both nil returns true",
			a:        nil,
			b:        nil,
			expected: true,
		},
		{
			name:     "both empty returns true",
			a:        []PortMapping{},
			b:        []PortMapping{},
			expected: true,
		},
		{
			name:     "nil and empty returns true",
			a:        nil,
			b:        []PortMapping{},
			expected: true,
		},
		{
			name:     "same single element returns true",
			a:        []PortMapping{{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"}},
			b:        []PortMapping{{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"}},
			expected: true,
		},
		{
			name:     "different length returns false",
			a:        []PortMapping{{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"}},
			b:        []PortMapping{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := equalPortMappings(tt.a, tt.b); got != tt.expected {
				t.Errorf("equalPortMappings() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestEqualMountMappings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		a        []MountMapping
		b        []MountMapping
		expected bool
	}{
		{
			name:     "both nil returns true",
			a:        nil,
			b:        nil,
			expected: true,
		},
		{
			name:     "both empty returns true",
			a:        []MountMapping{},
			b:        []MountMapping{},
			expected: true,
		},
		{
			name:     "nil and empty returns true",
			a:        nil,
			b:        []MountMapping{},
			expected: true,
		},
		{
			name:     "same single element returns true",
			a:        []MountMapping{{Source: "/host", Target: "/container", ReadOnly: false}},
			b:        []MountMapping{{Source: "/host", Target: "/container", ReadOnly: false}},
			expected: true,
		},
		{
			name:     "different length returns false",
			a:        []MountMapping{{Source: "/host", Target: "/container", ReadOnly: false}},
			b:        []MountMapping{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := equalMountMappings(tt.a, tt.b); got != tt.expected {
				t.Errorf("equalMountMappings() = %v, want %v", got, tt.expected)
			}
		})
	}
}
