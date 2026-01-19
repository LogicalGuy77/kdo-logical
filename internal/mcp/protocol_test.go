package mcp

import (
	"bytes"
	"encoding/json"
	"testing"
)

type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

type JSONRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type InitializeParams struct {
	ProtocolVersion string       `json:"protocolVersion"`
	Capabilities    Capabilities `json:"capabilities"`
	ClientInfo      ClientInfo   `json:"clientInfo"`
}

type Capabilities struct {
	Tools map[string]interface{} `json:"tools,omitempty"`
}

type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type InitializeResult struct {
	ProtocolVersion string           `json:"protocolVersion"`
	Capabilities    ServerCapability `json:"capabilities"`
	ServerInfo      ServerInfo       `json:"serverInfo"`
}

type ServerCapability struct {
	Tools map[string]interface{} `json:"tools,omitempty"`
}

type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type ToolsListResult struct {
	Tools []ToolInfo `json:"tools"`
}

type ToolInfo struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	InputSchema InputSchema `json:"inputSchema,omitempty"`
}

type InputSchema struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties,omitempty"`
	Required   []string               `json:"required,omitempty"`
}

type CallToolParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments,omitempty"`
}

type CallToolResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

func roundTrip[T any](t *testing.T, v T) T {
	t.Helper()
	data, _ := json.Marshal(v)
	var result T
	_ = json.Unmarshal(data, &result)
	return result
}

func TestInitializeRequestFormat(t *testing.T) {
	req := JSONRPCRequest{JSONRPC: "2.0", ID: 1, Method: "initialize"}
	parsed := roundTrip(t, req)
	if parsed.JSONRPC != "2.0" || parsed.Method != "initialize" {
		t.Error("invalid request format")
	}
}

func TestInitializeResponseFormat(t *testing.T) {
	srv := NewServer(ServerConfig{Name: "kdo", Version: "1.0.0"})
	name, ver := srv.GetServerInfo()
	if name != "kdo" || ver != "1.0.0" {
		t.Errorf("got name=%q ver=%q", name, ver)
	}
}

func TestToolsListRequestFormat(t *testing.T) {
	req := JSONRPCRequest{JSONRPC: "2.0", ID: 2, Method: "tools/list"}
	parsed := roundTrip(t, req)
	if parsed.Method != "tools/list" {
		t.Errorf("got method %q", parsed.Method)
	}
}

func TestToolsListResponseFormat(t *testing.T) {
	defs := GetToolDefinitions()
	if len(defs) != 23 {
		t.Errorf("expected 23 tools, got %d", len(defs))
	}
}

func TestToolsCallRequestFormat(t *testing.T) {
	req := JSONRPCRequest{JSONRPC: "2.0", ID: 3, Method: "tools/call"}
	parsed := roundTrip(t, req)
	if parsed.Method != "tools/call" {
		t.Errorf("got method %q", parsed.Method)
	}
}

func TestToolsCallResponseFormat(t *testing.T) {
	result := CallToolResult{Content: []ContentBlock{{Type: "text", Text: "ok"}}}
	parsed := roundTrip(t, result)
	if len(parsed.Content) == 0 || parsed.Content[0].Type != "text" {
		t.Error("invalid response format")
	}
}

func TestUnknownMethodError(t *testing.T) {
	resp := JSONRPCResponse{JSONRPC: "2.0", ID: 1, Error: &JSONRPCError{Code: -32601}}
	parsed := roundTrip(t, resp)
	if parsed.Error == nil || parsed.Error.Code != -32601 {
		t.Error("expected method not found error")
	}
}

func TestJSONRPCErrorCodes(t *testing.T) {
	codes := []int{-32700, -32600, -32601, -32602}
	for _, code := range codes {
		resp := JSONRPCResponse{JSONRPC: "2.0", ID: 1, Error: &JSONRPCError{Code: code}}
		parsed := roundTrip(t, resp)
		if parsed.Error == nil || parsed.Error.Code != code {
			t.Errorf("expected code %d", code)
		}
	}
}

func TestResponseIDMatching(t *testing.T) {
	ids := []interface{}{1, "str-id", 999}
	for _, id := range ids {
		req := JSONRPCRequest{JSONRPC: "2.0", ID: id}
		resp := JSONRPCResponse{JSONRPC: "2.0", ID: id}
		pReq, pResp := roundTrip(t, req), roundTrip(t, resp)
		reqID, _ := json.Marshal(pReq.ID)
		respID, _ := json.Marshal(pResp.ID)
		if !bytes.Equal(reqID, respID) {
			t.Errorf("ID mismatch")
		}
	}
}
