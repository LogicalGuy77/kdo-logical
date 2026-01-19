//go:build property

package mcp

import (
	"fmt"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: mcp-server-integration, Property 4: Tool Metadata Completeness**
// **Validates: Requirements 8.2, 8.3**
//
// Property: For any tool in the registry, the tool SHALL have a non-empty
// description. Additionally, for any tool with parameters, each parameter
// SHALL have a JSON schema definition including type and description.
func TestToolMetadataCompletenessProperty(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	definitions := GetToolDefinitions()

	properties.Property("all tools have non-empty descriptions", prop.ForAll(
		func(index int) bool {
			if index < 0 || index >= len(definitions) {
				return true // Skip invalid indices
			}

			def := definitions[index]

			return def.Description != ""
		},
		genToolIndex(len(definitions)),
	))

	properties.Property("all tools have non-empty names", prop.ForAll(
		func(index int) bool {
			if index < 0 || index >= len(definitions) {
				return true
			}

			def := definitions[index]

			return def.Name != ""
		},
		genToolIndex(len(definitions)),
	))

	properties.Property("all tools have non-empty mage targets", prop.ForAll(
		func(index int) bool {
			if index < 0 || index >= len(definitions) {
				return true
			}

			def := definitions[index]

			return def.MageTarget != ""
		},
		genToolIndex(len(definitions)),
	))

	properties.Property("all parameters have type and description", prop.ForAll(
		func(index int) bool {
			if index < 0 || index >= len(definitions) {
				return true
			}

			def := definitions[index]

			for _, param := range def.Parameters {
				if param.Type == "" {
					return false
				}

				if param.Description == "" {
					return false
				}

				if param.Name == "" {
					return false
				}
			}

			return true
		},
		genToolIndex(len(definitions)),
	))

	properties.Property("created tools have valid input schemas for parameters", prop.ForAll(
		func(index int) bool {
			if index < 0 || index >= len(definitions) {
				return true
			}

			def := definitions[index]
			tool := createTool(def)

			// Tool should have the correct name
			if tool.Name != def.Name {
				return false
			}

			// Tool should have the correct description
			if tool.Description != def.Description {
				return false
			}

			// If tool has parameters, input schema should have properties
			if len(def.Parameters) > 0 {
				if tool.InputSchema.Properties == nil {
					return false
				}

				// Each parameter should be in the schema
				for _, param := range def.Parameters {
					if _, exists := tool.InputSchema.Properties[param.Name]; !exists {
						return false
					}
				}
			}

			return true
		},
		genToolIndex(len(definitions)),
	))

	properties.TestingRun(t)
}

// genToolIndex generates valid tool indices for property testing.
func genToolIndex(maxIndex int) gopter.Gen {
	return func(params *gopter.GenParameters) *gopter.GenResult {
		index := params.Rng.Intn(maxIndex)

		return gopter.NewGenResult(index, gopter.NoShrinker)
	}
}

// **Feature: mcp-server-integration, Property 5: Invalid Parameters Return Validation Error**
// **Validates: Requirements 8.5**
//
// Property: For any tool with required parameters, invoking the tool without
// providing the required parameters SHALL return an error result indicating
// the validation failure.
func TestInvalidParametersReturnValidationErrorProperty(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	definitions := GetToolDefinitions()

	// Find tools with required parameters
	var toolsWithRequiredParams []ToolDefinition

	for _, def := range definitions {
		for _, param := range def.Parameters {
			if param.Required {
				toolsWithRequiredParams = append(toolsWithRequiredParams, def)

				break
			}
		}
	}

	if len(toolsWithRequiredParams) == 0 {
		t.Skip("no tools with required parameters found")
	}

	properties.Property("missing required parameter returns error", prop.ForAll(
		func(index int) bool {
			if index < 0 || index >= len(toolsWithRequiredParams) {
				return true
			}

			def := toolsWithRequiredParams[index]

			// Create an empty request (no arguments)
			request := createEmptyCallToolRequest(def.Name)

			// Validate and extract args should fail
			_, err := ValidateAndExtractArgs(def, &request)

			// Should return an error for missing required parameter
			return err != nil
		},
		genToolIndexForParams(len(toolsWithRequiredParams)),
	))

	properties.Property("empty required parameter returns error", prop.ForAll(
		func(index int) bool {
			if index < 0 || index >= len(toolsWithRequiredParams) {
				return true
			}

			def := toolsWithRequiredParams[index]

			// Create a request with empty string for required parameter
			request := createCallToolRequestWithEmptyParam(def)

			// Validate and extract args should fail
			_, err := ValidateAndExtractArgs(def, &request)

			// Should return an error for empty required parameter
			return err != nil
		},
		genToolIndexForParams(len(toolsWithRequiredParams)),
	))

	properties.Property("valid required parameter succeeds", prop.ForAll(
		func(index int, value string) bool {
			if index < 0 || index >= len(toolsWithRequiredParams) {
				return true
			}

			if value == "" {
				return true // Skip empty values
			}

			def := toolsWithRequiredParams[index]

			// Create a request with valid parameter
			request := createCallToolRequestWithParam(def, value)

			// Validate and extract args should succeed
			args, err := ValidateAndExtractArgs(def, &request)

			// Should succeed and return the value
			return err == nil && len(args) > 0 && args[0] == value
		},
		genToolIndexForParams(len(toolsWithRequiredParams)),
		gen.RegexMatch("[a-zA-Z0-9.]{1,20}"),
	))

	properties.TestingRun(t)
}

// genToolIndexForParams generates valid tool indices for parameter testing.
func genToolIndexForParams(maxIndex int) gopter.Gen {
	if maxIndex == 0 {
		return func(params *gopter.GenParameters) *gopter.GenResult {
			return gopter.NewGenResult(0, gopter.NoShrinker)
		}
	}

	return func(params *gopter.GenParameters) *gopter.GenResult {
		index := params.Rng.Intn(maxIndex)

		return gopter.NewGenResult(index, gopter.NoShrinker)
	}
}

// mockCallToolRequest is a test implementation of CallToolRequest.
type mockCallToolRequest struct {
	name      string
	arguments map[string]interface{}
}

func (m *mockCallToolRequest) RequireString(name string) (string, error) {
	if m.arguments == nil {
		return "", fmt.Errorf("missing required parameter: %s", name)
	}

	val, ok := m.arguments[name]
	if !ok {
		return "", fmt.Errorf("missing required parameter: %s", name)
	}

	str, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("parameter %s is not a string", name)
	}

	return str, nil
}

// createEmptyCallToolRequest creates a request with no arguments.
func createEmptyCallToolRequest(name string) mockCallToolRequest {
	return mockCallToolRequest{
		name:      name,
		arguments: nil,
	}
}

// createCallToolRequestWithEmptyParam creates a request with empty string parameter.
func createCallToolRequestWithEmptyParam(def ToolDefinition) mockCallToolRequest {
	args := make(map[string]interface{})

	for _, param := range def.Parameters {
		if param.Required {
			args[param.Name] = ""
		}
	}

	return mockCallToolRequest{
		name:      def.Name,
		arguments: args,
	}
}

// createCallToolRequestWithParam creates a request with a valid parameter value.
func createCallToolRequestWithParam(def ToolDefinition, value string) mockCallToolRequest {
	args := make(map[string]interface{})

	for _, param := range def.Parameters {
		if param.Required {
			args[param.Name] = value
		}
	}

	return mockCallToolRequest{
		name:      def.Name,
		arguments: args,
	}
}
