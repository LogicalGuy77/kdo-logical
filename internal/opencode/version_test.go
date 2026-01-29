package opencode

import (
	"errors"
	"testing"
)

func TestParseVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		input      string
		wantMajor  int
		wantMinor  int
		wantPatch  int
		wantPrerel string
		wantErr    bool
	}{
		{
			name:      "simple version",
			input:     "1.0.0",
			wantMajor: 1, wantMinor: 0, wantPatch: 0,
		},
		{
			name:      "version with v prefix",
			input:     "v1.2.3",
			wantMajor: 1, wantMinor: 2, wantPatch: 3,
		},
		{
			name:      "version with alpha prerelease",
			input:     "1.0.0-alpha",
			wantMajor: 1, wantMinor: 0, wantPatch: 0,
			wantPrerel: "alpha",
		},
		{
			name:      "version with beta.1 prerelease",
			input:     "2.1.0-beta.1",
			wantMajor: 2, wantMinor: 1, wantPatch: 0,
			wantPrerel: "beta.1",
		},
		{
			name:      "version with rc prerelease and v prefix",
			input:     "v3.0.0-rc.2",
			wantMajor: 3, wantMinor: 0, wantPatch: 0,
			wantPrerel: "rc.2",
		},
		{
			name:      "large version numbers",
			input:     "100.200.300",
			wantMajor: 100, wantMinor: 200, wantPatch: 300,
		},
		{
			name:    "invalid - empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "invalid - missing patch",
			input:   "1.0",
			wantErr: true,
		},
		{
			name:    "invalid - non-numeric",
			input:   "a.b.c",
			wantErr: true,
		},
		{
			name:    "invalid - extra components",
			input:   "1.0.0.0",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseVersion(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseVersion(%q) expected error, got nil", tt.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("ParseVersion(%q) unexpected error: %v", tt.input, err)
			}

			if got.Major != tt.wantMajor {
				t.Errorf("Major = %d, want %d", got.Major, tt.wantMajor)
			}
			if got.Minor != tt.wantMinor {
				t.Errorf("Minor = %d, want %d", got.Minor, tt.wantMinor)
			}
			if got.Patch != tt.wantPatch {
				t.Errorf("Patch = %d, want %d", got.Patch, tt.wantPatch)
			}
			if got.Prerelease != tt.wantPrerel {
				t.Errorf("Prerelease = %q, want %q", got.Prerelease, tt.wantPrerel)
			}
		})
	}
}

func TestParseVersionError(t *testing.T) {
	t.Parallel()

	_, err := ParseVersion("invalid")
	if !errors.Is(err, ErrInvalidVersion) {
		t.Errorf("ParseVersion error = %v, want ErrInvalidVersion", err)
	}
}

func TestVersionString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		version Version
		want    string
	}{
		{Version{Major: 1, Minor: 0, Patch: 0}, "1.0.0"},
		{Version{Major: 2, Minor: 3, Patch: 4}, "2.3.4"},
		{Version{Major: 1, Minor: 0, Patch: 0, Prerelease: "alpha"}, "1.0.0-alpha"},
		{Version{Major: 1, Minor: 0, Patch: 0, Prerelease: "beta.1"}, "1.0.0-beta.1"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			got := tt.version.String()
			if got != tt.want {
				t.Errorf("Version.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVersionIsPrerelease(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		version Version
		want    bool
	}{
		{"release version", Version{Major: 1, Minor: 0, Patch: 0}, false},
		{"alpha prerelease", Version{Major: 1, Minor: 0, Patch: 0, Prerelease: "alpha"}, true},
		{"beta prerelease", Version{Major: 1, Minor: 0, Patch: 0, Prerelease: "beta.1"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.version.IsPrerelease()
			if got != tt.want {
				t.Errorf("IsPrerelease() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCompareVersions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a    string
		b    string
		want int
	}{
		// Equal versions
		{"equal simple", "1.0.0", "1.0.0", 0},
		{"equal with v prefix", "v1.0.0", "1.0.0", 0},
		{"equal prerelease", "1.0.0-alpha", "1.0.0-alpha", 0},

		// Major version differences
		{"major less", "1.0.0", "2.0.0", -1},
		{"major greater", "2.0.0", "1.0.0", 1},

		// Minor version differences
		{"minor less", "1.1.0", "1.2.0", -1},
		{"minor greater", "1.2.0", "1.1.0", 1},

		// Patch version differences
		{"patch less", "1.0.1", "1.0.2", -1},
		{"patch greater", "1.0.2", "1.0.1", 1},

		// Prerelease vs release
		{"prerelease less than release", "1.0.0-alpha", "1.0.0", -1},
		{"release greater than prerelease", "1.0.0", "1.0.0-alpha", 1},

		// Prerelease ordering
		{"alpha less than beta", "1.0.0-alpha", "1.0.0-beta", -1},
		{"beta greater than alpha", "1.0.0-beta", "1.0.0-alpha", 1},
		{"alpha.1 less than alpha.2", "1.0.0-alpha.1", "1.0.0-alpha.2", -1},
		{"rc less than release", "1.0.0-rc.1", "1.0.0", -1},

		// Numeric vs alphanumeric identifiers
		{"numeric less than alpha", "1.0.0-1", "1.0.0-alpha", -1},
		{"alpha greater than numeric", "1.0.0-alpha", "1.0.0-1", 1},

		// Complex prerelease comparisons
		{"alpha.1 less than alpha.beta", "1.0.0-alpha.1", "1.0.0-alpha.beta", -1},
		{"longer prerelease greater", "1.0.0-alpha.1", "1.0.0-alpha.1.1", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := CompareVersions(tt.a, tt.b)
			if err != nil {
				t.Fatalf("CompareVersions(%q, %q) error: %v", tt.a, tt.b, err)
			}

			if got != tt.want {
				t.Errorf("CompareVersions(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestCompareVersionsErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a    string
		b    string
	}{
		{"invalid first version", "invalid", "1.0.0"},
		{"invalid second version", "1.0.0", "invalid"},
		{"both invalid", "invalid", "also-invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := CompareVersions(tt.a, tt.b)
			if err == nil {
				t.Errorf("CompareVersions(%q, %q) expected error", tt.a, tt.b)
			}
		})
	}
}

func TestIsVersionAtLeast(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		current string
		minimum string
		want    bool
	}{
		{"equal versions", "1.0.0", "1.0.0", true},
		{"current greater", "2.0.0", "1.0.0", true},
		{"current less", "1.0.0", "2.0.0", false},
		{"prerelease meets release minimum", "1.0.0", "1.0.0-alpha", true},
		{"prerelease below release minimum", "1.0.0-alpha", "1.0.0", false},
		{"with v prefix", "v1.5.0", "1.0.0", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := IsVersionAtLeast(tt.current, tt.minimum)
			if err != nil {
				t.Fatalf("IsVersionAtLeast(%q, %q) error: %v", tt.current, tt.minimum, err)
			}

			if got != tt.want {
				t.Errorf("IsVersionAtLeast(%q, %q) = %v, want %v",
					tt.current, tt.minimum, got, tt.want)
			}
		})
	}
}

func TestIsVersionAtLeastErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		current string
		minimum string
	}{
		{"invalid current", "invalid", "1.0.0"},
		{"invalid minimum", "1.0.0", "invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := IsVersionAtLeast(tt.current, tt.minimum)
			if err == nil {
				t.Errorf("IsVersionAtLeast(%q, %q) expected error", tt.current, tt.minimum)
			}
		})
	}
}

func TestVersionCompare(t *testing.T) {
	t.Parallel()

	v1 := Version{Major: 1, Minor: 0, Patch: 0}
	v2 := Version{Major: 2, Minor: 0, Patch: 0}
	v1Copy := Version{Major: 1, Minor: 0, Patch: 0}

	if cmp := v1.Compare(v2); cmp != -1 {
		t.Errorf("v1.Compare(v2) = %d, want -1", cmp)
	}

	if cmp := v2.Compare(v1); cmp != 1 {
		t.Errorf("v2.Compare(v1) = %d, want 1", cmp)
	}

	if cmp := v1.Compare(v1Copy); cmp != 0 {
		t.Errorf("v1.Compare(v1Copy) = %d, want 0", cmp)
	}
}

func TestSemverOrdering(t *testing.T) {
	t.Parallel()

	// Test the semver ordering example from semver.org
	// 1.0.0-alpha < 1.0.0-alpha.1 < 1.0.0-alpha.beta < 1.0.0-beta
	// < 1.0.0-beta.2 < 1.0.0-beta.11 < 1.0.0-rc.1 < 1.0.0
	versions := []string{
		"1.0.0-alpha",
		"1.0.0-alpha.1",
		"1.0.0-alpha.beta",
		"1.0.0-beta",
		"1.0.0-beta.2",
		"1.0.0-beta.11",
		"1.0.0-rc.1",
		"1.0.0",
	}

	for i := 0; i < len(versions)-1; i++ {
		cmp, err := CompareVersions(versions[i], versions[i+1])
		if err != nil {
			t.Fatalf("CompareVersions(%q, %q) error: %v",
				versions[i], versions[i+1], err)
		}

		if cmp != -1 {
			t.Errorf("Expected %q < %q, got comparison result %d",
				versions[i], versions[i+1], cmp)
		}
	}
}
