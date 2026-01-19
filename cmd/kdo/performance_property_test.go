//go:build property

package main

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

func TestHelpPerformanceProperty(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("help completes within 100ms", prop.ForAll(
		func(iterations int) bool {
			if iterations < 1 {
				iterations = 1
			}
			if iterations > 5 {
				iterations = 5
			}
			for i := 0; i < iterations; i++ {
				start := time.Now()
				_ = rootCmd.Help()
				if time.Since(start) > 100*time.Millisecond {
					return false
				}
			}
			return true
		},
		gen.IntRange(1, 5),
	))

	properties.TestingRun(t)
}
