package mcp

import (
	"testing"
)

func TestGetToolDefinitions_ReturnsAllTools(t *testing.T) {
	definitions := GetToolDefinitions()

	expectedCount := 23
	if len(definitions) != expectedCount {
		t.Errorf("expected %d tools, got %d", expectedCount, len(definitions))
	}
}

func TestGetToolDefinitions_AllToolsHaveNonEmptyDescriptions(t *testing.T) {
	definitions := GetToolDefinitions()

	for _, def := range definitions {
		if def.Description == "" {
			t.Errorf("tool %q has empty description", def.Name)
		}
	}
}

func TestGetToolDefinitions_AllToolsHaveNonEmptyNames(t *testing.T) {
	definitions := GetToolDefinitions()

	for _, def := range definitions {
		if def.Name == "" {
			t.Error("found tool with empty name")
		}
	}
}

func TestGetToolDefinitions_AllToolsHaveNonEmptyMageTargets(t *testing.T) {
	definitions := GetToolDefinitions()

	for _, def := range definitions {
		if def.MageTarget == "" {
			t.Errorf("tool %q has empty MageTarget", def.Name)
		}
	}
}

func TestGetToolDefinitions_UniqueToolNames(t *testing.T) {
	definitions := GetToolDefinitions()
	seen := make(map[string]bool)

	for _, def := range definitions {
		if seen[def.Name] {
			t.Errorf("duplicate tool name: %q", def.Name)
		}

		seen[def.Name] = true
	}
}

//nolint:funlen // Comprehensive validation test for release_publish parameter
func TestGetToolDefinitions_ReleasePublishHasVersionParameter(t *testing.T) {
	definitions := GetToolDefinitions()

	var releasePublish *ToolDefinition

	for i := range definitions {
		if definitions[i].Name == "release_publish" {
			releasePublish = &definitions[i]

			break
		}
	}

	if releasePublish == nil {
		t.Fatal("release_publish tool not found")
	}

	if len(releasePublish.Parameters) == 0 {
		t.Fatal("release_publish has no parameters")
	}

	var versionParam *ParameterDef

	for i := range releasePublish.Parameters {
		if releasePublish.Parameters[i].Name == "version" {
			versionParam = &releasePublish.Parameters[i]

			break
		}
	}

	if versionParam == nil {
		t.Fatal("release_publish missing 'version' parameter")
	}

	if !versionParam.Required {
		t.Error("release_publish 'version' parameter should be required")
	}

	if versionParam.Type != "string" {
		t.Errorf("expected version parameter type 'string', got %q", versionParam.Type)
	}
}

//nolint:funlen // Comprehensive test verifying all expected tools exist
func TestGetToolDefinitions_ExpectedToolsExist(t *testing.T) {
	definitions := GetToolDefinitions()
	toolNames := make(map[string]bool)

	for _, def := range definitions {
		toolNames[def.Name] = true
	}

	expectedTools := []string{
		// Build namespace
		"build_binary",
		"build_all",
		"build_clean",
		// Test namespace
		"test_unit",
		"test_integration",
		"test_property",
		"test_coverage",
		"test_all",
		// Lint namespace
		"lint_check",
		"lint_fmt",
		"lint_sanity",
		// Docker namespace
		"docker_build_prod",
		"docker_build_dev",
		"docker_build",
		"docker_push",
		"docker_multiarch",
		// Release namespace
		"release_check",
		"release_dry",
		"release_local",
		"release_full",
		"release_publish",
		// Setup and CI
		"setup",
		"ci",
	}

	for _, expected := range expectedTools {
		if !toolNames[expected] {
			t.Errorf("expected tool %q not found", expected)
		}
	}
}

func TestCreateTool_BasicTool(t *testing.T) {
	def := ToolDefinition{
		Name:        "test_tool",
		Description: "A test tool",
		MageTarget:  "test:target",
	}

	tool := createTool(def)

	if tool.Name != def.Name {
		t.Errorf("expected tool name %q, got %q", def.Name, tool.Name)
	}

	if tool.Description != def.Description {
		t.Errorf("expected description %q, got %q", def.Description, tool.Description)
	}
}

func TestCreateTool_WithStringParameter(t *testing.T) {
	def := ToolDefinition{
		Name:        "test_tool",
		Description: "A test tool",
		MageTarget:  "test:target",
		Parameters: []ParameterDef{
			{
				Name:        "param1",
				Type:        "string",
				Description: "A string parameter",
				Required:    true,
			},
		},
	}

	tool := createTool(def)

	if tool.InputSchema.Properties == nil {
		t.Fatal("expected input schema properties to be set")
	}

	if _, exists := tool.InputSchema.Properties["param1"]; !exists {
		t.Error("expected 'param1' in input schema properties")
	}
}

func TestCreateParameterOption_StringType(t *testing.T) {
	param := ParameterDef{
		Name:        "test_param",
		Type:        "string",
		Description: "Test description",
		Required:    true,
	}

	opt := createParameterOption(param)

	if opt == nil {
		t.Error("expected non-nil option")
	}
}

func TestCreateParameterOption_NumberType(t *testing.T) {
	param := ParameterDef{
		Name:        "test_param",
		Type:        "number",
		Description: "Test description",
		Required:    false,
	}

	opt := createParameterOption(param)

	if opt == nil {
		t.Error("expected non-nil option")
	}
}

func TestCreateParameterOption_BooleanType(t *testing.T) {
	param := ParameterDef{
		Name:        "test_param",
		Type:        "boolean",
		Description: "Test description",
		Required:    false,
	}

	opt := createParameterOption(param)

	if opt == nil {
		t.Error("expected non-nil option")
	}
}

func TestCreateParameterOption_UnknownTypeDefaultsToString(t *testing.T) {
	param := ParameterDef{
		Name:        "test_param",
		Type:        "unknown",
		Description: "Test description",
		Required:    false,
	}

	opt := createParameterOption(param)

	if opt == nil {
		t.Error("expected non-nil option for unknown type")
	}
}
