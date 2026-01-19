package main

import (
	"bytes"
	"testing"
)

func TestCompletionScripts(t *testing.T) {
	cases := []struct {
		name string
		fn   func(*bytes.Buffer) error
	}{
		{"bash", func(buf *bytes.Buffer) error { return rootCmd.GenBashCompletion(buf) }},
		{"zsh", func(buf *bytes.Buffer) error { return rootCmd.GenZshCompletion(buf) }},
		{"fish", func(buf *bytes.Buffer) error { return rootCmd.GenFishCompletion(buf, true) }},
		{"powershell", func(buf *bytes.Buffer) error { return rootCmd.GenPowerShellCompletionWithDesc(buf) }},
	}

	for _, tc := range cases {
		buf := &bytes.Buffer{}
		if err := tc.fn(buf); err != nil {
			t.Fatalf("%s completion failed: %v", tc.name, err)
		}
		if buf.Len() == 0 {
			t.Fatalf("%s completion output empty", tc.name)
		}
	}
}
