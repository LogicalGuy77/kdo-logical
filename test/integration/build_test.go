//go:build integration

package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMageBuild_ProducesBinary(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}
	repoRoot := findRepoRoot(t)

	cmd := exec.Command("mage", "build")
	cmd.Dir = repoRoot
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("mage build failed: %v\nOutput: %s", err, output)
	}

	binaryPath := filepath.Join(repoRoot, "bin", "kdo")
	if _, err := os.Stat(binaryPath); os.IsNotExist(err) {
		t.Errorf("expected binary at %s, but it does not exist", binaryPath)
	}
}

func TestMageClean_RemovesBinDirectory(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}
	repoRoot := findRepoRoot(t)

	exec.Command("mage", "build").Run()

	cmd := exec.Command("mage", "clean")
	cmd.Dir = repoRoot
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("mage clean failed: %v\nOutput: %s", err, output)
	}

	binDir := filepath.Join(repoRoot, "bin")
	if _, err := os.Stat(binDir); !os.IsNotExist(err) {
		t.Errorf("expected bin directory to be removed, but it still exists")
	}
}

func findRepoRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find repository root (no go.mod found)")
		}
		dir = parent
	}
}
