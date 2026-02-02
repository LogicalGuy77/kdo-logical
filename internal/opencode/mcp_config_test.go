package opencode

import (
	"encoding/json"
	"testing"
)

func TestGenerateMCPConfig_AllEnvVarsPresent(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"GITHUB_TOKEN": "gh_token",
	}

	config := GenerateMCPConfig(env)

	// GitHub should be enabled
	if !config.IsServerEnabled("github") {
		t.Error("github server should be enabled when GITHUB_TOKEN is set")
	}

	// Memory and context7 should always be enabled (no required env)
	if !config.IsServerEnabled("memory") {
		t.Error("memory server should always be enabled")
	}
	if !config.IsServerEnabled("context7") {
		t.Error("context7 server should always be enabled")
	}

	// TAVILY should be disabled by default even if key is present
	if config.IsServerEnabled("tavily") {
		t.Error("tavily server should be disabled by default even when TAVILY_API_KEY is set")
	}
}

func TestGenerateMCPConfig_EXAEnabled(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"EXA_API_KEY": "exa_token",
	}

	config := GenerateMCPConfig(env)

	// EXA should be enabled when API key is present
	if !config.IsServerEnabled("exa") {
		t.Error("exa server should be enabled when EXA_API_KEY is set")
	}
}

func TestGenerateMCPConfig_EXADisabledWithoutKey(t *testing.T) {
	t.Parallel()

	env := map[string]string{}

	config := GenerateMCPConfig(env)

	// EXA should be disabled when API key is missing
	if config.IsServerEnabled("exa") {
		t.Error("exa server should be disabled when EXA_API_KEY is missing")
	}
}

func TestGenerateMCPConfig_TavilyExplicitlyEnabled(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"TAVILY_API_KEY":    "tvly_token",
		"KDO_ENABLE_TAVILY": "true",
	}

	config := GenerateMCPConfig(env)

	// TAVILY should be enabled when explicitly enabled
	if !config.IsServerEnabled("tavily") {
		t.Error("tavily server should be enabled when KDO_ENABLE_TAVILY=true and TAVILY_API_KEY is set")
	}
}

func TestGenerateMCPConfig_MissingEnvVars(t *testing.T) {
	t.Parallel()

	env := map[string]string{} // No env vars

	config := GenerateMCPConfig(env)

	// GitHub should be disabled
	if config.IsServerEnabled("github") {
		t.Error("github server should be disabled when GITHUB_TOKEN is missing")
	}

	// Memory should still be enabled
	if !config.IsServerEnabled("memory") {
		t.Error("memory server should always be enabled")
	}
}

func TestGenerateMCPConfig_EnvVarSubstitution(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"GITHUB_TOKEN": "my_github_token",
	}

	config := GenerateMCPConfig(env)

	github := config.MCPServers["github"]
	if github.Env["GITHUB_PERSONAL_ACCESS_TOKEN"] != "my_github_token" {
		t.Errorf("GITHUB_PERSONAL_ACCESS_TOKEN = %s, want my_github_token",
			github.Env["GITHUB_PERSONAL_ACCESS_TOKEN"])
	}
}

func TestMCPConfigToJSON(t *testing.T) {
	t.Parallel()

	config := &MCPConfig{
		MCPServers: map[string]MCPServer{
			"test": {
				Command:  "npx",
				Args:     []string{"-y", "test-server"},
				Disabled: false,
			},
		},
	}

	data, err := MCPConfigToJSON(config)
	if err != nil {
		t.Fatalf("MCPConfigToJSON() error = %v", err)
	}

	// Verify it's valid JSON
	var parsed MCPConfig
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if parsed.MCPServers["test"].Command != "npx" {
		t.Error("JSON round-trip failed")
	}
}

func TestEnabledServers(t *testing.T) {
	t.Parallel()

	config := &MCPConfig{
		MCPServers: map[string]MCPServer{
			"enabled1":  {Disabled: false},
			"enabled2":  {Disabled: false},
			"disabled1": {Disabled: true},
		},
	}

	enabled := config.EnabledServers()

	if len(enabled) != 2 {
		t.Errorf("EnabledServers() returned %d servers, want 2", len(enabled))
	}

	// Check that disabled server is not in the list
	for _, name := range enabled {
		if name == "disabled1" {
			t.Error("disabled1 should not be in enabled servers")
		}
	}
}

func TestSubstituteEnvVar(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		env   map[string]string
		want  string
	}{
		{
			name:  "simple substitution",
			value: "${MY_VAR}",
			env:   map[string]string{"MY_VAR": "value"},
			want:  "value",
		},
		{
			name:  "no substitution needed",
			value: "plain_value",
			env:   map[string]string{},
			want:  "plain_value",
		},
		{
			name:  "missing env var",
			value: "${MISSING}",
			env:   map[string]string{},
			want:  "${MISSING}",
		},
		{
			name:  "malformed pattern",
			value: "${INCOMPLETE",
			env:   map[string]string{"INCOMPLETE": "value"},
			want:  "${INCOMPLETE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := substituteEnvVar(tt.value, tt.env)
			if result != tt.want {
				t.Errorf("substituteEnvVar() = %s, want %s", result, tt.want)
			}
		})
	}
}

func TestDefaultMCPServers(t *testing.T) {
	t.Parallel()

	servers := DefaultMCPServers()

	if len(servers) == 0 {
		t.Error("DefaultMCPServers() returned empty list")
	}

	// Check that expected servers are present
	expectedNames := []string{"exa", "github", "memory", "context7", "tavily", "aws-docs"}
	serverNames := make(map[string]bool)
	for _, s := range servers {
		serverNames[s.Name] = true
	}

	for _, name := range expectedNames {
		if !serverNames[name] {
			t.Errorf("Expected server %s not found", name)
		}
	}
}
