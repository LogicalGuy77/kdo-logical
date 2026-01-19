package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPCommandRegistration(t *testing.T) {
	// Verify mcpCmd is registered as a subcommand of rootCmd.
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "mcp" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("mcp command not registered in rootCmd")
	}
}

func TestMCPServeCommandRegistration(t *testing.T) {
	// Verify mcpServeCmd is registered as a subcommand of mcpCmd.
	found := false
	for _, cmd := range mcpCmd.Commands() {
		if cmd.Name() == "serve" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("serve command not registered in mcpCmd")
	}
}

func TestMCPCommandHasRequiredFields(t *testing.T) {
	if mcpCmd.Use != "mcp" {
		t.Errorf("expected Use to be 'mcp', got %q", mcpCmd.Use)
	}
	if mcpCmd.Short == "" {
		t.Error("mcpCmd.Short should not be empty")
	}
	if mcpCmd.Long == "" {
		t.Error("mcpCmd.Long should not be empty")
	}
}

func TestMCPServeCommandHasRequiredFields(t *testing.T) {
	if mcpServeCmd.Use != "serve" {
		t.Errorf("expected Use to be 'serve', got %q", mcpServeCmd.Use)
	}
	if mcpServeCmd.Short == "" {
		t.Error("mcpServeCmd.Short should not be empty")
	}
	if mcpServeCmd.Long == "" {
		t.Error("mcpServeCmd.Long should not be empty")
	}
	if mcpServeCmd.RunE == nil {
		t.Error("mcpServeCmd.RunE should not be nil")
	}
}

func TestMCPServeUsesVerboseFlag(t *testing.T) {
	// The verbose flag is a global persistent flag defined in root.go.
	// Verify it exists and can be looked up.
	flag := rootCmd.PersistentFlags().Lookup("verbose")
	if flag == nil {
		t.Fatal("verbose flag not found in rootCmd persistent flags")
	}
	if flag.Shorthand != "v" {
		t.Errorf("expected verbose shorthand to be 'v', got %q", flag.Shorthand)
	}
}

func TestShutdownTimeoutConstant(t *testing.T) {
	// Verify the shutdown timeout is set to 5 seconds as per requirements.
	if shutdownTimeout.Seconds() != 5 {
		t.Errorf("expected shutdown timeout to be 5 seconds, got %v", shutdownTimeout)
	}
}

func TestMCPServeHasWorktreeFlag(t *testing.T) {
	flag := mcpServeCmd.Flags().Lookup("worktree")
	if flag == nil {
		t.Fatal("worktree flag not found in mcpServeCmd flags")
	}
	if flag.DefValue != "" {
		t.Errorf("expected worktree default to be empty, got %q", flag.DefValue)
	}
}

func TestMCPServeHasSessionIDFlag(t *testing.T) {
	flag := mcpServeCmd.Flags().Lookup("session-id")
	if flag == nil {
		t.Fatal("session-id flag not found in mcpServeCmd flags")
	}
	if flag.DefValue != "" {
		t.Errorf("expected session-id default to be empty, got %q", flag.DefValue)
	}
}

func TestGetWorktreePathWithProvidedPath(t *testing.T) {
	// Test with a provided path
	provided := "/tmp/test-worktree"
	result, err := getWorktreePath(provided)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Result should be absolute
	if !filepath.IsAbs(result) {
		t.Errorf("expected absolute path, got %q", result)
	}
	// Result should contain the provided path
	if !strings.HasSuffix(result, "test-worktree") {
		t.Errorf("expected path to end with 'test-worktree', got %q", result)
	}
}

func TestGetWorktreePathWithEmptyPath(t *testing.T) {
	// Test with empty path (should use current directory)
	result, err := getWorktreePath("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Result should be absolute
	if !filepath.IsAbs(result) {
		t.Errorf("expected absolute path, got %q", result)
	}
	// Result should match current working directory
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get current directory: %v", err)
	}
	if result != cwd {
		t.Errorf("expected %q, got %q", cwd, result)
	}
}

func TestGetWorktreePathWithRelativePath(t *testing.T) {
	// Test with a relative path
	result, err := getWorktreePath("./relative/path")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Result should be absolute
	if !filepath.IsAbs(result) {
		t.Errorf("expected absolute path, got %q", result)
	}
}

func TestGetOrGenerateSessionIDWithProvidedID(t *testing.T) {
	// Test with a provided session ID
	provided := "my-custom-session-id"
	result := getOrGenerateSessionID(provided)
	if result != provided {
		t.Errorf("expected %q, got %q", provided, result)
	}
}

func TestGetOrGenerateSessionIDWithEmptyID(t *testing.T) {
	// Test with empty ID (should generate UUID)
	result := getOrGenerateSessionID("")
	if result == "" {
		t.Error("expected non-empty session ID")
	}
	// UUID v4 format: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	if len(result) != 36 {
		t.Errorf("expected UUID length 36, got %d", len(result))
	}
	// Check UUID format (contains 4 hyphens)
	if strings.Count(result, "-") != 4 {
		t.Errorf("expected 4 hyphens in UUID, got %d", strings.Count(result, "-"))
	}
}

func TestGetOrGenerateSessionIDGeneratesUniqueIDs(t *testing.T) {
	// Generate multiple IDs and verify they're unique
	ids := make(map[string]bool)
	for i := 0; i < 10; i++ {
		id := getOrGenerateSessionID("")
		if ids[id] {
			t.Errorf("duplicate session ID generated: %s", id)
		}
		ids[id] = true
	}
}
