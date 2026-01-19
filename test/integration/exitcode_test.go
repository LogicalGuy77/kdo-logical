//go:build integration

package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExitCodes(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	repoRoot := findRepoRoot(t)
	binPath := filepath.Join(t.TempDir(), "kdo")

	build := exec.Command("go", "build", "-o", binPath, "./cmd/kdo")
	build.Dir = repoRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}

	cmd := exec.Command(binPath, "--help")
	if err := cmd.Run(); err != nil {
		t.Fatalf("expected exit 0, got %v", err)
	}

	cmd = exec.Command(binPath, "unknown")
	err := cmd.Run()
	if err == nil {
		t.Fatalf("expected error for unknown command")
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		if exitErr.ExitCode() != 2 {
			t.Fatalf("expected exit code 2, got %d", exitErr.ExitCode())
		}
	}

	cmd = exec.Command(binPath, "start")
	err = cmd.Run()
	if err == nil {
		t.Fatalf("expected error for missing api key")
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		if exitErr.ExitCode() != 1 {
			t.Fatalf("expected exit code 1, got %d", exitErr.ExitCode())
		}
	}
}
