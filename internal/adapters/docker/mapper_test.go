package docker

import (
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/go-connections/nat"

	"github.com/actualyze-ai/kdo/internal/entities"
	"github.com/actualyze-ai/kdo/internal/usecases/ports"
)

func TestNewMapper(t *testing.T) {
	t.Parallel()

	mapper := NewMapper()
	if mapper == nil {
		t.Error("NewMapper() returned nil")
	}
}

func TestMapper_ToDockerConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    ports.CreateContainerInput
		wantImg  string
		wantTTY  bool
		wantWork string
	}{
		{
			name: "basic config",
			input: ports.CreateContainerInput{
				Image:       "ghcr.io/actualyze-ai/kdo:latest",
				Interactive: true,
				WorkDir:     "/app", // Host path is ignored, always uses /workspace
				Mode:        entities.ContainerModeProd,
			},
			wantImg:  "ghcr.io/actualyze-ai/kdo:latest",
			wantTTY:  true,
			wantWork: "/workspace", // Container always uses /workspace
		},
		{
			name: "default workdir",
			input: ports.CreateContainerInput{
				Image: "test:latest",
				Mode:  entities.ContainerModeDev,
			},
			wantImg:  "test:latest",
			wantTTY:  false,
			wantWork: "/workspace",
		},
	}

	mapper := NewMapper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := mapper.ToDockerConfig(tt.input)

			if cfg.Image != tt.wantImg {
				t.Errorf("Image = %q, want %q", cfg.Image, tt.wantImg)
			}
			if cfg.Tty != tt.wantTTY {
				t.Errorf("Tty = %v, want %v", cfg.Tty, tt.wantTTY)
			}
			if cfg.WorkingDir != tt.wantWork {
				t.Errorf("WorkingDir = %q, want %q", cfg.WorkingDir, tt.wantWork)
			}
		})
	}
}

func TestMapper_ToDockerConfig_Labels(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		mode     entities.ContainerMode
		wantMode string
	}{
		{
			name:     "prod mode",
			mode:     entities.ContainerModeProd,
			wantMode: "prod",
		},
		{
			name:     "dev mode",
			mode:     entities.ContainerModeDev,
			wantMode: "dev",
		},
	}

	mapper := NewMapper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := ports.CreateContainerInput{
				Image: "test:latest",
				Mode:  tt.mode,
			}
			cfg := mapper.ToDockerConfig(input)

			if cfg.Labels[LabelManaged] != "true" {
				t.Errorf("Labels[%s] = %q, want %q", LabelManaged, cfg.Labels[LabelManaged], "true")
			}
			if cfg.Labels[LabelMode] != tt.wantMode {
				t.Errorf("Labels[%s] = %q, want %q", LabelMode, cfg.Labels[LabelMode], tt.wantMode)
			}
		})
	}
}

func TestMapper_ToDockerConfig_EnvVars(t *testing.T) {
	t.Parallel()

	mapper := NewMapper()
	input := ports.CreateContainerInput{
		Image: "test:latest",
		Mode:  entities.ContainerModeProd,
		EnvVars: map[string]string{
			"FOO": "bar",
			"BAZ": "qux",
		},
		User: "testuser",
		UID:  1000,
		GID:  1000,
	}

	cfg := mapper.ToDockerConfig(input)

	envMap := make(map[string]bool)
	for _, env := range cfg.Env {
		envMap[env] = true
	}

	expectedEnvs := []string{"FOO=bar", "BAZ=qux", "KDO_USER=testuser", "KDO_UID=1000", "KDO_GID=1000"}
	for _, expected := range expectedEnvs {
		if !envMap[expected] {
			t.Errorf("Expected env %q not found in %v", expected, cfg.Env)
		}
	}
}

func TestMapper_ToHostConfig(t *testing.T) {
	t.Parallel()

	mapper := NewMapper()
	input := ports.CreateContainerInput{
		Image: "test:latest",
		Mode:  entities.ContainerModeProd,
		Mounts: []entities.MountMapping{
			{Source: "/host/path", Target: "/container/path", ReadOnly: false},
			{Source: "/host/ro", Target: "/container/ro", ReadOnly: true},
		},
		Ports: []entities.PortMapping{
			{HostPort: "8080", ContainerPort: "80", Protocol: "tcp"},
		},
	}

	hostCfg := mapper.ToHostConfig(input)

	// Check mounts
	if len(hostCfg.Mounts) != 2 {
		t.Fatalf("Expected 2 mounts, got %d", len(hostCfg.Mounts))
	}

	if hostCfg.Mounts[0].Source != "/host/path" {
		t.Errorf("Mount[0].Source = %q, want %q", hostCfg.Mounts[0].Source, "/host/path")
	}
	if hostCfg.Mounts[0].Target != "/container/path" {
		t.Errorf("Mount[0].Target = %q, want %q", hostCfg.Mounts[0].Target, "/container/path")
	}
	if hostCfg.Mounts[0].Type != mount.TypeBind {
		t.Errorf("Mount[0].Type = %v, want %v", hostCfg.Mounts[0].Type, mount.TypeBind)
	}
	if hostCfg.Mounts[1].ReadOnly != true {
		t.Errorf("Mount[1].ReadOnly = %v, want true", hostCfg.Mounts[1].ReadOnly)
	}

	// Check port bindings
	containerPort := nat.Port("80/tcp")
	bindings, ok := hostCfg.PortBindings[containerPort]
	if !ok {
		t.Fatalf("Port binding for %s not found", containerPort)
	}
	if len(bindings) != 1 {
		t.Fatalf("Expected 1 binding, got %d", len(bindings))
	}
	if bindings[0].HostPort != "8080" {
		t.Errorf("HostPort = %q, want %q", bindings[0].HostPort, "8080")
	}
}

func TestMapper_ToEntity(t *testing.T) {
	t.Parallel()

	mapper := NewMapper()
	created := time.Now().Unix()

	dockerContainer := container.Summary{
		ID:      "abc123def456",
		Names:   []string{"/kdo-container"},
		Image:   "ghcr.io/actualyze-ai/kdo:latest",
		State:   "running",
		Created: created,
		Labels: map[string]string{
			LabelManaged: "true",
			LabelMode:    "dev",
		},
		Ports: []container.Port{
			{PublicPort: 8080, PrivatePort: 80, Type: "tcp"},
		},
		Mounts: []container.MountPoint{
			{Source: "/host", Destination: "/container", RW: true},
		},
	}

	entity := mapper.ToEntity(dockerContainer)

	if entity.ID != "abc123def456" {
		t.Errorf("ID = %q, want %q", entity.ID, "abc123def456")
	}
	if entity.Name != "kdo-container" {
		t.Errorf("Name = %q, want %q", entity.Name, "kdo-container")
	}
	if entity.Image != "ghcr.io/actualyze-ai/kdo:latest" {
		t.Errorf("Image = %q, want %q", entity.Image, "ghcr.io/actualyze-ai/kdo:latest")
	}
	if entity.State != entities.ContainerStateRunning {
		t.Errorf("State = %v, want %v", entity.State, entities.ContainerStateRunning)
	}
	if entity.Mode != entities.ContainerModeDev {
		t.Errorf("Mode = %v, want %v", entity.Mode, entities.ContainerModeDev)
	}
	if entity.CreatedAt.Unix() != created {
		t.Errorf("CreatedAt = %v, want %v", entity.CreatedAt.Unix(), created)
	}
}

func TestMapper_ToEntities(t *testing.T) {
	t.Parallel()

	mapper := NewMapper()
	containers := []container.Summary{
		{ID: "id1", Names: []string{"/container1"}, State: "running", Labels: map[string]string{LabelMode: "prod"}},
		{ID: "id2", Names: []string{"/container2"}, State: "exited", Labels: map[string]string{LabelMode: "dev"}},
	}

	result := mapper.ToEntities(containers)

	if len(result) != 2 {
		t.Fatalf("Expected 2 entities, got %d", len(result))
	}
	if result[0].ID != "id1" {
		t.Errorf("result[0].ID = %q, want %q", result[0].ID, "id1")
	}
	if result[1].ID != "id2" {
		t.Errorf("result[1].ID = %q, want %q", result[1].ID, "id2")
	}
}

func TestMapper_mapState(t *testing.T) {
	t.Parallel()

	tests := []struct {
		state string
		want  entities.ContainerState
	}{
		{"created", entities.ContainerStateCreated},
		{"running", entities.ContainerStateRunning},
		{"paused", entities.ContainerStatePaused},
		{"exited", entities.ContainerStateExited},
		{"removing", entities.ContainerStateRemoving},
		{"RUNNING", entities.ContainerStateRunning}, // case insensitive
		{"unknown", entities.ContainerStateStopped}, // default
		{"", entities.ContainerStateStopped},        // empty
	}

	mapper := NewMapper()
	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			t.Parallel()

			got := mapper.mapState(tt.state)
			if got != tt.want {
				t.Errorf("mapState(%q) = %v, want %v", tt.state, got, tt.want)
			}
		})
	}
}

func TestMapper_mapMode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		labels map[string]string
		want   entities.ContainerMode
	}{
		{"dev mode", map[string]string{LabelMode: "dev"}, entities.ContainerModeDev},
		{"prod mode", map[string]string{LabelMode: "prod"}, entities.ContainerModeProd},
		{"empty labels", map[string]string{}, entities.ContainerModeProd},
		{"nil labels", nil, entities.ContainerModeProd},
		{"unknown mode", map[string]string{LabelMode: "unknown"}, entities.ContainerModeProd},
	}

	mapper := NewMapper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := mapper.mapMode(tt.labels)
			if got != tt.want {
				t.Errorf("mapMode(%v) = %v, want %v", tt.labels, got, tt.want)
			}
		})
	}
}

func TestMapper_trimContainerName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		names []string
		want  string
	}{
		{[]string{"/container"}, "container"},
		{[]string{"container"}, "container"},
		{[]string{"/my-container", "/alias"}, "my-container"},
		{[]string{}, ""},
		{nil, ""},
	}

	mapper := NewMapper()
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			got := mapper.trimContainerName(tt.names)
			if got != tt.want {
				t.Errorf("trimContainerName(%v) = %q, want %q", tt.names, got, tt.want)
			}
		})
	}
}

func TestMapper_buildPortBindings_DefaultProtocol(t *testing.T) {
	t.Parallel()

	mapper := NewMapper()
	portMappings := []entities.PortMapping{
		{HostPort: "8080", ContainerPort: "80", Protocol: ""},
	}

	exposedPorts, portBindings := mapper.buildPortBindings(portMappings)

	// Should default to tcp
	containerPort := nat.Port("80/tcp")
	if _, ok := exposedPorts[containerPort]; !ok {
		t.Errorf("Expected exposed port %s not found", containerPort)
	}
	if _, ok := portBindings[containerPort]; !ok {
		t.Errorf("Expected port binding for %s not found", containerPort)
	}
}

func TestMapper_buildPortBindings_Empty(t *testing.T) {
	t.Parallel()

	mapper := NewMapper()
	exposedPorts, portBindings := mapper.buildPortBindings(nil)

	if exposedPorts != nil {
		t.Errorf("Expected nil exposedPorts, got %v", exposedPorts)
	}
	if portBindings != nil {
		t.Errorf("Expected nil portBindings, got %v", portBindings)
	}
}
