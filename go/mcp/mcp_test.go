package mcp

import (
	"encoding/json"
	"testing"
	"tudomino/game"
)

func TestJSONRPCStructures(t *testing.T) {
	// Test JSON-RPC request structure
	req := JSONRPCRequest{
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

	var unmarshaled JSONRPCRequest
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal request: %v", err)
	}

	if unmarshaled.Method != "test_method" {
		t.Errorf("Expected method test_method, got %s", unmarshaled.Method)
	}

	// Test JSON-RPC response structure
	resp := JSONRPCResponse{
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

func TestStandaloneGame(t *testing.T) {
	// Test standalone game creation and initialization
	sg := NewStandaloneGame()
	if sg == nil {
		t.Fatal("Failed to create standalone game")
	}

	err := sg.Init()
	if err != nil {
		t.Fatalf("Failed to initialize standalone game: %v", err)
	}

	state := sg.GetState()
	if state == nil {
		t.Fatal("Game state should not be nil")
	}

	if len(state.Players) != 4 {
		t.Errorf("Expected 4 players, got %d", len(state.Players))
	}

	// Test that we can get the current player
	currentPlayer := state.GetCurrentPlayer()
	if currentPlayer == nil {
		t.Fatal("Current player should not be nil")
	}

	// Test first move (double-6)
	double6 := game.NewDomino(6, 6)
	if currentPlayer.HasDomino(double6) {
		err = sg.MakeMove(currentPlayer.ID, double6, "left")
		if err != nil {
			t.Errorf("First move should succeed: %v", err)
		}

		// Verify board state changed
		if len(state.Board.Dominoes) != 1 {
			t.Errorf("Board should have 1 domino after first move, got %d", len(state.Board.Dominoes))
		}
	} else {
		t.Skip("Current player doesn't have double-6 for this test")
	}

	t.Logf("Standalone game test completed")
}

func TestMCPServerCreation(t *testing.T) {
	// Test that we can create a server (without starting it)
	server := NewServer(":3000")
	if server == nil {
		t.Fatal("Failed to create MCP server")
	}

	if server.port != ":3000" {
		t.Errorf("Expected port :3000, got %s", server.port)
	}

	if server.gameInstance == nil {
		t.Fatal("Game instance should not be nil")
	}

	t.Logf("MCP server creation successful")
}

func TestMCPHelperFunctions(t *testing.T) {
	server := NewServer(":3000")

	// Test parameter extraction
	params := map[string]interface{}{
		"int_param":    42,
		"float_param":  3.14,
		"string_param": "42",
	}

	// Test getIntParam
	intVal, err := server.getIntParam(params, "int_param")
	if err != nil {
		t.Errorf("Failed to get int param: %v", err)
	}
	if intVal != 42 {
		t.Errorf("Expected 42, got %d", intVal)
	}

	floatVal, err := server.getIntParam(params, "float_param")
	if err != nil {
		t.Errorf("Failed to get float param as int: %v", err)
	}
	if floatVal != 3 {
		t.Errorf("Expected 3, got %d", floatVal)
	}

	stringVal, err := server.getIntParam(params, "string_param")
	if err != nil {
		t.Errorf("Failed to get string param as int: %v", err)
	}
	if stringVal != 42 {
		t.Errorf("Expected 42, got %d", stringVal)
	}

	// Test missing parameter
	_, err = server.getIntParam(params, "missing_param")
	if err == nil {
		t.Error("Should error on missing parameter")
	}

	t.Logf("MCP helper functions test completed")
}

func TestMCPConversionFunctions(t *testing.T) {
	server := NewServer(":3000")
	server.gameInstance.Init()

	state := server.gameInstance.GetState()

	// Test player conversion
	players := server.convertPlayers(state.Players)
	if len(players) != 4 {
		t.Errorf("Expected 4 converted players, got %d", len(players))
	}

	// Check player structure
	player := players[0]
	if player["id"] != 0 {
		t.Errorf("Expected player ID 0, got %v", player["id"])
	}
	if player["name"] != "Human" {
		t.Errorf("Expected player name 'Human', got %v", player["name"])
	}

	// Test domino conversion
	dominoes := game.DominoSet{
		game.NewDomino(3, 5),
		game.NewDomino(1, 2),
	}

	converted := server.convertDominoes(dominoes)
	if len(converted) != 2 {
		t.Errorf("Expected 2 converted dominoes, got %d", len(converted))
	}

	domino := converted[0]
	if domino["left"] != 3 || domino["right"] != 5 {
		t.Errorf("Expected domino 3|5, got %v|%v", domino["left"], domino["right"])
	}

	t.Logf("MCP conversion functions test completed")
}