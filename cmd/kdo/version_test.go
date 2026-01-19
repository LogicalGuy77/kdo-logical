package main

import (
	"bytes"
	"testing"
)

func TestVersionNoNetworkWhenNoCheck(t *testing.T) {
	called := false
	versionCheckFn = func() (string, error) {
		called = true
		return "", nil
	}
	defer func() { versionCheckFn = checkLatestVersion }()

	prevShort := versionShort
	prevJSON := versionJSON
	prevCheck := versionCheck
	defer func() {
		versionShort = prevShort
		versionJSON = prevJSON
		versionCheck = prevCheck
	}()

	versionShort = false
	versionJSON = false
	versionCheck = false

	buf := &bytes.Buffer{}
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)

	if err := versionCmd.RunE(versionCmd, []string{}); err != nil {
		t.Fatalf("version command failed: %v", err)
	}
	if called {
		t.Fatalf("expected version check not to run when --check is false")
	}
}
