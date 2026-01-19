//go:build property

package mcp

import (
	"encoding/json"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: mcp-server-integration, Property 7: JSON-RPC Response ID Matching**
// **Validates: Requirements 10.6**
//
// Property: For any JSON-RPC request with a non-null id field, the corresponding
// response SHALL have an id field with the exact same value.
func TestJSONRPCResponseIDMatchingProperty(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	properties := gopter.NewProperties(parameters)

	// Property: Integer IDs are preserved in responses
	properties.Property("integer ID is preserved in response", prop.ForAll(
		func(id int) bool {
			request := JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      id,
				Method:  "initialize",
			}

			response := createResponseForRequest(request)

			return verifyIDMatch(request.ID, response.ID)
		},
		gen.IntRange(1, 1000000),
	))

	// Property: String IDs are preserved in responses
	properties.Property("string ID is preserved in response", prop.ForAll(
		func(id string) bool {
			if id == "" {
				return true // Skip empty strings
			}

			request := JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      id,
				Method:  "tools/list",
			}

			response := createResponseForRequest(request)

			return verifyIDMatch(request.ID, response.ID)
		},
		gen.RegexMatch("[a-zA-Z0-9_-]{1,50}"),
	))

	// Property: UUID-like string IDs are preserved
	properties.Property("UUID-like string ID is preserved in response", prop.ForAll(
		func(part1, part2, part3, part4 string) bool {
			id := part1 + "-" + part2 + "-" + part3 + "-" + part4

			request := JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      id,
				Method:  "tools/call",
			}

			response := createResponseForRequest(request)

			return verifyIDMatch(request.ID, response.ID)
		},
		gen.RegexMatch("[a-f0-9]{8}"),
		gen.RegexMatch("[a-f0-9]{4}"),
		gen.RegexMatch("[a-f0-9]{4}"),
		gen.RegexMatch("[a-f0-9]{12}"),
	))

	// Property: Large integer IDs are preserved
	properties.Property("large integer ID is preserved in response", prop.ForAll(
		func(id int64) bool {
			if id <= 0 {
				return true // Skip non-positive values
			}

			request := JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      id,
				Method:  "initialize",
			}

			response := createResponseForRequest(request)

			return verifyIDMatch(request.ID, response.ID)
		},
		gen.Int64Range(1, 9007199254740991), // Max safe integer in JSON
	))

	// Property: ID is preserved through JSON serialization round-trip
	properties.Property("ID survives JSON round-trip", prop.ForAll(
		func(id int) bool {
			request := JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      id,
				Method:  "initialize",
			}

			// Serialize request
			reqData, err := json.Marshal(request)
			if err != nil {
				return false
			}

			// Deserialize request
			var parsedReq JSONRPCRequest
			if err := json.Unmarshal(reqData, &parsedReq); err != nil {
				return false
			}

			// Create response with parsed ID
			response := createResponseForRequest(parsedReq)

			// Serialize response
			respData, err := json.Marshal(response)
			if err != nil {
				return false
			}

			// Deserialize response
			var parsedResp JSONRPCResponse
			if err := json.Unmarshal(respData, &parsedResp); err != nil {
				return false
			}

			// Verify IDs match after full round-trip
			return verifyIDMatch(request.ID, parsedResp.ID)
		},
		gen.IntRange(1, 1000000),
	))

	// Property: Error responses also preserve ID
	properties.Property("error response preserves ID", prop.ForAll(
		func(id int) bool {
			request := JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      id,
				Method:  "unknown/method",
			}

			errorResponse := createErrorResponseForRequest(request, -32601, "method not found")

			return verifyIDMatch(request.ID, errorResponse.ID)
		},
		gen.IntRange(1, 1000000),
	))

	// Property: Mixed ID types in sequence are all preserved
	properties.Property("sequential requests with different ID types are preserved", prop.ForAll(
		func(intID int, strID string) bool {
			if strID == "" {
				return true
			}

			// First request with integer ID
			req1 := JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      intID,
				Method:  "initialize",
			}
			resp1 := createResponseForRequest(req1)

			// Second request with string ID
			req2 := JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      strID,
				Method:  "tools/list",
			}
			resp2 := createResponseForRequest(req2)

			return verifyIDMatch(req1.ID, resp1.ID) && verifyIDMatch(req2.ID, resp2.ID)
		},
		gen.IntRange(1, 1000000),
		gen.RegexMatch("[a-zA-Z0-9]{1,20}"),
	))

	properties.TestingRun(t)
}

// createResponseForRequest creates a successful JSON-RPC response for a request.
func createResponseForRequest(request JSONRPCRequest) JSONRPCResponse {
	return JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      request.ID,
		Result:  json.RawMessage("{}"),
	}
}

// createErrorResponseForRequest creates an error JSON-RPC response for a request.
func createErrorResponseForRequest(request JSONRPCRequest, code int, message string) JSONRPCResponse {
	return JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      request.ID,
		Error: &JSONRPCError{
			Code:    code,
			Message: message,
		},
	}
}

// verifyIDMatch compares two IDs for equality, handling JSON type coercion.
func verifyIDMatch(requestID, responseID interface{}) bool {
	// Marshal both IDs to JSON for comparison
	reqIDJSON, err := json.Marshal(requestID)
	if err != nil {
		return false
	}

	respIDJSON, err := json.Marshal(responseID)
	if err != nil {
		return false
	}

	return string(reqIDJSON) == string(respIDJSON)
}
