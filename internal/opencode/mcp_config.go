package opencode

import (
	"encoding/json"
	"fmt"
)

// MCPConfig represents the MCP server configuration.
type MCPConfig struct {
	MCPServers map[string]MCPServer `json:"mcpServers"`
}

// MCPServer represents a single MCP server configuration.
type MCPServer struct {
	Command     string            `json:"command"`
	Args        []string          `json:"args"`
	Env         map[string]string `json:"env,omitempty"`
	Disabled    bool              `json:"disabled"`
	AutoApprove []string          `json:"autoApprove,omitempty"`
}

// MCPServerDefinition defines an MCP server with its requirements.
type MCPServerDefinition struct {
	Name        string
	Command     string
	Args        []string
	EnvKey      string // Required environment variable
	EnvVars     map[string]string
	AutoApprove []string
}

// DefaultMCPServers returns the list of default MCP server definitions.
func DefaultMCPServers() []MCPServerDefinition {
	return []MCPServerDefinition{
		newEXAServer(),
		newGitHubServer(),
		newMemoryServer(),
		newContext7Server(),
		newTavilyServer(),
		newAWSDocsServer(),
	}
}

func newEXAServer() MCPServerDefinition {
	return MCPServerDefinition{
		Name:    "exa",
		Command: "npx",
		Args:    []string{"-y", "@exa/mcp-server-exa"},
		EnvKey:  "EXA_API_KEY",
		EnvVars: map[string]string{"EXA_API_KEY": "${EXA_API_KEY}"},
	}
}

func newGitHubServer() MCPServerDefinition {
	return MCPServerDefinition{
		Name:    "github",
		Command: "npx",
		Args:    []string{"-y", "@modelcontextprotocol/server-github"},
		EnvKey:  "GITHUB_TOKEN",
		EnvVars: map[string]string{"GITHUB_PERSONAL_ACCESS_TOKEN": "${GITHUB_TOKEN}"},
	}
}

func newMemoryServer() MCPServerDefinition {
	return MCPServerDefinition{
		Name:    "memory",
		Command: "npx",
		Args:    []string{"-y", "@modelcontextprotocol/server-memory"},
	}
}

func newContext7Server() MCPServerDefinition {
	return MCPServerDefinition{
		Name:    "context7",
		Command: "npx",
		Args:    []string{"-y", "@upstash/context7-mcp@latest"},
	}
}

func newTavilyServer() MCPServerDefinition {
	return MCPServerDefinition{
		Name:    "tavily",
		Command: "npx",
		Args:    []string{"-y", "tavily-mcp@latest"},
		EnvKey:  "TAVILY_API_KEY",
		EnvVars: map[string]string{"TAVILY_API_KEY": "${TAVILY_API_KEY}"},
	}
}

func newAWSDocsServer() MCPServerDefinition {
	return MCPServerDefinition{
		Name:    "aws-docs",
		Command: "uvx",
		Args:    []string{"awslabs.aws-documentation-mcp-server@latest"},
		EnvVars: map[string]string{"FASTMCP_LOG_LEVEL": "ERROR"},
	}
}

// GenerateMCPConfig generates MCP configuration based on environment variables.
// Servers requiring API keys are disabled if the key is not present.
func GenerateMCPConfig(env map[string]string) *MCPConfig {
	config := &MCPConfig{
		MCPServers: make(map[string]MCPServer),
	}

	for _, def := range DefaultMCPServers() {
		server := buildMCPServer(def, env)
		config.MCPServers[def.Name] = server
	}

	return config
}

// buildMCPServer creates an MCPServer from a definition and environment.
func buildMCPServer(def MCPServerDefinition, env map[string]string) MCPServer {
	server := MCPServer{
		Command:     def.Command,
		Args:        def.Args,
		AutoApprove: def.AutoApprove,
	}

	// Special handling for TAVILY - disabled by default unless explicitly enabled
	if def.Name == "tavily" {
		if enableTavily, ok := env["KDO_ENABLE_TAVILY"]; !ok || enableTavily != "true" {
			server.Disabled = true
		} else if _, hasKey := env[def.EnvKey]; !hasKey {
			// TAVILY enabled but no API key
			server.Disabled = true
		}
	} else {
		// Check if required env var is present for other servers
		if def.EnvKey != "" {
			if _, ok := env[def.EnvKey]; !ok {
				server.Disabled = true
			}
		}
	}

	// Substitute environment variables in EnvVars
	if len(def.EnvVars) > 0 {
		server.Env = substituteEnvVars(def.EnvVars, env)
	}

	return server
}

// substituteEnvVars replaces ${VAR} patterns with actual values.
func substituteEnvVars(vars, env map[string]string) map[string]string {
	result := make(map[string]string)

	for k, v := range vars {
		result[k] = substituteEnvVar(v, env)
	}

	return result
}

// substituteEnvVar replaces ${VAR} pattern with actual value.
func substituteEnvVar(value string, env map[string]string) string {
	if len(value) < 4 || value[0] != '$' || value[1] != '{' {
		return value
	}

	// Extract variable name from ${VAR}
	end := len(value) - 1
	if value[end] != '}' {
		return value
	}

	varName := value[2:end]
	if envValue, ok := env[varName]; ok {
		return envValue
	}

	return value
}

// MCPConfigToJSON converts MCPConfig to JSON bytes.
func MCPConfigToJSON(config *MCPConfig) ([]byte, error) {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling MCP config: %w", err)
	}
	return data, nil
}

// IsServerEnabled returns true if the server is enabled in the config.
func (c *MCPConfig) IsServerEnabled(name string) bool {
	server, ok := c.MCPServers[name]
	if !ok {
		return false
	}
	return !server.Disabled
}

// EnabledServers returns a list of enabled server names.
func (c *MCPConfig) EnabledServers() []string {
	var enabled []string

	for name, server := range c.MCPServers {
		if !server.Disabled {
			enabled = append(enabled, name)
		}
	}

	return enabled
}

// DisabledServers returns a list of disabled server names with reasons.
func (c *MCPConfig) DisabledServers() map[string]string {
	disabled := make(map[string]string)

	for name, server := range c.MCPServers {
		if server.Disabled {
			disabled[name] = getDisabledReason(name)
		}
	}

	return disabled
}

// getDisabledReason returns the reason a server is disabled.
func getDisabledReason(name string) string {
	for _, def := range DefaultMCPServers() {
		if def.Name == name && def.EnvKey != "" {
			return fmt.Sprintf("missing %s environment variable", def.EnvKey)
		}
	}
	return "disabled by configuration"
}

// MCPServerStatus represents the status of an MCP server (Req 4.4).
type MCPServerStatus struct {
	Name    string
	Enabled bool
	Reason  string
	Command string
}

// GetServerStatuses returns status information for all MCP servers (Req 4.4).
func (c *MCPConfig) GetServerStatuses() []MCPServerStatus {
	var statuses []MCPServerStatus

	for name, server := range c.MCPServers {
		status := MCPServerStatus{
			Name:    name,
			Enabled: !server.Disabled,
			Command: server.Command,
		}

		if server.Disabled {
			status.Reason = getDisabledReason(name)
		} else {
			status.Reason = "ready"
		}

		statuses = append(statuses, status)
	}

	return statuses
}

// LogDisabledServers logs information about disabled MCP servers (Req 4.4).
// Returns a slice of log messages for disabled servers.
func (c *MCPConfig) LogDisabledServers() []string {
	var messages []string

	for name, reason := range c.DisabledServers() {
		messages = append(messages, fmt.Sprintf("MCP server '%s' disabled: %s", name, reason))
	}

	return messages
}
