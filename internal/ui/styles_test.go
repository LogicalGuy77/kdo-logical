package ui

import (
	"os"
	"testing"
)

func TestColorEnabledRespectsNoColor(t *testing.T) {
	old := os.Getenv("NO_COLOR")
	if err := os.Setenv("NO_COLOR", "1"); err != nil {
		t.Fatalf("failed to set NO_COLOR: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Setenv("NO_COLOR", old)
	})

	if ColorEnabled() {
		t.Fatalf("expected ColorEnabled to be false when NO_COLOR is set")
	}
}

func TestDisableColors(t *testing.T) {
	DisableColors()
	if ColorEnabled() {
		t.Fatalf("expected ColorEnabled to be false after DisableColors")
	}
}
