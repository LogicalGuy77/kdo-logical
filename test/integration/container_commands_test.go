//go:build integration

package integration

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/rogpeppe/go-internal/testscript"
)

// Default timeout for each opencode command (10 minutes).
// Some commands spawn subagents that require additional time.
const defaultCommandTimeout = 10 * time.Minute

func TestContainerCommands(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}
	if os.Getenv("OPENROUTER_API_KEY") == "" {
		t.Skip("OPENROUTER_API_KEY not set")
	}

	repoRoot := findRepoRoot(t)
	ensureProductionImage(t, repoRoot)

	testscript.Run(t, testscript.Params{
		Dir:                 filepath.Join(repoRoot, "test", "integration", "testdata"),
		RequireExplicitExec: true,
		Setup: func(env *testscript.Env) error {
			env.Setenv("OPENROUTER_API_KEY", os.Getenv("OPENROUTER_API_KEY"))
			env.Setenv("GITHUB_TOKEN", os.Getenv("GITHUB_TOKEN"))
			env.Setenv("TAVILY_API_KEY", os.Getenv("TAVILY_API_KEY"))
			return nil
		},
		Cmds: map[string]func(ts *testscript.TestScript, neg bool, args []string){
			"opencode": cmdOpenCode,
			"timeout":  cmdTimeout,
		},
		Deadline: time.Now().Add(30 * time.Minute),
	})
}

func cmdOpenCode(ts *testscript.TestScript, neg bool, args []string) {
	if len(args) < 1 {
		ts.Fatalf("usage: opencode <subcommand> [args...]")
	}

	repoRoot := ts.Getenv("TESTSCRIPT_ROOT")
	if repoRoot == "" {
		repoRoot = findRepoRootFromWd()
	}
	imageTag := getImageTagFromRoot(repoRoot)

	timeout := defaultCommandTimeout
	if customTimeout := ts.Getenv("TESTSCRIPT_TIMEOUT"); customTimeout != "" {
		if d, err := time.ParseDuration(customTimeout); err == nil {
			timeout = d
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	dockerArgs := []string{
		"run", "--rm",
		"-e", "OPENROUTER_API_KEY",
		"-e", "GITHUB_TOKEN",
		"-e", "TAVILY_API_KEY",
		"-v", repoRoot + ":/workspace",
		"-w", "/workspace",
		"ghcr.io/actualyze-ai/kdo:" + imageTag,
		"opencode",
	}
	dockerArgs = append(dockerArgs, args...)

	cmd := exec.CommandContext(ctx, "docker", dockerArgs...)
	cmd.Dir = ts.Getenv("WORK")
	cmd.Env = append(os.Environ(),
		"OPENROUTER_API_KEY="+ts.Getenv("OPENROUTER_API_KEY"),
		"GITHUB_TOKEN="+ts.Getenv("GITHUB_TOKEN"),
		"TAVILY_API_KEY="+ts.Getenv("TAVILY_API_KEY"),
	)

	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		ts.Logf("output before timeout: %s", out)
		ts.Fatalf("opencode command timed out after %v", timeout)
	}
	if err != nil {
		if neg {
			return
		}
		ts.Logf("output: %s", out)
		ts.Fatalf("opencode failed: %v", err)
	}
	if neg {
		ts.Fatalf("opencode succeeded unexpectedly")
	}
	ts.Logf("%s", out)
	ts.Stdout().Write(out)
}

func cmdTimeout(ts *testscript.TestScript, neg bool, args []string) {
	if len(args) != 1 {
		ts.Fatalf("usage: timeout <duration>")
	}
	d, err := time.ParseDuration(args[0])
	if err != nil {
		ts.Fatalf("invalid duration: %v", err)
	}
	ts.Setenv("TESTSCRIPT_TIMEOUT", d.String())
}

func ensureProductionImage(t *testing.T, repoRoot string) {
	t.Helper()

	cmd := exec.Command("mage", "docker:buildProd")
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build production image: %v\n%s", err, out)
	}
}

func findRepoRootFromWd() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func getImageTagFromRoot(repoRoot string) string {
	if tag := os.Getenv("TAG"); tag != "" {
		return tag
	}
	cmd := exec.Command("git", "describe", "--tags", "--always")
	cmd.Dir = repoRoot
	out, err := cmd.Output()
	if err != nil {
		return "dev"
	}
	return string(out[:len(out)-1])
}
