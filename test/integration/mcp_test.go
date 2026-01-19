//go:build integration

package integration

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// JSONRPCRequest represents a JSON-RPC 2.0 request.
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response.
type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

// JSONRPCError represents a JSON-RPC 2.0 error.
type JSONRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// InitializeParams represents the params for an initialize request.
type InitializeParams struct {
	ProtocolVersion string       `json:"protocolVersion"`
	Capabilities    Capabilities `json:"capabilities"`
	ClientInfo      ClientInfo   `json:"clientInfo"`
}

// Capabilities represents client capabilities.
type Capabilities struct {
	Tools map[string]interface{} `json:"tools,omitempty"`
}

// ClientInfo represents client information.
type ClientInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// InitializeResult represents the result of an initialize request.
type InitializeResult struct {
	ProtocolVersion string           `json:"protocolVersion"`
	Capabilities    ServerCapability `json:"capabilities"`
	ServerInfo      ServerInfo       `json:"serverInfo"`
}

// ServerCapability represents server capabilities.
type ServerCapability struct {
	Tools   map[string]interface{} `json:"tools,omitempty"`
	Logging map[string]interface{} `json:"logging,omitempty"`
}

// ServerInfo represents server information.
type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// ToolsListResult represents the result of a tools/list request.
type ToolsListResult struct {
	Tools []ToolInfo `json:"tools"`
}

// ToolInfo represents information about a tool.
type ToolInfo struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	InputSchema InputSchema `json:"inputSchema,omitempty"`
}

// InputSchema represents the JSON schema for tool inputs.
type InputSchema struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties,omitempty"`
	Required   []string               `json:"required,omitempty"`
}

// CallToolParams represents the params for a tools/call request.
type CallToolParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments,omitempty"`
}

// CallToolResult represents the result of a tools/call request.
type CallToolResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// ContentBlock represents a content block in a tool result.
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// mcpClient wraps the MCP server subprocess for testing.
type mcpClient struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
	stderr io.ReadCloser
}

// newMCPClient starts the MCP server and returns a client.
func newMCPClient(t *testing.T, binaryPath, workDir string) *mcpClient {
	t.Helper()

	cmd := exec.Command(binaryPath, "mcp", "serve")
	cmd.Dir = workDir

	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("failed to create stdin pipe: %v", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("failed to create stdout pipe: %v", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatalf("failed to create stderr pipe: %v", err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start MCP server: %v", err)
	}

	return &mcpClient{
		cmd:    cmd,
		stdin:  stdin,
		stdout: bufio.NewReader(stdout),
		stderr: stderr,
	}
}

// close terminates the MCP server.
func (c *mcpClient) close() error {
	_ = c.stdin.Close()

	done := make(chan error, 1)
	go func() {
		done <- c.cmd.Wait()
	}()

	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		_ = c.cmd.Process.Kill()
		return fmt.Errorf("server did not exit within timeout")
	}
}

// sendRequest sends a JSON-RPC request and returns the response.
func (c *mcpClient) sendRequest(req JSONRPCRequest) (*JSONRPCResponse, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Write request followed by newline
	if _, err := c.stdin.Write(append(data, '\n')); err != nil {
		return nil, fmt.Errorf("failed to write request: %w", err)
	}

	// Read response line
	line, err := c.stdout.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var resp JSONRPCResponse
	if err := json.Unmarshal([]byte(line), &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w (line: %s)", err, line)
	}

	return &resp, nil
}

// mustMarshal marshals a value to JSON or panics.
func mustMarshal(v interface{}) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return data
}

// TestMCPServerIntegration tests the full MCP server integration.
func TestMCPServerIntegration(t *testing.T) {
	if os.Getenv("KDO_INTEGRATION") == "" {
		t.Skip("KDO_INTEGRATION not set")
	}

	repoRoot := findRepoRoot(t)
	binaryPath := filepath.Join(repoRoot, "bin", "kdo")

	// Build the binary if it doesn't exist
	if _, err := os.Stat(binaryPath); os.IsNotExist(err) {
		t.Log("Building kdo binary...")
		cmd := exec.Command("mage", "build:binary")
		cmd.Dir = repoRoot
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("failed to build kdo: %v\nOutput: %s", err, output)
		}
	}

	// Start the MCP server from repo root
	client := newMCPClient(t, binaryPath, repoRoot)
	defer func() {
		if err := client.close(); err != nil {
			t.Logf("warning: failed to close client: %v", err)
		}
	}()

	// Test 1: Send initialize request
	t.Run("initialize", func(t *testing.T) {
		resp, err := client.sendRequest(JSONRPCRequest{
			JSONRPC: "2.0",
			ID:      1,
			Method:  "initialize",
			Params: mustMarshal(InitializeParams{
				ProtocolVersion: "2024-11-05",
				Capabilities:    Capabilities{Tools: map[string]interface{}{}},
				ClientInfo:      ClientInfo{Name: "test-client", Version: "1.0.0"},
			}),
		})
		if err != nil {
			t.Fatalf("initialize request failed: %v", err)
		}

		if resp.Error != nil {
			t.Fatalf("initialize returned error: %v", resp.Error)
		}

		var result InitializeResult
		if err := json.Unmarshal(resp.Result, &result); err != nil {
			t.Fatalf("failed to unmarshal initialize result: %v", err)
		}

		if result.ServerInfo.Name != "kdo" {
			t.Errorf("expected server name 'kdo', got %q", result.ServerInfo.Name)
		}

		if result.ServerInfo.Version == "" {
			t.Error("expected non-empty server version")
		}

		t.Logf("Server initialized: %s v%s", result.ServerInfo.Name, result.ServerInfo.Version)
	})

	// Test 2: Send initialized notification (required by MCP protocol)
	t.Run("initialized_notification", func(t *testing.T) {
		// Send initialized notification (no response expected for notifications)
		notification := JSONRPCRequest{
			JSONRPC: "2.0",
			Method:  "notifications/initialized",
		}
		data, _ := json.Marshal(notification)
		if _, err := client.stdin.Write(append(data, '\n')); err != nil {
			t.Fatalf("failed to send initialized notification: %v", err)
		}
		// Small delay to let server process notification
		time.Sleep(100 * time.Millisecond)
	})

	// Test 3: List all tools
	t.Run("tools_list", func(t *testing.T) {
		resp, err := client.sendRequest(JSONRPCRequest{
			JSONRPC: "2.0",
			ID:      2,
			Method:  "tools/list",
			Params:  json.RawMessage("{}"),
		})
		if err != nil {
			t.Fatalf("tools/list request failed: %v", err)
		}

		if resp.Error != nil {
			t.Fatalf("tools/list returned error: %v", resp.Error)
		}

		var result ToolsListResult
		if err := json.Unmarshal(resp.Result, &result); err != nil {
			t.Fatalf("failed to unmarshal tools/list result: %v", err)
		}

		// Verify we have all 23 tools
		expectedToolCount := 23
		if len(result.Tools) != expectedToolCount {
			t.Errorf("expected %d tools, got %d", expectedToolCount, len(result.Tools))
			for _, tool := range result.Tools {
				t.Logf("  - %s", tool.Name)
			}
		}

		// Verify expected tools are present
		expectedTools := []string{
			"build_binary", "build_all", "build_clean",
			"test_unit", "test_integration", "test_property", "test_coverage", "test_all",
			"lint_check", "lint_fmt", "lint_sanity",
			"docker_build_prod", "docker_build_dev", "docker_build", "docker_push", "docker_multiarch",
			"release_check", "release_dry", "release_local", "release_full", "release_publish",
			"setup", "ci",
		}

		toolMap := make(map[string]bool)
		for _, tool := range result.Tools {
			toolMap[tool.Name] = true
		}

		for _, expected := range expectedTools {
			if !toolMap[expected] {
				t.Errorf("expected tool %q not found", expected)
			}
		}

		// Verify release_publish has version parameter
		for _, tool := range result.Tools {
			if tool.Name == "release_publish" {
				if tool.InputSchema.Properties == nil {
					t.Error("release_publish should have input schema properties")
				} else if _, ok := tool.InputSchema.Properties["version"]; !ok {
					t.Error("release_publish should have 'version' parameter")
				}
				if len(tool.InputSchema.Required) == 0 || tool.InputSchema.Required[0] != "version" {
					t.Error("release_publish should require 'version' parameter")
				}
			}
		}

		t.Logf("Found %d tools", len(result.Tools))
	})

	// Test 4: Call build_clean tool (safe to run, just removes artifacts)
	t.Run("tools_call_build_clean", func(t *testing.T) {
		resp, err := client.sendRequest(JSONRPCRequest{
			JSONRPC: "2.0",
			ID:      3,
			Method:  "tools/call",
			Params: mustMarshal(CallToolParams{
				Name: "build_clean",
			}),
		})
		if err != nil {
			t.Fatalf("tools/call request failed: %v", err)
		}

		if resp.Error != nil {
			t.Fatalf("tools/call returned error: %v", resp.Error)
		}

		var result CallToolResult
		if err := json.Unmarshal(resp.Result, &result); err != nil {
			t.Fatalf("failed to unmarshal tools/call result: %v", err)
		}

		// build_clean should succeed (even if nothing to clean)
		if result.IsError {
			t.Errorf("build_clean returned error: %v", result.Content)
		}

		if len(result.Content) == 0 {
			t.Error("expected at least one content block")
		}

		for _, content := range result.Content {
			if content.Type != "text" {
				t.Errorf("expected content type 'text', got %q", content.Type)
			}
		}

		t.Logf("build_clean output: %s", truncateOutput(result.Content))
	})

	// Test 5: Verify response ID matches request ID
	t.Run("response_id_matching", func(t *testing.T) {
		testIDs := []interface{}{
			42,
			"string-id-123",
			999999,
		}

		for _, testID := range testIDs {
			resp, err := client.sendRequest(JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      testID,
				Method:  "tools/list",
				Params:  json.RawMessage("{}"),
			})
			if err != nil {
				t.Fatalf("request with ID %v failed: %v", testID, err)
			}

			// Compare IDs as JSON to handle type differences
			expectedIDJSON, _ := json.Marshal(testID)
			actualIDJSON, _ := json.Marshal(resp.ID)

			if string(expectedIDJSON) != string(actualIDJSON) {
				t.Errorf("response ID %s does not match request ID %s",
					string(actualIDJSON), string(expectedIDJSON))
			}
		}
	})
}

// truncateOutput returns a truncated string representation of content blocks.
func truncateOutput(content []ContentBlock) string {
	if len(content) == 0 {
		return "(empty)"
	}

	text := content[0].Text
	if len(text) > 200 {
		return text[:200] + "..."
	}

	// Remove newlines for cleaner output
	return strings.ReplaceAll(text, "\n", " ")
}
