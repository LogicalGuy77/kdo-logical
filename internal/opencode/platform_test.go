package opencode

import (
	"runtime"
	"strings"
	"testing"
)

func TestDetectPlatform(t *testing.T) {
	t.Parallel()

	platform := DetectPlatform()

	if platform.OS != runtime.GOOS {
		t.Errorf("DetectPlatform().OS = %q, want %q", platform.OS, runtime.GOOS)
	}

	if platform.Arch != runtime.GOARCH {
		t.Errorf("DetectPlatform().Arch = %q, want %q", platform.Arch, runtime.GOARCH)
	}
}

func TestPlatformIsSupported(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		platform Platform
		want     bool
	}{
		{"darwin/amd64", Platform{OS: "darwin", Arch: "amd64"}, true},
		{"darwin/arm64", Platform{OS: "darwin", Arch: "arm64"}, true},
		{"linux/amd64", Platform{OS: "linux", Arch: "amd64"}, true},
		{"linux/arm64", Platform{OS: "linux", Arch: "arm64"}, true},
		{"windows/amd64", Platform{OS: "windows", Arch: "amd64"}, true},
		{"windows/arm64", Platform{OS: "windows", Arch: "arm64"}, false},
		{"freebsd/amd64", Platform{OS: "freebsd", Arch: "amd64"}, false},
		{"linux/386", Platform{OS: "linux", Arch: "386"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.platform.IsSupported()
			if got != tt.want {
				t.Errorf("Platform{%q, %q}.IsSupported() = %v, want %v",
					tt.platform.OS, tt.platform.Arch, got, tt.want)
			}
		})
	}
}

func TestPlatformString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		platform Platform
		want     string
	}{
		{Platform{OS: "darwin", Arch: "arm64"}, "darwin/arm64"},
		{Platform{OS: "linux", Arch: "amd64"}, "linux/amd64"},
		{Platform{OS: "windows", Arch: "amd64"}, "windows/amd64"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			got := tt.platform.String()
			if got != tt.want {
				t.Errorf("Platform.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPlatformAssetName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		platform Platform
		version  string
		want     string
	}{
		{
			name:     "darwin/arm64",
			platform: Platform{OS: "darwin", Arch: "arm64"},
			version:  "1.0.0",
			want:     "opencode_1.0.0_darwin_arm64",
		},
		{
			name:     "linux/amd64",
			platform: Platform{OS: "linux", Arch: "amd64"},
			version:  "2.1.0",
			want:     "opencode_2.1.0_linux_amd64",
		},
		{
			name:     "windows/amd64 with exe",
			platform: Platform{OS: "windows", Arch: "amd64"},
			version:  "1.5.0",
			want:     "opencode_1.5.0_windows_amd64.exe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.platform.AssetName(tt.version)
			if got != tt.want {
				t.Errorf("AssetName(%q) = %q, want %q", tt.version, got, tt.want)
			}
		})
	}
}

func TestPlatformBinaryPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		platform     Platform
		wantContains string
		wantSuffix   string
	}{
		{
			name:         "darwin path",
			platform:     Platform{OS: "darwin", Arch: "arm64"},
			wantContains: ".opencode",
			wantSuffix:   "bin/opencode",
		},
		{
			name:         "linux path",
			platform:     Platform{OS: "linux", Arch: "amd64"},
			wantContains: ".opencode",
			wantSuffix:   "bin/opencode",
		},
		{
			name:         "windows path with exe",
			platform:     Platform{OS: "windows", Arch: "amd64"},
			wantContains: "opencode",
			wantSuffix:   "opencode.exe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.platform.BinaryPath()

			// Skip error check for windows on non-windows systems
			if tt.platform.OS == "windows" && runtime.GOOS != "windows" {
				if err == nil {
					t.Log("Windows path test skipped on non-Windows system")
				}
				return
			}

			if err != nil {
				t.Fatalf("BinaryPath() error = %v", err)
			}

			if !strings.Contains(got, tt.wantContains) {
				t.Errorf("BinaryPath() = %q, want to contain %q", got, tt.wantContains)
			}

			if !strings.HasSuffix(got, tt.wantSuffix) {
				t.Errorf("BinaryPath() = %q, want suffix %q", got, tt.wantSuffix)
			}
		})
	}
}

func TestPlatformBinaryDir(t *testing.T) {
	t.Parallel()

	platform := DetectPlatform()
	dir, err := platform.BinaryDir()

	if err != nil {
		t.Fatalf("BinaryDir() error = %v", err)
	}

	if !strings.HasSuffix(dir, "bin") {
		t.Errorf("BinaryDir() = %q, want suffix 'bin'", dir)
	}
}

func TestPlatformConfigDir(t *testing.T) {
	t.Parallel()

	platform := DetectPlatform()
	dir, err := platform.ConfigDir()

	if err != nil {
		t.Fatalf("ConfigDir() error = %v", err)
	}

	if dir == "" {
		t.Error("ConfigDir() returned empty string")
	}
}

func TestSupportedPlatformsCount(t *testing.T) {
	t.Parallel()

	// Verify we have exactly 5 supported platforms as per requirements
	expectedCount := 5
	if len(SupportedPlatforms) != expectedCount {
		t.Errorf("SupportedPlatforms has %d entries, want %d",
			len(SupportedPlatforms), expectedCount)
	}
}

func TestSupportedPlatformsContents(t *testing.T) {
	t.Parallel()

	expected := map[string]bool{
		"darwin/amd64":  true,
		"darwin/arm64":  true,
		"linux/amd64":   true,
		"linux/arm64":   true,
		"windows/amd64": true,
	}

	for _, p := range SupportedPlatforms {
		key := p.String()
		if !expected[key] {
			t.Errorf("Unexpected platform in SupportedPlatforms: %s", key)
		}
		delete(expected, key)
	}

	for key := range expected {
		t.Errorf("Missing platform in SupportedPlatforms: %s", key)
	}
}
