package version

import "testing"

func TestVersionInfo(t *testing.T) {
	Version = "v1.2.3"
	Commit = "abc123"
	BuildDate = "2026-01-13T00:00:00Z"

	info := Get()
	if info.Version != Version || info.Commit != Commit || info.BuildDate != BuildDate {
		t.Fatalf("unexpected version info: %+v", info)
	}

	if info.Short() != Version {
		t.Fatalf("expected Short to return version")
	}

	out := info.String()
	if out == "" {
		t.Fatalf("expected String to return output")
	}
}

func TestGetVersion(t *testing.T) {
	Version = "v1.2.3"
	if got := GetVersion(); got != "v1.2.3" {
		t.Errorf("GetVersion() = %q, want %q", got, "v1.2.3")
	}
}

func TestGetCommit(t *testing.T) {
	Commit = "abc123"
	if got := GetCommit(); got != "abc123" {
		t.Errorf("GetCommit() = %q, want %q", got, "abc123")
	}
}

func TestGetBuildDate(t *testing.T) {
	BuildDate = "2026-01-13T00:00:00Z"
	if got := GetBuildDate(); got != "2026-01-13T00:00:00Z" {
		t.Errorf("GetBuildDate() = %q, want %q", got, "2026-01-13T00:00:00Z")
	}
}

func TestGetFullVersion(t *testing.T) {
	Version = "v1.2.3"
	Commit = "abc123"
	BuildDate = "2026-01-13T00:00:00Z"

	expected := "v1.2.3 (commit: abc123, built: 2026-01-13T00:00:00Z)"
	if got := GetFullVersion(); got != expected {
		t.Errorf("GetFullVersion() = %q, want %q", got, expected)
	}
}
