package test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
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

// TestDependencyRuleEntities verifies that the entities layer has no forbidden imports.
// Feature: clean-12factor-refactor, Property 2: Dependency Rule Enforcement
// Validates: Requirements 1.1, 11.1
//
// The entities layer MUST NOT import from:
// - usecases (application logic layer)
// - adapters (infrastructure layer)
// - cmd/kdo (frameworks layer)
func TestDependencyRuleEntities(t *testing.T) {
	repoRoot := findRepoRoot(t)
	entitiesDir := filepath.Join(repoRoot, "internal", "entities")

	forbiddenPatterns := []string{
		"github.com/actualyze-ai/kdo/internal/usecases",
		"github.com/actualyze-ai/kdo/internal/adapters",
		"github.com/actualyze-ai/kdo/cmd",
	}

	imports := getPackageImports(t, entitiesDir)
	for _, imp := range imports {
		for _, forbidden := range forbiddenPatterns {
			if strings.HasPrefix(imp, forbidden) {
				t.Errorf("entities layer imports forbidden package: %s", imp)
			}
		}
	}
}

// TestDependencyRuleUseCases verifies that the usecases layer has no forbidden imports.
// Feature: clean-12factor-refactor, Property 2: Dependency Rule Enforcement
// Validates: Requirements 2.8, 11.2
//
// The usecases layer MUST NOT import from:
// - adapters (infrastructure layer)
// - cmd/kdo (frameworks layer)
func TestDependencyRuleUseCases(t *testing.T) {
	repoRoot := findRepoRoot(t)
	usecasesDir := filepath.Join(repoRoot, "internal", "usecases")

	forbiddenPatterns := []string{
		"github.com/actualyze-ai/kdo/internal/adapters",
		"github.com/actualyze-ai/kdo/cmd",
	}

	imports := getPackageImports(t, usecasesDir)
	for _, imp := range imports {
		for _, forbidden := range forbiddenPatterns {
			if strings.HasPrefix(imp, forbidden) {
				t.Errorf("usecases layer imports forbidden package: %s", imp)
			}
		}
	}
}

// TestDependencyRuleAdaptersOnlyImportsPorts verifies that adapters only import ports from usecases.
// Feature: clean-12factor-refactor, Property 2: Dependency Rule Enforcement
// Validates: Requirements 11.1, 11.2, 11.3
//
// The adapters layer:
// - MUST only import ports from usecases layer (internal/usecases/ports)
// - MUST NOT import use case implementations (internal/usecases/container, etc.)
// - MUST NOT import from other adapter subdirectories (cross-adapter imports)
func TestDependencyRuleAdaptersOnlyImportsPorts(t *testing.T) {
	repoRoot := findRepoRoot(t)
	adaptersDir := filepath.Join(repoRoot, "internal", "adapters")

	// Allowed usecases import: only ports
	allowedUsecasesImport := "github.com/actualyze-ai/kdo/internal/usecases/ports"

	// Forbidden: any usecases import that is NOT ports
	forbiddenUsecasesPatterns := []string{
		"github.com/actualyze-ai/kdo/internal/usecases/container",
		"github.com/actualyze-ai/kdo/internal/usecases/lesson",
		"github.com/actualyze-ai/kdo/internal/usecases/session",
		"github.com/actualyze-ai/kdo/internal/usecases/mcp",
	}

	// Forbidden: cmd layer
	forbiddenCmdPattern := "github.com/actualyze-ai/kdo/cmd"

	imports := getPackageImports(t, adaptersDir)
	for _, imp := range imports {
		// Check for forbidden usecases imports (non-ports)
		for _, forbidden := range forbiddenUsecasesPatterns {
			if strings.HasPrefix(imp, forbidden) {
				t.Errorf("adapters layer imports use case implementation (not ports): %s", imp)
			}
		}

		// Check for forbidden cmd imports
		if strings.HasPrefix(imp, forbiddenCmdPattern) {
			t.Errorf("adapters layer imports forbidden cmd package: %s", imp)
		}

		// Verify usecases imports are only ports
		if strings.HasPrefix(imp, "github.com/actualyze-ai/kdo/internal/usecases") {
			if imp != allowedUsecasesImport && !strings.HasPrefix(imp, allowedUsecasesImport+"/") {
				t.Errorf("adapters layer imports non-ports usecases package: %s (only %s is allowed)", imp, allowedUsecasesImport)
			}
		}
	}
}

// TestDependencyRuleAdaptersNoCrossImports verifies adapters don't import from other adapters.
// Feature: clean-12factor-refactor, Property 2: Dependency Rule Enforcement
// Validates: Requirements 11.3
//
// Each adapter subdirectory MUST NOT import from other adapter subdirectories.
// For example, adapters/docker MUST NOT import from adapters/config.
func TestDependencyRuleAdaptersNoCrossImports(t *testing.T) {
	repoRoot := findRepoRoot(t)
	adaptersDir := filepath.Join(repoRoot, "internal", "adapters")

	adapterSubdirs := []string{"cli", "config", "docker", "storage"}

	for _, subdir := range adapterSubdirs {
		subdirPath := filepath.Join(adaptersDir, subdir)
		if _, err := os.Stat(subdirPath); os.IsNotExist(err) {
			continue // Skip if subdirectory doesn't exist
		}

		imports := getPackageImports(t, subdirPath)
		for _, imp := range imports {
			// Check if this import is from another adapter subdirectory
			for _, otherSubdir := range adapterSubdirs {
				if otherSubdir == subdir {
					continue // Skip self
				}

				forbiddenPattern := "github.com/actualyze-ai/kdo/internal/adapters/" + otherSubdir
				if strings.HasPrefix(imp, forbiddenPattern) {
					t.Errorf("adapters/%s imports from adapters/%s: %s (cross-adapter imports forbidden)",
						subdir, otherSubdir, imp)
				}
			}
		}
	}
}

// getPackageImports returns all imports from Go files in the given directory (recursively).
// It parses Go source files and extracts import paths.
func getPackageImports(t *testing.T, dir string) []string {
	t.Helper()

	var imports []string
	seen := make(map[string]bool)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip non-Go files and test files
		if info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}

		// Skip test files for import analysis (they may have test-only imports)
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}

		fileImports, err := parseFileImports(path)
		if err != nil {
			t.Logf("warning: failed to parse %s: %v", path, err)
			return nil
		}

		for _, imp := range fileImports {
			if !seen[imp] {
				seen[imp] = true
				imports = append(imports, imp)
			}
		}

		return nil
	})

	if err != nil {
		t.Fatalf("failed to walk directory %s: %v", dir, err)
	}

	return imports
}

// parseFileImports parses a Go file and returns its import paths.
func parseFileImports(path string) ([]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}

	var imports []string
	for _, imp := range file.Imports {
		// Remove quotes from import path
		importPath := strings.Trim(imp.Path.Value, `"`)
		imports = append(imports, importPath)
	}

	return imports, nil
}
