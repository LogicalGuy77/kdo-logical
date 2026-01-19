package opencode

import (
	"testing"
)

// mappingTestCase holds test data for GetMapping tests.
type mappingTestCase struct {
	name      string
	group     string
	cmdName   string
	wantFound bool
	wantCmd   string
	wantArgs  []string
}

func sdlcTestCases() []mappingTestCase {
	return []mappingTestCase{
		{"sdlc prfaq", "sdlc", "prfaq", true, "sdlc/prfaq", []string{"idea"}},
		{"sdlc concept", "sdlc", "concept", true, "sdlc/concept", []string{"idea"}},
		{"sdlc persona", "sdlc", "persona", true, "sdlc/persona", []string{"description"}},
		{"sdlc usecase", "sdlc", "usecase", true, "sdlc/usecase", []string{"description"}},
		{"sdlc hla", "sdlc", "hla", true, "sdlc/hla", nil},
		{"sdlc hld", "sdlc", "hld", true, "sdlc/hld", nil},
		{"sdlc lld", "sdlc", "lld", true, "sdlc/lld", nil},
		{"sdlc roadmap", "sdlc", "roadmap", true, "sdlc/roadmap", nil},
	}
}

func devTestCases() []mappingTestCase {
	return []mappingTestCase{
		{"dev tasks", "dev", "tasks", true, "dev/tasks", nil},
		{"dev implement", "dev", "implement", true, "dev/implement", []string{"task-id", "feature"}},
		{"dev implement-all", "dev", "implement-all", true, "dev/implement-all", []string{"feature"}},
		{"dev review", "dev", "review", true, "dev/review", nil},
		{"dev design", "dev", "design", true, "dev/design", []string{"topic"}},
		{"dev spec", "dev", "spec", true, "dev/spec", []string{"feature"}},
		{"dev feature", "dev", "feature", true, "dev/feature", []string{"name"}},
		{"dev status", "dev", "status", true, "dev/status", nil},
	}
}

func reportsAndErrorTestCases() []mappingTestCase {
	return []mappingTestCase{
		{"reports wbr", "reports", "wbr", true, "reports/wbr", nil},
		{"reports mbr", "reports", "mbr", true, "reports/mbr", nil},
		{"reports qbr", "reports", "qbr", true, "reports/qbr", nil},
		{"invalid group", "invalid", "prfaq", false, "", nil},
		{"invalid command", "sdlc", "invalid", false, "", nil},
		{"empty group", "", "prfaq", false, "", nil},
		{"empty command", "sdlc", "", false, "", nil},
	}
}

func allMappingTestCases() []mappingTestCase {
	var cases []mappingTestCase
	cases = append(cases, sdlcTestCases()...)
	cases = append(cases, devTestCases()...)
	cases = append(cases, reportsAndErrorTestCases()...)
	return cases
}

func TestGetMapping(t *testing.T) {
	t.Parallel()

	for _, tt := range allMappingTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			verifyGetMapping(t, tt)
		})
	}
}

func verifyGetMapping(t *testing.T, tt mappingTestCase) {
	t.Helper()

	mapping, found := GetMapping(tt.group, tt.cmdName)

	if found != tt.wantFound {
		t.Errorf("GetMapping(%q, %q) found = %v, want %v", tt.group, tt.cmdName, found, tt.wantFound)
		return
	}

	if !tt.wantFound {
		return
	}

	if mapping.SlashCmd != tt.wantCmd {
		t.Errorf("GetMapping(%q, %q).SlashCmd = %q, want %q", tt.group, tt.cmdName, mapping.SlashCmd, tt.wantCmd)
	}

	if !equalStringSlices(mapping.Args, tt.wantArgs) {
		t.Errorf("GetMapping(%q, %q).Args = %v, want %v", tt.group, tt.cmdName, mapping.Args, tt.wantArgs)
	}
}

func TestListMappings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		group     string
		wantCount int
	}{
		{"sdlc group", "sdlc", 8},
		{"dev group", "dev", 8},
		{"reports group", "reports", 3},
		{"invalid group", "invalid", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			verifyListMappings(t, tt.group, tt.wantCount)
		})
	}
}

func verifyListMappings(t *testing.T, group string, wantCount int) {
	t.Helper()

	mappings := ListMappings(group)

	if wantCount == 0 {
		if mappings != nil {
			t.Errorf("ListMappings(%q) = %v, want nil", group, mappings)
		}
		return
	}

	if len(mappings) != wantCount {
		t.Errorf("ListMappings(%q) returned %d mappings, want %d", group, len(mappings), wantCount)
	}

	for _, m := range mappings {
		if m.Group != group {
			t.Errorf("ListMappings(%q) returned mapping with group %q", group, m.Group)
		}
	}
}

func TestListMappingsReturnsCopy(t *testing.T) {
	t.Parallel()

	mappings1 := ListMappings("sdlc")
	mappings2 := ListMappings("sdlc")

	if len(mappings1) > 0 {
		mappings1[0].Name = "modified"
	}

	if len(mappings2) > 0 && mappings2[0].Name == "modified" {
		t.Error("ListMappings should return a copy, not a reference")
	}
}

func TestAllGroups(t *testing.T) {
	t.Parallel()

	groups := AllGroups()
	expected := []string{"sdlc", "dev", "reports"}

	if !equalStringSlices(groups, expected) {
		t.Errorf("AllGroups() = %v, want %v", groups, expected)
	}
}

func TestAllMappings(t *testing.T) {
	t.Parallel()

	mappings := AllMappings()
	expectedCount := 8 + 8 + 3 // 8 SDLC + 8 dev + 3 reports = 19 total

	if len(mappings) != expectedCount {
		t.Errorf("AllMappings() returned %d mappings, want %d", len(mappings), expectedCount)
	}
}

func TestBuildCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		slashCmd string
		args     []string
		want     string
	}{
		{"no args", "sdlc/hla", nil, "sdlc/hla"},
		{"empty args", "sdlc/hla", []string{}, "sdlc/hla"},
		{"single arg", "sdlc/prfaq", []string{"my idea"}, "sdlc/prfaq my idea"},
		{"multiple args", "dev/implement", []string{"1.1", "user-auth"}, "dev/implement 1.1 user-auth"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			verifyBuildCommand(t, tt.slashCmd, tt.args, tt.want)
		})
	}
}

func verifyBuildCommand(t *testing.T, slashCmd string, args []string, want string) {
	t.Helper()

	mapping := CommandMapping{SlashCmd: slashCmd}
	got := BuildCommand(mapping, args)

	if got != want {
		t.Errorf("BuildCommand() = %q, want %q", got, want)
	}
}

func TestCommandMappingRequiredArgCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no args", nil, 0},
		{"empty args", []string{}, 0},
		{"one arg", []string{"idea"}, 1},
		{"two args", []string{"task-id", "feature"}, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			verifyRequiredArgCount(t, tt.args, tt.want)
		})
	}
}

func verifyRequiredArgCount(t *testing.T, args []string, want int) {
	t.Helper()

	mapping := CommandMapping{Args: args}
	got := mapping.RequiredArgCount()

	if got != want {
		t.Errorf("RequiredArgCount() = %d, want %d", got, want)
	}
}

func TestCommandMappingHasArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"no args", nil, false},
		{"empty args", []string{}, false},
		{"has args", []string{"idea"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			verifyHasArgs(t, tt.args, tt.want)
		})
	}
}

func verifyHasArgs(t *testing.T, args []string, want bool) {
	t.Helper()

	mapping := CommandMapping{Args: args}
	got := mapping.HasArgs()

	if got != want {
		t.Errorf("HasArgs() = %v, want %v", got, want)
	}
}

// equalStringSlices compares two string slices for equality.
func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
