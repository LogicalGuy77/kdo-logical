package config

import (
	"os"
	"testing"
)

func TestGetEnvWithDefault_ReturnsEnvValue(t *testing.T) {
	key := "TEST_GET_ENV_WITH_DEFAULT_SET"
	t.Setenv(key, "custom_value")

	got := GetEnvWithDefault(key, "default")
	if got != "custom_value" {
		t.Errorf("GetEnvWithDefault() = %q, want %q", got, "custom_value")
	}
}

func TestGetEnvWithDefault_ReturnsDefault(t *testing.T) {
	key := "TEST_GET_ENV_WITH_DEFAULT_UNSET"
	// Ensure the variable is not set
	_ = os.Unsetenv(key)

	got := GetEnvWithDefault(key, "default_value")
	if got != "default_value" {
		t.Errorf("GetEnvWithDefault() = %q, want %q", got, "default_value")
	}
}

func TestGetEnvWithDefault_ReturnsDefaultWhenEmpty(t *testing.T) {
	key := "TEST_GET_ENV_WITH_DEFAULT_EMPTY"
	t.Setenv(key, "")

	got := GetEnvWithDefault(key, "default_value")
	if got != "default_value" {
		t.Errorf("GetEnvWithDefault() = %q, want %q", got, "default_value")
	}
}

func TestRequireEnv_ReturnsValue(t *testing.T) {
	key := "TEST_REQUIRE_ENV_SET"
	t.Setenv(key, "required_value")

	got, err := RequireEnv(key)
	if err != nil {
		t.Errorf("RequireEnv() unexpected error: %v", err)
	}
	if got != "required_value" {
		t.Errorf("RequireEnv() = %q, want %q", got, "required_value")
	}
}

func TestRequireEnv_ReturnsErrorWhenNotSet(t *testing.T) {
	key := "TEST_REQUIRE_ENV_UNSET"
	_ = os.Unsetenv(key)

	_, err := RequireEnv(key)
	if err == nil {
		t.Error("RequireEnv() expected error, got nil")
	}

	envErr, ok := err.(*EnvError)
	if !ok {
		t.Errorf("RequireEnv() error type = %T, want *EnvError", err)
	}
	if envErr != nil && envErr.Variable != key {
		t.Errorf("EnvError.Variable = %q, want %q", envErr.Variable, key)
	}
}

func TestRequireEnv_ReturnsErrorWhenEmpty(t *testing.T) {
	key := "TEST_REQUIRE_ENV_EMPTY"
	t.Setenv(key, "")

	_, err := RequireEnv(key)
	if err == nil {
		t.Error("RequireEnv() expected error, got nil")
	}

	envErr, ok := err.(*EnvError)
	if !ok {
		t.Errorf("RequireEnv() error type = %T, want *EnvError", err)
	}
	if envErr != nil && envErr.Variable != key {
		t.Errorf("EnvError.Variable = %q, want %q", envErr.Variable, key)
	}
}

func TestMustEnv_ReturnsValue(t *testing.T) {
	key := "TEST_MUST_ENV_SET"
	t.Setenv(key, "must_value")

	got := MustEnv(key)
	if got != "must_value" {
		t.Errorf("MustEnv() = %q, want %q", got, "must_value")
	}
}

func TestMustEnv_PanicsWhenNotSet(t *testing.T) {
	key := "TEST_MUST_ENV_UNSET_PANIC"
	_ = os.Unsetenv(key)

	defer func() {
		if r := recover(); r == nil {
			t.Error("MustEnv() expected panic, got none")
		}
	}()

	_ = MustEnv(key)
}

func TestIsEnvSet_TrueWhenSetWithValue(t *testing.T) {
	key := "TEST_IS_ENV_SET_VALUE"
	t.Setenv(key, "some_value")

	if !IsEnvSet(key) {
		t.Error("IsEnvSet() = false, want true")
	}
}

func TestIsEnvSet_TrueWhenSetToEmpty(t *testing.T) {
	key := "TEST_IS_ENV_SET_EMPTY"
	t.Setenv(key, "")

	if !IsEnvSet(key) {
		t.Error("IsEnvSet() = false, want true")
	}
}

func TestIsEnvSet_FalseWhenNotSet(t *testing.T) {
	key := "TEST_IS_ENV_NOT_SET"
	_ = os.Unsetenv(key)

	if IsEnvSet(key) {
		t.Error("IsEnvSet() = true, want false")
	}
}

func TestGetEnvOrEmpty_ReturnsValue(t *testing.T) {
	key := "TEST_GET_ENV_OR_EMPTY_SET"
	t.Setenv(key, "value")

	got := GetEnvOrEmpty(key)
	if got != "value" {
		t.Errorf("GetEnvOrEmpty() = %q, want %q", got, "value")
	}
}

func TestGetEnvOrEmpty_ReturnsEmptyWhenNotSet(t *testing.T) {
	key := "TEST_GET_ENV_OR_EMPTY_UNSET"
	_ = os.Unsetenv(key)

	got := GetEnvOrEmpty(key)
	if got != "" {
		t.Errorf("GetEnvOrEmpty() = %q, want %q", got, "")
	}
}

func TestEnvError_ErrorMessage(t *testing.T) {
	t.Parallel()

	err := &EnvError{
		Variable: "MY_VAR",
		Message:  "is required but not set",
	}

	expected := "environment error: MY_VAR is required but not set"
	if err.Error() != expected {
		t.Errorf("EnvError.Error() = %q, want %q", err.Error(), expected)
	}
}

func TestRequireEnv_ErrorMessageFormat(t *testing.T) {
	key := "TEST_REQUIRE_ENV_ERROR_MSG"
	_ = os.Unsetenv(key)

	_, err := RequireEnv(key)
	if err == nil {
		t.Fatal("RequireEnv() expected error, got nil")
	}

	envErr, ok := err.(*EnvError)
	if !ok {
		t.Fatalf("error type = %T, want *EnvError", err)
	}

	if envErr.Variable != key {
		t.Errorf("EnvError.Variable = %q, want %q", envErr.Variable, key)
	}

	if envErr.Message != "is required but not set" {
		t.Errorf("EnvError.Message = %q, want %q", envErr.Message, "is required but not set")
	}
}
