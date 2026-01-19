//go:build mage && property

package main

import (
	"strings"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestGetVersion_AlwaysReturnsNonEmpty(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("getVersion never returns empty string for any TAG value", prop.ForAll(
		func(tag string) bool {
			t.Setenv("TAG", tag)
			result := getVersion()
			return result != ""
		},
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

func TestGetDockerTag_MatchesTAGWhenSet(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("getDockerTag returns TAG value when TAG is non-empty", prop.ForAll(
		func(tag string) bool {
			if tag == "" {
				return true
			}
			trimmed := strings.TrimSpace(tag)
			if trimmed == "" {
				return true
			}
			t.Setenv("TAG", tag)
			result := getDockerTag()
			return result == tag
		},
		gen.AnyString(),
	))

	properties.TestingRun(t)
}

func TestGetDockerTag_DeterministicResolution(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("getDockerTag is deterministic for same input", prop.ForAll(
		func(tag string) bool {
			t.Setenv("TAG", tag)
			result1 := getDockerTag()
			result2 := getDockerTag()
			return result1 == result2
		},
		gen.AnyString(),
	))

	properties.TestingRun(t)
}
