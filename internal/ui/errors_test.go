package ui

import (
	"strings"
	"testing"
)

func TestRenderErrorIncludesContent(t *testing.T) {
	out := RenderError("Oops", "Something failed", []string{"Try again", "Check Docker"})
	if !strings.Contains(out, "Oops") || !strings.Contains(out, "Something failed") {
		t.Fatalf("expected error output to contain title and message")
	}
	if !strings.Contains(out, "Try again") {
		t.Fatalf("expected error output to contain suggestions")
	}
}

func TestRenderSuccess(t *testing.T) {
	out := RenderSuccess("Done")
	if !strings.Contains(out, "Done") {
		t.Fatalf("expected success output to contain message")
	}
}

func TestCommonErrorMessages(t *testing.T) {
	if DockerNotRunningError() == "" {
		t.Fatalf("expected DockerNotRunningError to return content")
	}
	if MissingAPIKeyError() == "" {
		t.Fatalf("expected MissingAPIKeyError to return content")
	}
	if NoContainerRunningError() == "" {
		t.Fatalf("expected NoContainerRunningError to return content")
	}
	if ImageNotFoundError("image") == "" {
		t.Fatalf("expected ImageNotFoundError to return content")
	}
}
