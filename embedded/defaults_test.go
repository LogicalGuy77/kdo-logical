package embedded

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestListEmbeddedFiles_ReturnsFiles(t *testing.T) {
	files, err := ListEmbeddedFiles()
	if err != nil {
		t.Fatalf("ListEmbeddedFiles() error = %v", err)
	}

	if len(files) == 0 {
		t.Error("ListEmbeddedFiles() returned no files")
	}

	// Verify some expected files exist
	expectedFiles := []string{
		"defaults/opencode.json",
		"defaults/agents/implementer.md",
		"defaults/commands/dev/implement.md",
	}

	fileSet := make(map[string]bool)
	for _, f := range files {
		fileSet[f] = true
	}

	for _, expected := range expectedFiles {
		if !fileSet[expected] {
			t.Errorf("Expected file %q not found in embedded files", expected)
		}
	}
}

func TestExtractDefaults_CreatesFiles(t *testing.T) {
	tempDir := t.TempDir()

	err := ExtractDefaults(tempDir)
	if err != nil {
		t.Fatalf("ExtractDefaults() error = %v", err)
	}

	// Verify some expected files were created
	expectedPaths := []string{
		"opencode.json",
		"agents/implementer.md",
		"commands/dev/implement.md",
		"skills/prfaq/skill.md",
		"templates/prfaq.md",
	}

	for _, relPath := range expectedPaths {
		fullPath := filepath.Join(tempDir, relPath)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Errorf("Expected file %q was not created", relPath)
		}
	}
}

func TestExtractDefaults_PreservesContent(t *testing.T) {
	tempDir := t.TempDir()

	err := ExtractDefaults(tempDir)
	if err != nil {
		t.Fatalf("ExtractDefaults() error = %v", err)
	}

	// Read an embedded file directly
	embeddedContent, err := DefaultsFS.ReadFile("defaults/opencode.json")
	if err != nil {
		t.Fatalf("Reading embedded file: %v", err)
	}

	// Read the extracted file
	extractedPath := filepath.Join(tempDir, "opencode.json")
	extractedContent, err := os.ReadFile(extractedPath)
	if err != nil {
		t.Fatalf("Reading extracted file: %v", err)
	}

	if !bytes.Equal(embeddedContent, extractedContent) {
		t.Error("Extracted content does not match embedded content")
	}
}

func TestExtractDefaults_PreservesExistingFiles(t *testing.T) {
	tempDir := t.TempDir()

	// Create agents directory and a custom file
	agentsDir := filepath.Join(tempDir, "agents")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatalf("Creating agents dir: %v", err)
	}

	customFile := filepath.Join(agentsDir, "implementer.md")
	customContent := []byte("# My Custom Agent\nThis is my customization.")
	if err := os.WriteFile(customFile, customContent, 0o644); err != nil {
		t.Fatalf("Writing custom file: %v", err)
	}

	// Extract defaults - should NOT overwrite the custom file
	err := ExtractDefaults(tempDir)
	if err != nil {
		t.Fatalf("ExtractDefaults() error = %v", err)
	}

	// Verify custom content was preserved
	readContent, err := os.ReadFile(customFile)
	if err != nil {
		t.Fatalf("Reading file after extract: %v", err)
	}

	if !bytes.Equal(readContent, customContent) {
		t.Error("ExtractDefaults() overwrote existing file - user customization lost!")
	}
}

func TestExtractDefaults_RefusesSymlinks(t *testing.T) {
	tempDir := t.TempDir()

	// Create agents directory
	agentsDir := filepath.Join(tempDir, "agents")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatalf("Creating agents dir: %v", err)
	}

	// Create a symlink where a default file would be extracted
	symlinkPath := filepath.Join(agentsDir, "implementer.md")
	targetPath := filepath.Join(tempDir, "target.txt")

	// Create target file
	if err := os.WriteFile(targetPath, []byte("original"), 0o644); err != nil {
		t.Fatalf("Creating target file: %v", err)
	}

	// Create symlink
	if err := os.Symlink(targetPath, symlinkPath); err != nil {
		t.Skipf("Skipping symlink test - symlinks not supported: %v", err)
	}

	// Extract defaults - should fail on the symlink
	err := ExtractDefaults(tempDir)
	if err == nil {
		t.Error("ExtractDefaults() should have failed on symlink")
	}

	// Verify target file was NOT modified
	content, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("Reading target file: %v", err)
	}
	if string(content) != "original" {
		t.Error("Symlink target was modified - security vulnerability!")
	}
}

func TestExtractDefaults_CreatesNewFilesOnly(t *testing.T) {
	tempDir := t.TempDir()

	// First extraction
	err := ExtractDefaults(tempDir)
	if err != nil {
		t.Fatalf("First ExtractDefaults() error = %v", err)
	}

	// Modify an extracted file
	modifiedFile := filepath.Join(tempDir, "opencode.json")
	modifiedContent := []byte(`{"modified": true}`)
	if writeErr := os.WriteFile(modifiedFile, modifiedContent, 0o644); writeErr != nil {
		t.Fatalf("Modifying file: %v", writeErr)
	}

	// Second extraction - should NOT overwrite
	err = ExtractDefaults(tempDir)
	if err != nil {
		t.Fatalf("Second ExtractDefaults() error = %v", err)
	}

	// Verify modification was preserved
	readContent, readErr := os.ReadFile(modifiedFile)
	if readErr != nil {
		t.Fatalf("Reading file: %v", readErr)
	}

	if !bytes.Equal(readContent, modifiedContent) {
		t.Error("Second ExtractDefaults() overwrote modified file")
	}
}
