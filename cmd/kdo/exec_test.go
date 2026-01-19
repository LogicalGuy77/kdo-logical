package main

import "testing"

func TestExecDefaultShell(t *testing.T) {
	cmd := execCommand(nil)
	if len(cmd) != 1 || cmd[0] != "/bin/bash" {
		t.Fatalf("expected default /bin/bash, got %v", cmd)
	}

	cmd = execCommand([]string{"echo", "hi"})
	if len(cmd) != 2 || cmd[0] != "echo" {
		t.Fatalf("expected provided command, got %v", cmd)
	}
}
