package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestConfirmPrompt(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("y\n"))
	ok, err := confirmPrompt(reader, "Proceed?")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatalf("expected confirmation")
	}

	reader = bufio.NewReader(strings.NewReader("n\n"))
	ok, err = confirmPrompt(reader, "Proceed?")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatalf("expected negative confirmation")
	}
}
