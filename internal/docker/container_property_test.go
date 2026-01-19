//go:build property

package docker

import (
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestContainerNameValidationProperty(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("valid names are accepted", prop.ForAll(
		func(name string) bool {
			return IsValidContainerName(name)
		},
		gen.RegexMatch("^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,10}$"),
	))

	properties.Property("invalid names are rejected", prop.ForAll(
		func(name string) bool {
			return !IsValidContainerName(name)
		},
		gen.OneConstOf("", " bad", "!oops", "name with space", "*", "name/with/slash"),
	))

	properties.TestingRun(t)
}
