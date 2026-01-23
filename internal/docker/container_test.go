package docker

import "testing"

func assertEnvVar(t *testing.T, result map[string]string, key, want string) {
	t.Helper()
	if want != "" {
		if result[key] != want {
			t.Errorf("%s = %q, want %q", key, result[key], want)
		}
	} else if _, ok := result[key]; ok {
		t.Errorf("%s should not be set", key)
	}
}

func TestBuildEnvVarsWithUserInfo(t *testing.T) {
	tests := []struct {
		name     string
		cfg      ContainerConfig
		wantUser string
		wantUID  string
		wantGID  string
	}{
		{"all fields set", ContainerConfig{User: "testuser", UID: 1000, GID: 1000}, "testuser", "1000", "1000"},
		{"only uid and gid", ContainerConfig{UID: 501, GID: 20}, "", "501", "20"},
		{"zero uid not added", ContainerConfig{User: "root", UID: 0, GID: 0}, "root", "", ""},
		{"preserves env vars", ContainerConfig{EnvVars: map[string]string{"FOO": "bar"}, UID: 1000, GID: 1000}, "", "1000", "1000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildEnvVarsWithUserInfo(tt.cfg)
			assertEnvVar(t, result, "KDO_USER", tt.wantUser)
			assertEnvVar(t, result, "KDO_UID", tt.wantUID)
			assertEnvVar(t, result, "KDO_GID", tt.wantGID)
		})
	}
}

func TestBuildEnvVarsPreservesExisting(t *testing.T) {
	cfg := ContainerConfig{
		EnvVars: map[string]string{"FOO": "bar", "BAZ": "qux"},
		UID:     1000,
		GID:     1000,
	}
	result := buildEnvVarsWithUserInfo(cfg)

	for k, v := range cfg.EnvVars {
		if result[k] != v {
			t.Errorf("existing env var %s = %q, want %q", k, result[k], v)
		}
	}
}
