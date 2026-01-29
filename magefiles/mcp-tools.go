//go:build mage

package main

type IsolatedToolDef struct {
	Name        string
	Description string
	MageTarget  string
	Parameters  []IsolatedParam
}

type IsolatedParam struct {
	Name        string
	Type        string
	Description string
	Required    bool
}

func getIsolatedToolDefinitions() []IsolatedToolDef {
	return []IsolatedToolDef{
		// Build namespace
		{
			Name:        "build_binary",
			Description: "Build kdo binary for current OS/architecture",
			MageTarget:  "build:binary",
		},
		{
			Name:        "build_all",
			Description: "Build kdo for all supported platforms",
			MageTarget:  "build:all",
		},
		{
			Name:        "build_clean",
			Description: "Remove build artifacts (bin/, coverage files)",
			MageTarget:  "build:clean",
		},

		// Test namespace
		{
			Name:        "test_unit",
			Description: "Run unit tests with race detection (includes magefiles tests)",
			MageTarget:  "test:unit",
		},
		{
			Name:        "test_integration",
			Description: "Run integration tests (requires KDO_INTEGRATION=1)",
			MageTarget:  "test:integration",
		},
		{
			Name:        "test_property",
			Description: "Run property-based tests using gopter",
			MageTarget:  "test:property",
		},
		{
			Name:        "test_coverage",
			Description: "Run tests and generate HTML coverage report",
			MageTarget:  "test:coverage",
		},
		{
			Name:        "test_all",
			Description: "Run all test types: unit, integration, and property-based tests",
			MageTarget:  "test:all",
		},
		// Lint namespace
		{
			Name:        "lint_check",
			Description: "Run golangci-lint on all Go files",
			MageTarget:  "lint:check",
		},
		{
			Name:        "lint_fmt",
			Description: "Format all Go source files",
			MageTarget:  "lint:fmt",
		},
		{
			Name:        "lint_sanity",
			Description: "Run fmt, lint, and unit tests for quick validation",
			MageTarget:  "lint:sanity",
		},

		// Release namespace
		{
			Name:        "release_check",
			Description: "Validate the goreleaser configuration",
			MageTarget:  "release:check",
		},
		{
			Name:        "release_dry",
			Description: "Perform a dry-run release build locally without publishing",
			MageTarget:  "release:dry",
		},
		{
			Name:        "release_local",
			Description: "Build release artifacts locally without publishing",
			MageTarget:  "release:local",
		},
		{
			Name:        "release_full",
			Description: "Build all release artifacts locally (binaries only)",
			MageTarget:  "release:full",
		},
		{
			Name:        "release_publish",
			Description: "Create git tag and trigger GitHub Actions release",
			MageTarget:  "release:publish",
			Parameters: []IsolatedParam{
				{
					Name:        "version",
					Type:        "string",
					Description: "Version to release (e.g., '1.0.0')",
					Required:    true,
				},
			},
		},
		{
			Name:        "release_e2e",
			Description: "Perform end-to-end release validation",
			MageTarget:  "release:e2e",
		},

		// Setup and CI
		{
			Name:        "setup",
			Description: "Install development dependencies (golangci-lint, goreleaser)",
			MageTarget:  "setup",
		},
		{
			Name:        "ci",
			Description: "Run the full CI pipeline: lint, test, build",
			MageTarget:  "ci",
		},
	}
}
