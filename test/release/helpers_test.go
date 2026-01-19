//go:build integration

package release

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExtractTarGz tests tar.gz extraction functionality
func TestExtractTarGz(t *testing.T) {
	// This is a placeholder test to verify the helper compiles
	// Actual tests will be implemented in property test tasks
	t.Skip("Placeholder test - actual tests in property test tasks")
}

// TestExtractZip tests zip extraction functionality
func TestExtractZip(t *testing.T) {
	// This is a placeholder test to verify the helper compiles
	// Actual tests will be implemented in property test tasks
	t.Skip("Placeholder test - actual tests in property test tasks")
}

// TestComputeSHA256 tests SHA256 computation
func TestComputeSHA256(t *testing.T) {
	// Create a temporary file with known content
	tempDir := CreateTempDir(t)
	testFile := filepath.Join(tempDir, "test.txt")

	content := []byte("test content")
	if err := os.WriteFile(testFile, content, 0644); err != nil {
		t.Fatalf("writing test file: %v", err)
	}

	checksum, err := ComputeSHA256(t, testFile)
	if err != nil {
		t.Fatalf("computing checksum: %v", err)
	}

	// Verify checksum is a valid hex string of correct length (64 chars for SHA256)
	if len(checksum) != 64 {
		t.Errorf("expected checksum length 64, got %d", len(checksum))
	}

	// Known SHA256 of "test content"
	expected := "6ae8a75555209fd6c44157c0aed8016e763ff435a19cf186f76863140143ff72"
	if checksum != expected {
		t.Errorf("expected checksum %s, got %s", expected, checksum)
	}
}

// TestParseChecksums tests checksum file parsing
func TestParseChecksums(t *testing.T) {
	tempDir := CreateTempDir(t)
	checksumsFile := filepath.Join(tempDir, "checksums.txt")

	content := `abc123def456  file1.tar.gz
789ghi012jkl  file2.zip
mno345pqr678  file3.tar.gz
`
	if err := os.WriteFile(checksumsFile, []byte(content), 0644); err != nil {
		t.Fatalf("writing checksums file: %v", err)
	}

	checksums, err := ParseChecksums(t, checksumsFile)
	if err != nil {
		t.Fatalf("parsing checksums: %v", err)
	}

	expected := map[string]string{
		"file1.tar.gz": "abc123def456",
		"file2.zip":    "789ghi012jkl",
		"file3.tar.gz": "mno345pqr678",
	}

	if len(checksums) != len(expected) {
		t.Errorf("expected %d checksums, got %d", len(expected), len(checksums))
	}

	for filename, expectedChecksum := range expected {
		if checksums[filename] != expectedChecksum {
			t.Errorf("for file %s: expected checksum %s, got %s",
				filename, expectedChecksum, checksums[filename])
		}
	}
}

// TestCreateTempDir tests temporary directory creation
func TestCreateTempDir(t *testing.T) {
	dir := CreateTempDir(t)

	// Verify directory exists
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("temp dir does not exist: %v", err)
	}

	if !info.IsDir() {
		t.Errorf("expected directory, got file")
	}

	// Verify directory is writable
	testFile := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Errorf("temp dir is not writable: %v", err)
	}
}
