package test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRequiredDirectoriesExist(t *testing.T) {
	repoRoot := findRepoRoot(t)

	requiredDirs := []string{
		"cmd/kdo",
		"internal",
		"magefiles",
		"defaults",
		"defaults/agent",
		"defaults/command",
		"defaults/skill",
		"docker",
		"test",
		"test/integration",
		"test/fixtures",
		"test/components",
	}

	for _, dir := range requiredDirs {
		path := filepath.Join(repoRoot, dir)
		if info, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("required directory %q does not exist", dir)
		} else if err != nil {
			t.Errorf("error checking directory %q: %v", dir, err)
		} else if !info.IsDir() {
			t.Errorf("%q exists but is not a directory", dir)
		}
	}
}

func TestRequiredFilesExist(t *testing.T) {
	repoRoot := findRepoRoot(t)

	requiredFiles := []string{
		"go.mod",
		"go.sum",
		"magefiles/magefile.go",
		"docker/Dockerfile",
		".gitignore",
		".github/workflows/ci.yml",
	}

	for _, file := range requiredFiles {
		path := filepath.Join(repoRoot, file)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("required file %q does not exist", file)
		} else if err != nil {
			t.Errorf("error checking file %q: %v", file, err)
		}
	}
}

func TestGoModHasCorrectModule(t *testing.T) {
	repoRoot := findRepoRoot(t)

	content, err := os.ReadFile(filepath.Join(repoRoot, "go.mod"))
	if err != nil {
		t.Fatalf("failed to read go.mod: %v", err)
	}

	expectedModule := "module github.com/actualyze-ai/kdo"
	if !contains(string(content), expectedModule) {
		t.Errorf("go.mod does not contain expected module declaration %q", expectedModule)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || s != "" && containsAt(s, substr))
}

func containsAt(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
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
