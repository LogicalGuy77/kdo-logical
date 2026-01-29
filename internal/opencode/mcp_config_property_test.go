//go:build property

package opencode

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Validates: Requirements 4.2, 4.6**
// Property 9: MCP Config Environment Sensitivity
// For any MCP server configuration requiring an API key, if the corresponding
// environment variable is missing, the generated config must have that server
// disabled; if present, the server must be enabled with the key substituted.
func TestProperty_MCPConfigEnvironmentSensitivity(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("github disabled when GITHUB_TOKEN missing", prop.ForAll(
		func(otherVars map[string]string) bool {
			// Ensure GITHUB_TOKEN is not in the map
			delete(otherVars, "GITHUB_TOKEN")

			config := GenerateMCPConfig(otherVars)
			return !config.IsServerEnabled("github")
		},
		gen.MapOf(gen.AlphaString(), gen.AlphaString()),
	))

	properties.Property("github enabled when GITHUB_TOKEN present", prop.ForAll(
		func(token string) bool {
			if token == "" {
				return true // Skip empty tokens
			}

			env := map[string]string{"GITHUB_TOKEN": token}
			config := GenerateMCPConfig(env)
			return config.IsServerEnabled("github")
		},
		gen.AnyString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	properties.Property("tavily disabled when TAVILY_API_KEY missing", prop.ForAll(
		func(otherVars map[string]string) bool {
			delete(otherVars, "TAVILY_API_KEY")

			config := GenerateMCPConfig(otherVars)
			return !config.IsServerEnabled("tavily")
		},
		gen.MapOf(gen.AlphaString(), gen.AlphaString()),
	))

	properties.Property("tavily enabled when TAVILY_API_KEY present", prop.ForAll(
		func(key string) bool {
			if key == "" {
				return true
			}

			env := map[string]string{"TAVILY_API_KEY": key}
			config := GenerateMCPConfig(env)
			return config.IsServerEnabled("tavily")
		},
		gen.AnyString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	properties.Property("memory always enabled regardless of env", prop.ForAll(
		func(env map[string]string) bool {
			config := GenerateMCPConfig(env)
			return config.IsServerEnabled("memory")
		},
		gen.MapOf(gen.AlphaString(), gen.AlphaString()),
	))

	properties.Property("context7 always enabled regardless of env", prop.ForAll(
		func(env map[string]string) bool {
			config := GenerateMCPConfig(env)
			return config.IsServerEnabled("context7")
		},
		gen.MapOf(gen.AlphaString(), gen.AlphaString()),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 4.2**
// Property: Environment variable substitution works correctly
func TestProperty_MCPConfigEnvVarSubstitution(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("GITHUB_TOKEN substituted in config", prop.ForAll(
		func(token string) bool {
			if token == "" {
				return true
			}

			env := map[string]string{"GITHUB_TOKEN": token}
			config := GenerateMCPConfig(env)

			github := config.MCPServers["github"]
			return github.Env["GITHUB_PERSONAL_ACCESS_TOKEN"] == token
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	properties.Property("TAVILY_API_KEY substituted in config", prop.ForAll(
		func(key string) bool {
			if key == "" {
				return true
			}

			env := map[string]string{"TAVILY_API_KEY": key}
			config := GenerateMCPConfig(env)

			tavily := config.MCPServers["tavily"]
			return tavily.Env["TAVILY_API_KEY"] == key
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 4.1**
// Property: All default servers are present in generated config
func TestProperty_MCPConfigContainsAllDefaultServers(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 50
	properties := gopter.NewProperties(parameters)

	properties.Property("all default servers present in config", prop.ForAll(
		func(env map[string]string) bool {
			config := GenerateMCPConfig(env)
			defaults := DefaultMCPServers()

			for _, def := range defaults {
				if _, ok := config.MCPServers[def.Name]; !ok {
					return false
				}
			}
			return true
		},
		gen.MapOf(gen.AlphaString(), gen.AlphaString()),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 4.5**
// Property: Generated config is valid JSON
func TestProperty_MCPConfigValidJSON(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("config serializes to valid JSON", prop.ForAll(
		func(env map[string]string) bool {
			config := GenerateMCPConfig(env)
			data, err := MCPConfigToJSON(config)
			return err == nil && len(data) > 0
		},
		gen.MapOf(gen.AlphaString(), gen.AlphaString()),
	))

	properties.TestingRun(t)
}
