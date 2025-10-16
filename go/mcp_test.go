package main

import (
	"encoding/json"
	"testing"
	"tudomino/mcp"
)

func TestMCPStructures(t *testing.T) {
	// Test JSON-RPC request structure
	req := mcp.JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "test_method",
		Params:  map[string]interface{}{"test": "value"},
		ID:      1,
	}

	// Test JSON serialization
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	var unmarshaled mcp.JSONRPCRequest
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal request: %v", err)
	}

	if unmarshaled.Method != "test_method" {
		t.Errorf("Expected method test_method, got %s", unmarshaled.Method)
	}

	// Test JSON-RPC response structure
	resp := mcp.JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  map[string]interface{}{"success": true},
		ID:      1,
	}

	data, err = json.Marshal(resp)
	if err != nil {
		t.Fatalf("Failed to marshal response: %v", err)
	}

	t.Logf("MCP JSON-RPC structures work correctly")
}

// Test that we can create a server (without starting it)
func TestMCPServerCreation(t *testing.T) {
	server := mcp.NewServer(":3000")
	if server == nil {
		t.Fatal("Failed to create MCP server")
	}

	t.Logf("MCP server creation successful")
}