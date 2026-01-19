package ui

import (
	"strings"
	"testing"
)

func TestTableRender(t *testing.T) {
	table := NewTable("Name", "Status")
	table.AddRow("kdo", "running")
	output := table.Render()
	if !strings.Contains(output, "Name") || !strings.Contains(output, "kdo") {
		t.Fatalf("expected table output to include headers and rows")
	}
}

func TestBadges(t *testing.T) {
	if !strings.Contains(RenderStatusBadge("running"), "RUNNING") {
		t.Fatalf("expected running badge")
	}
	if !strings.Contains(RenderModeBadge("dev"), "DEV") {
		t.Fatalf("expected dev mode badge")
	}
}
