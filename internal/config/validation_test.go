package config

import "testing"

func TestValidateConfig(t *testing.T) {
	cases := []struct {
		key   string
		value string
		ok    bool
	}{
		{"default-mode", "dev", true},
		{"default-mode", "prod", true},
		{"default-mode", "bad", false},
		{"stop-timeout", "10", true},
		{"stop-timeout", "-1", false},
		{"image", "ghcr.io/actualyze-ai/kdo", true},
		{"image", "", false},
	}

	for _, tc := range cases {
		err := ValidateConfig(tc.key, tc.value)
		if tc.ok && err != nil {
			t.Fatalf("expected %s=%s to be valid, got %v", tc.key, tc.value, err)
		}
		if !tc.ok && err == nil {
			t.Fatalf("expected %s=%s to be invalid", tc.key, tc.value)
		}
	}
}

func TestIsSensitiveKey(t *testing.T) {
	if !IsSensitiveKey("api-key") {
		t.Fatalf("expected api-key to be sensitive")
	}
	if !IsSensitiveKey("github-token") {
		t.Fatalf("expected github-token to be sensitive")
	}
	if !IsSensitiveKey("tavily-api-key") {
		t.Fatalf("expected tavily-api-key to be sensitive")
	}
	if IsSensitiveKey("image") {
		t.Fatalf("expected image to be non-sensitive")
	}
}
