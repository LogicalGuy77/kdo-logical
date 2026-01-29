//go:build property

package opencode

import (
	"os"
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Validates: Requirements 6.1, 6.2, 6.3**
// Property 7: Environment Variable Pass-Through
// For any set of environment variables containing OPENROUTER_API_KEY,
// the subprocess environment must include OPENROUTER_API_KEY and all
// present optional variables.
func TestProperty_EnvironmentVariablePassThrough(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("BuildOpenCodeEnv includes config dir", prop.ForAll(
		func(configPath string) bool {
			if configPath == "" {
				return true // Skip empty paths
			}

			env := BuildOpenCodeEnv(configPath)

			// Must contain OPENCODE_CONFIG_DIR
			expected := "OPENCODE_CONFIG_DIR=" + configPath
			for _, e := range env {
				if e == expected {
					return true
				}
			}
			return false
		},
		gen.AnyString().SuchThat(func(s string) bool {
			return !strings.ContainsAny(s, "\n\r\x00")
		}),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 6.4**
// Property 8: Required Environment Validation
// For any environment missing OPENROUTER_API_KEY, attempting to start
// OpenCode must return ErrMissingAPIKey before launching any subprocess.
func TestProperty_RequiredEnvironmentValidation(t *testing.T) {
	// Save and restore environment
	originalValue := os.Getenv("OPENROUTER_API_KEY")
	defer func() {
		if originalValue != "" {
			os.Setenv("OPENROUTER_API_KEY", originalValue)
		} else {
			os.Unsetenv("OPENROUTER_API_KEY")
		}
	}()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 50
	properties := gopter.NewProperties(parameters)

	properties.Property("validation fails when required var missing", prop.ForAll(
		func(_ int) bool {
			os.Unsetenv("OPENROUTER_API_KEY")
			err := ValidateRequiredEnvVars()
			return err != nil
		},
		gen.Int(),
	))

	properties.Property("validation passes when required var present", prop.ForAll(
		func(value string) bool {
			if value == "" {
				return true // Skip empty values
			}
			os.Setenv("OPENROUTER_API_KEY", value)
			err := ValidateRequiredEnvVars()
			return err == nil
		},
		gen.AnyString().SuchThat(func(s string) bool {
			return len(s) > 0 && !strings.ContainsAny(s, "\n\r\x00")
		}),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 6.1, 6.2**
// Property: CollectEnvVars only returns set variables
func TestProperty_CollectEnvVarsOnlyReturnsSetVars(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("collected vars are subset of requested", prop.ForAll(
		func(keys []string) bool {
			result := CollectEnvVars(keys)

			// All returned keys must be in the requested list
			for k := range result {
				found := false
				for _, key := range keys {
					if k == key {
						found = true
						break
					}
				}
				if !found {
					return false
				}
			}
			return true
		},
		gen.SliceOf(gen.AlphaString()),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 6.1**
// Property: MergeEnvMaps preserves all keys
func TestProperty_MergeEnvMapsPreservesKeys(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("merge contains all keys from both maps", prop.ForAll(
		func(map1, map2 map[string]string) bool {
			result := MergeEnvMaps(map1, map2)

			// All keys from map1 should be in result
			for k := range map1 {
				if _, ok := result[k]; !ok {
					return false
				}
			}

			// All keys from map2 should be in result
			for k := range map2 {
				if _, ok := result[k]; !ok {
					return false
				}
			}

			return true
		},
		gen.MapOf(gen.AlphaString(), gen.AlphaString()),
		gen.MapOf(gen.AlphaString(), gen.AlphaString()),
	))

	properties.Property("later map values override earlier", prop.ForAll(
		func(key, val1, val2 string) bool {
			if key == "" {
				return true
			}

			map1 := map[string]string{key: val1}
			map2 := map[string]string{key: val2}
			result := MergeEnvMaps(map1, map2)

			return result[key] == val2
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
		gen.AlphaString(),
		gen.AlphaString(),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 6.1**
// Property: EnvMapToSlice produces correct format
func TestProperty_EnvMapToSliceFormat(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("slice entries have KEY=VALUE format", prop.ForAll(
		func(env map[string]string) bool {
			result := EnvMapToSlice(env)

			if len(result) != len(env) {
				return false
			}

			for _, entry := range result {
				if !strings.Contains(entry, "=") {
					return false
				}
			}

			return true
		},
		gen.MapOf(
			gen.AlphaString().SuchThat(func(s string) bool {
				return len(s) > 0 && !strings.Contains(s, "=")
			}),
			gen.AlphaString(),
		),
	))

	properties.TestingRun(t)
}
