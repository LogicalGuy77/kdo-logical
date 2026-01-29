//go:build property

package opencode

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Validates: Requirements 2.4**
// Property 12: Exit Code Propagation
// For any subprocess exit code in the range [0, 255], the parent process
// must exit with the same code.
func TestProperty_ExitCodePropagation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("ExitCodeError preserves exit code", prop.ForAll(
		func(code int) bool {
			// Normalize to valid exit code range
			normalizedCode := code % 256
			if normalizedCode < 0 {
				normalizedCode = -normalizedCode
			}

			err := &ExitCodeError{Code: normalizedCode}
			return err.ExitCode() == normalizedCode
		},
		gen.Int(),
	))

	properties.Property("GetExitCode returns correct code", prop.ForAll(
		func(code int) bool {
			normalizedCode := code % 256
			if normalizedCode < 0 {
				normalizedCode = -normalizedCode
			}

			err := &ExitCodeError{Code: normalizedCode}
			return GetExitCode(err) == normalizedCode
		},
		gen.Int(),
	))

	properties.Property("GetExitCode returns 0 for nil", prop.ForAll(
		func(_ int) bool {
			return GetExitCode(nil) == 0
		},
		gen.Int(),
	))

	properties.Property("GetExitCode returns 1 for non-exit errors", prop.ForAll(
		func(_ int) bool {
			return GetExitCode(ErrProcessFailed) == 1
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 7.1, 7.2**
// Property 14: Working Directory Configuration
// For any valid workspace path (or current directory if not specified),
// the subprocess must be started with that path as its working directory.
func TestProperty_WorkingDirectoryConfiguration(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	pm := &processManager{}

	properties.Property("explicit workdir is used", prop.ForAll(
		func(path string) bool {
			if path == "" {
				return true // Skip empty paths
			}

			result := pm.resolveWorkDir(path)
			return result == path
		},
		gen.AnyString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	properties.Property("empty workdir resolves to cwd or dot", prop.ForAll(
		func(_ int) bool {
			result := pm.resolveWorkDir("")
			return result != "" // Should never be empty
		},
		gen.Int(),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 2.1**
// Property: Environment variables are properly included
func TestProperty_EnvironmentConfiguration(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	pm := &processManager{}

	properties.Property("config dir added to environment", prop.ForAll(
		func(configDir string) bool {
			if configDir == "" {
				return true
			}

			opts := StartOptions{ConfigDir: configDir}
			env := pm.buildEnvironment(opts)

			expected := "OPENCODE_CONFIG_DIR=" + configDir
			for _, e := range env {
				if e == expected {
					return true
				}
			}
			return false
		},
		gen.AnyString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	properties.Property("custom env vars added to environment", prop.ForAll(
		func(key, value string) bool {
			if key == "" || value == "" {
				return true
			}

			opts := StartOptions{
				Environment: map[string]string{key: value},
			}
			env := pm.buildEnvironment(opts)

			expected := key + "=" + value
			for _, e := range env {
				if e == expected {
					return true
				}
			}
			return false
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	properties.TestingRun(t)
}

// **Validates: Requirements 2.1**
// Property: Start options validation
func TestProperty_StartOptionsValidation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	properties.Property("empty binary path fails validation", prop.ForAll(
		func(_ int) bool {
			opts := StartOptions{BinaryPath: ""}
			err := validateStartOptions(opts)
			return err != nil
		},
		gen.Int(),
	))

	properties.Property("non-empty binary path passes validation", prop.ForAll(
		func(path string) bool {
			if path == "" {
				return true
			}

			opts := StartOptions{BinaryPath: path}
			err := validateStartOptions(opts)
			return err == nil
		},
		gen.AnyString().SuchThat(func(s string) bool { return len(s) > 0 }),
	))

	properties.TestingRun(t)
}
