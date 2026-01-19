package mcp

import (
	"testing"
)

func TestNewServer_ValidConfig(t *testing.T) {
	cfg := ServerConfig{
		Name:    "test-server",
		Version: "1.0.0",
		Verbose: false,
	}

	srv := NewServer(cfg)

	if srv == nil {
		t.Fatal("expected non-nil server")
	}

	if srv.mcpServer == nil {
		t.Error("expected non-nil MCP server")
	}

	if srv.executor == nil {
		t.Error("expected non-nil executor")
	}
}

//nolint:funlen // Table-driven test with multiple test cases
func TestNewServer_ServerInfoContainsCorrectNameAndVersion(t *testing.T) {
	tests := []struct {
		name    string
		srvName string
		version string
	}{
		{
			name:    "standard version",
			srvName: "kdo",
			version: "1.0.0",
		},
		{
			name:    "dev version",
			srvName: "kdo-dev",
			version: "0.0.1-dev",
		},
		{
			name:    "semantic version with prerelease",
			srvName: "test-server",
			version: "2.1.0-beta.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := ServerConfig{
				Name:    tt.srvName,
				Version: tt.version,
			}

			srv := NewServer(cfg)

			name, version := srv.GetServerInfo()

			if name != tt.srvName {
				t.Errorf("expected name %q, got %q", tt.srvName, name)
			}

			if version != tt.version {
				t.Errorf("expected version %q, got %q", tt.version, version)
			}
		})
	}
}

func TestNewServer_VerboseConfig(t *testing.T) {
	cfg := ServerConfig{
		Name:    "test-server",
		Version: "1.0.0",
		Verbose: true,
	}

	srv := NewServer(cfg)

	if srv.config.Verbose != true {
		t.Error("expected verbose to be true")
	}
}

func TestNewServer_RegistersTools(t *testing.T) {
	cfg := ServerConfig{
		Name:    "test-server",
		Version: "1.0.0",
	}

	srv := NewServer(cfg)

	if srv.GetMCPServer() == nil {
		t.Fatal("expected non-nil MCP server")
	}
}

func TestGetServerInfo_ReturnsConfigValues(t *testing.T) {
	cfg := ServerConfig{
		Name:    "my-server",
		Version: "3.2.1",
	}

	srv := NewServer(cfg)

	name, version := srv.GetServerInfo()

	if name != cfg.Name {
		t.Errorf("expected name %q, got %q", cfg.Name, name)
	}

	if version != cfg.Version {
		t.Errorf("expected version %q, got %q", cfg.Version, version)
	}
}

func TestNewServer_WithMemoryConfig_RegistersMemoryTools(t *testing.T) {
	// Create a temp directory for the worktree path
	tmpDir := t.TempDir()

	cfg := ServerConfig{
		Name:         "test-server",
		Version:      "1.0.0",
		WorktreePath: tmpDir,
		SessionID:    "test-session-123",
	}

	srv := NewServer(cfg)

	if srv.GetMemoryHandlers() == nil {
		t.Error("expected non-nil memory handlers when WorktreePath and SessionID are provided")
	}
}

func TestNewServer_WithoutMemoryConfig_NoMemoryHandlers(t *testing.T) {
	cfg := ServerConfig{
		Name:    "test-server",
		Version: "1.0.0",
	}

	srv := NewServer(cfg)

	if srv.GetMemoryHandlers() != nil {
		t.Error("expected nil memory handlers when WorktreePath and SessionID are not provided")
	}
}

func TestNewServer_WithOnlyWorktreePath_NoMemoryHandlers(t *testing.T) {
	cfg := ServerConfig{
		Name:         "test-server",
		Version:      "1.0.0",
		WorktreePath: "/some/path",
	}

	srv := NewServer(cfg)

	if srv.GetMemoryHandlers() != nil {
		t.Error("expected nil memory handlers when only WorktreePath is provided")
	}
}

func TestNewServer_WithOnlySessionID_NoMemoryHandlers(t *testing.T) {
	cfg := ServerConfig{
		Name:      "test-server",
		Version:   "1.0.0",
		SessionID: "test-session-123",
	}

	srv := NewServer(cfg)

	if srv.GetMemoryHandlers() != nil {
		t.Error("expected nil memory handlers when only SessionID is provided")
	}
}
