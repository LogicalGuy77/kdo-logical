package opencode

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotenvIfExists_NoFile(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	err := LoadDotenvIfExists(tmpDir)
	if err != nil {
		t.Errorf("LoadDotenvIfExists() error = %v, want nil", err)
	}
}

func TestLoadDotenvIfExists_WithFile(t *testing.T) {
	// Cannot use t.Parallel() with environment modifications
	tmpDir := t.TempDir()

	// Create a .env file
	envContent := "TEST_VAR_DOTENV=test_value\n"
	envPath := filepath.Join(tmpDir, ".env")
	if err := os.WriteFile(envPath, []byte(envContent), 0o644); err != nil {
		t.Fatalf("Failed to create .env file: %v", err)
	}

	// Clear the variable first
	_ = os.Unsetenv("TEST_VAR_DOTENV")

	err := LoadDotenvIfExists(tmpDir)
	if err != nil {
		t.Fatalf("LoadDotenvIfExists() error = %v", err)
	}

	// Verify the variable was loaded
	value := os.Getenv("TEST_VAR_DOTENV")
	if value != "test_value" {
		t.Errorf("TEST_VAR_DOTENV = %s, want test_value", value)
	}

	// Clean up
	_ = os.Unsetenv("TEST_VAR_DOTENV")
}

func TestValidateRequiredEnvVars_Missing(t *testing.T) {
	// Cannot use t.Parallel() with environment modifications
	_ = os.Unsetenv("OPENROUTER_API_KEY")

	err := ValidateRequiredEnvVars()
	if err == nil {
		t.Error("ValidateRequiredEnvVars() error = nil, want error")
	}
}

func TestValidateRequiredEnvVars_Present(t *testing.T) {
	// Cannot use t.Parallel() with environment modifications
	t.Setenv("OPENROUTER_API_KEY", "test-key")

	err := ValidateRequiredEnvVars()
	if err != nil {
		t.Errorf("ValidateRequiredEnvVars() error = %v, want nil", err)
	}
}

func TestBuildOpenCodeEnv(t *testing.T) {
	t.Parallel()

	env := BuildOpenCodeEnv("/home/user/.kdo")

	// Should contain OPENCODE_CONFIG_DIR
	found := false
	for _, e := range env {
		if e == "OPENCODE_CONFIG_DIR=/home/user/.kdo" {
			found = true
			break
		}
	}

	if !found {
		t.Error("BuildOpenCodeEnv() missing OPENCODE_CONFIG_DIR")
	}
}

func TestGetEnvWithDefault(t *testing.T) {
	// Cannot use t.Parallel() with t.Setenv()
	t.Setenv("TEST_ENV_SET", "actual")

	// Test with env set
	result := GetEnvWithDefault("TEST_ENV_SET", "default")
	if result != "actual" {
		t.Errorf("GetEnvWithDefault() = %s, want actual", result)
	}

	// Test with env not set
	result = GetEnvWithDefault("TEST_ENV_NOT_SET_12345", "default")
	if result != "default" {
		t.Errorf("GetEnvWithDefault() = %s, want default", result)
	}
}

func TestIsEnvSet(t *testing.T) {
	// Cannot use t.Parallel() with environment modifications
	t.Setenv("TEST_IS_SET", "value")
	_ = os.Unsetenv("TEST_NOT_SET")

	if !IsEnvSet("TEST_IS_SET") {
		t.Error("IsEnvSet() = false for set variable")
	}

	if IsEnvSet("TEST_NOT_SET") {
		t.Error("IsEnvSet() = true for unset variable")
	}
}

func TestGetRequiredEnv(t *testing.T) {
	// Cannot use t.Parallel() with environment modifications
	t.Setenv("TEST_REQUIRED", "value")

	value, err := GetRequiredEnv("TEST_REQUIRED")
	if err != nil {
		t.Errorf("GetRequiredEnv() error = %v", err)
	}
	if value != "value" {
		t.Errorf("GetRequiredEnv() = %s, want value", value)
	}

	_ = os.Unsetenv("TEST_REQUIRED_MISSING")
	_, err = GetRequiredEnv("TEST_REQUIRED_MISSING")
	if err == nil {
		t.Error("GetRequiredEnv() error = nil for missing var")
	}
}

func TestCollectEnvVars(t *testing.T) {
	// Cannot use t.Parallel() with environment modifications
	t.Setenv("COLLECT_A", "value_a")
	t.Setenv("COLLECT_B", "value_b")
	_ = os.Unsetenv("COLLECT_C")

	result := CollectEnvVars([]string{"COLLECT_A", "COLLECT_B", "COLLECT_C"})

	if result["COLLECT_A"] != "value_a" {
		t.Errorf("COLLECT_A = %s, want value_a", result["COLLECT_A"])
	}
	if result["COLLECT_B"] != "value_b" {
		t.Errorf("COLLECT_B = %s, want value_b", result["COLLECT_B"])
	}
	if _, ok := result["COLLECT_C"]; ok {
		t.Error("COLLECT_C should not be in result")
	}
}

func TestMergeEnvMaps(t *testing.T) {
	t.Parallel()

	map1 := map[string]string{"A": "1", "B": "2"}
	map2 := map[string]string{"B": "3", "C": "4"}

	result := MergeEnvMaps(map1, map2)

	if result["A"] != "1" {
		t.Errorf("A = %s, want 1", result["A"])
	}
	if result["B"] != "3" {
		t.Errorf("B = %s, want 3 (overridden)", result["B"])
	}
	if result["C"] != "4" {
		t.Errorf("C = %s, want 4", result["C"])
	}
}

func TestEnvMapToSlice(t *testing.T) {
	t.Parallel()

	env := map[string]string{"KEY1": "value1", "KEY2": "value2"}
	result := EnvMapToSlice(env)

	if len(result) != 2 {
		t.Errorf("len(result) = %d, want 2", len(result))
	}

	// Check that both entries are present (order may vary)
	found := make(map[string]bool)
	for _, e := range result {
		found[e] = true
	}

	if !found["KEY1=value1"] {
		t.Error("Missing KEY1=value1")
	}
	if !found["KEY2=value2"] {
		t.Error("Missing KEY2=value2")
	}
}
