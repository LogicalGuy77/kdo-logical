package config

import (
	"testing"

	"github.com/actualyze-ai/kdo/internal/usecases/ports"
	"github.com/spf13/viper"
)

func TestNewViperAdapter(t *testing.T) {
	adapter := NewViperAdapter()

	if adapter == nil {
		t.Fatal("NewViperAdapter() returned nil")
	}
}

func TestViperAdapter_ImplementsConfigProvider(t *testing.T) {
	var _ ports.ConfigProvider = (*ViperAdapter)(nil)
}

func TestViperAdapter_GetString(t *testing.T) {
	// Reset viper state for test isolation
	viper.Reset()

	adapter := NewViperAdapter()

	// Test unset key returns empty string
	result := adapter.GetString("test-unset-key")
	if result != "" {
		t.Errorf("GetString() for unset key = %q, want empty string", result)
	}

	// Test set key returns value
	viper.Set("test-string-key", "test-value")
	result = adapter.GetString("test-string-key")
	if result != "test-value" {
		t.Errorf("GetString() = %q, want %q", result, "test-value")
	}
}

func TestViperAdapter_GetInt(t *testing.T) {
	viper.Reset()

	adapter := NewViperAdapter()

	// Test unset key returns 0
	result := adapter.GetInt("test-unset-int")
	if result != 0 {
		t.Errorf("GetInt() for unset key = %d, want 0", result)
	}

	// Test set key returns value
	viper.Set("test-int-key", 42)
	result = adapter.GetInt("test-int-key")
	if result != 42 {
		t.Errorf("GetInt() = %d, want %d", result, 42)
	}
}

func TestViperAdapter_GetBool(t *testing.T) {
	viper.Reset()

	adapter := NewViperAdapter()

	// Test unset key returns false
	result := adapter.GetBool("test-unset-bool")
	if result {
		t.Error("GetBool() for unset key = true, want false")
	}

	// Test set key returns value
	viper.Set("test-bool-key", true)
	result = adapter.GetBool("test-bool-key")
	if !result {
		t.Error("GetBool() = false, want true")
	}
}

func TestViperAdapter_IsSet(t *testing.T) {
	viper.Reset()

	adapter := NewViperAdapter()

	// Test unset key returns false
	result := adapter.IsSet("test-unset-isset")
	if result {
		t.Error("IsSet() for unset key = true, want false")
	}

	// Test set key returns true
	viper.Set("test-isset-key", "any-value")
	result = adapter.IsSet("test-isset-key")
	if !result {
		t.Error("IsSet() for set key = false, want true")
	}

	// Test key set to zero value still returns true
	viper.Set("test-zero-value", "")
	result = adapter.IsSet("test-zero-value")
	if !result {
		t.Error("IsSet() for zero value key = false, want true")
	}
}
