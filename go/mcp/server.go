package mcp

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"tudomino/game"
)

// JSONRPCRequest represents a JSON-RPC 2.0 request
type JSONRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
	ID      interface{} `json:"id"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response
type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
	ID      interface{} `json:"id"`
}

// JSONRPCError represents a JSON-RPC 2.0 error
type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Server represents the MCP HTTP server
type Server struct {
	gameInstance *StandaloneGame
	port         string
}

// NewServer creates a new MCP server
func NewServer(port string) *Server {
	return &Server{
		gameInstance: NewStandaloneGame(),
		port:         port,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	// Initialize the game
	if err := s.gameInstance.Init(); err != nil {
		return fmt.Errorf("failed to initialize game: %w", err)
	}

	http.HandleFunc("/", s.handleJSONRPC)

	log.Printf("MCP Server starting on port %s", s.port)
	log.Printf("Try: curl -X POST http://localhost%s -H 'Content-Type: application/json' -d '{\"jsonrpc\":\"2.0\",\"method\":\"tools/get_game_state\",\"id\":1}'", s.port)

	return http.ListenAndServe(s.port, nil)
}

// handleJSONRPC handles all JSON-RPC requests
func (s *Server) handleJSONRPC(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		s.sendError(w, nil, -32600, "Invalid Request", "Only POST method allowed")
		return
	}

	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendError(w, nil, -32700, "Parse error", err.Error())
		return
	}

	// Handle the request
	result, err := s.handleMethod(req.Method, req.Params)
	if err != nil {
		s.sendError(w, req.ID, -32603, "Internal error", err.Error())
		return
	}

	// Send successful response
	response := JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  result,
		ID:      req.ID,
	}

	json.NewEncoder(w).Encode(response)
}

// handleMethod routes method calls to appropriate handlers
func (s *Server) handleMethod(method string, params interface{}) (interface{}, error) {
	switch method {
	case "initialize":
		return s.handleInitialize(params)
	case "tools/get_game_state":
		return s.handleGetGameState(params)
	case "tools/make_move":
		return s.handleMakeMove(params)
	case "tools/get_valid_moves":
		return s.handleGetValidMoves(params)
	case "tools/reset_game":
		return s.handleResetGame(params)
	case "tools/simulate_turn":
		return s.handleSimulateTurn(params)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

// handleInitialize handles MCP initialization
func (s *Server) handleInitialize(params interface{}) (interface{}, error) {
	return map[string]interface{}{
		"capabilities": map[string]interface{}{
			"tools": map[string]interface{}{
				"get_game_state": map[string]interface{}{
					"description": "Get the current game state",
				},
				"make_move": map[string]interface{}{
					"description": "Make a move for the human player",
					"parameters": map[string]interface{}{
						"domino_left":  "Left pip value of domino",
						"domino_right": "Right pip value of domino",
						"side":         "Side to play on ('left' or 'right')",
					},
				},
				"get_valid_moves": map[string]interface{}{
					"description": "Get all valid moves for the current player",
				},
				"reset_game": map[string]interface{}{
					"description": "Reset the entire game",
				},
				"simulate_turn": map[string]interface{}{
					"description": "Force the current bot to make a move",
				},
			},
		},
		"serverInfo": map[string]interface{}{
			"name":    "TuDomino",
			"version": "1.0.0",
		},
	}, nil
}

// handleGetGameState returns the current game state
func (s *Server) handleGetGameState(params interface{}) (interface{}, error) {
	state := s.gameInstance.GetState()

	// Convert game state to a more detailed format for MCP
	result := map[string]interface{}{
		"gameNumber":    state.GameNumber,
		"currentPlayer": state.CurrentPlayer,
		"teamScores":    state.TeamScores,
		"tieCarryover":  state.TieCarryover,
		"isComplete":    state.IsComplete,
		"winner":        state.Winner,
		"board": map[string]interface{}{
			"leftEnd":     state.Board.LeftEnd,
			"rightEnd":    state.Board.RightEnd,
			"dominoCount": len(state.Board.Dominoes),
			"dominoes":    s.convertBoardDominoes(state.Board.Dominoes),
		},
		"players": s.convertPlayers(state.Players),
		"gameLog": state.GameLog,
	}

	// Add current player's hand if it's the human
	currentPlayer := state.GetCurrentPlayer()
	if !currentPlayer.IsBot() {
		result["humanHand"] = s.convertDominoes(currentPlayer.Hand)
	}

	return result, nil
}

// handleMakeMove processes a move request
func (s *Server) handleMakeMove(params interface{}) (interface{}, error) {
	paramMap, ok := params.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid parameters")
	}

	// Parse parameters
	dominoLeft, err := s.getIntParam(paramMap, "domino_left")
	if err != nil {
		return nil, fmt.Errorf("missing or invalid domino_left: %w", err)
	}

	dominoRight, err := s.getIntParam(paramMap, "domino_right")
	if err != nil {
		return nil, fmt.Errorf("missing or invalid domino_right: %w", err)
	}

	side, ok := paramMap["side"].(string)
	if !ok {
		return nil, fmt.Errorf("missing or invalid side parameter")
	}

	// Create domino and make move
	domino := game.NewDomino(dominoLeft, dominoRight)

	// The move should be for the human player (player 0)
	err = s.gameInstance.MakeMove(0, domino, side)
	if err != nil {
		return nil, fmt.Errorf("move failed: %w", err)
	}

	return map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Played %s on %s side", domino.String(), side),
	}, nil
}

// handleGetValidMoves returns all valid moves for the current player
func (s *Server) handleGetValidMoves(params interface{}) (interface{}, error) {
	state := s.gameInstance.GetState()
	validMoves := state.GetValidMoves()

	moves := make([]map[string]interface{}, len(validMoves))
	for i, move := range validMoves {
		moves[i] = map[string]interface{}{
			"domino": map[string]interface{}{
				"left":  move.Domino.Left,
				"right": move.Domino.Right,
			},
			"side": move.Side,
		}
	}

	return map[string]interface{}{
		"validMoves": moves,
		"canPass":    !state.CanCurrentPlayerPlay(),
	}, nil
}

// handleResetGame resets the entire game
func (s *Server) handleResetGame(params interface{}) (interface{}, error) {
	s.gameInstance.Reset()

	// Reinitialize
	if err := s.gameInstance.Init(); err != nil {
		return nil, fmt.Errorf("failed to reinitialize game: %w", err)
	}

	return map[string]interface{}{
		"success": true,
		"message": "Game reset successfully",
	}, nil
}

// handleSimulateTurn forces the current bot to make a move
func (s *Server) handleSimulateTurn(params interface{}) (interface{}, error) {
	err := s.gameInstance.SimulateTurn()
	if err != nil {
		return nil, fmt.Errorf("failed to simulate turn: %w", err)
	}

	return map[string]interface{}{
		"success": true,
		"message": "Bot turn simulated",
	}, nil
}

// Helper functions

// sendError sends a JSON-RPC error response
func (s *Server) sendError(w http.ResponseWriter, id interface{}, code int, message string, data interface{}) {
	response := JSONRPCResponse{
		JSONRPC: "2.0",
		Error: &JSONRPCError{
			Code:    code,
			Message: message,
			Data:    data,
		},
		ID: id,
	}
	json.NewEncoder(w).Encode(response)
}

// getIntParam extracts an integer parameter from the params map
func (s *Server) getIntParam(params map[string]interface{}, key string) (int, error) {
	value, exists := params[key]
	if !exists {
		return 0, fmt.Errorf("parameter %s not found", key)
	}

	switch v := value.(type) {
	case float64:
		return int(v), nil
	case int:
		return v, nil
	case string:
		return strconv.Atoi(v)
	default:
		return 0, fmt.Errorf("parameter %s is not a number", key)
	}
}

// convertPlayers converts player data for JSON response
func (s *Server) convertPlayers(players []*game.Player) []map[string]interface{} {
	result := make([]map[string]interface{}, len(players))
	for i, player := range players {
		result[i] = map[string]interface{}{
			"id":        player.ID,
			"name":      player.Name,
			"team":      player.Team,
			"handCount": player.HandCount(),
			"isOut":     player.IsOut,
			"isBot":     player.IsBot(),
		}
	}
	return result
}

// convertDominoes converts a domino set for JSON response
func (s *Server) convertDominoes(dominoes game.DominoSet) []map[string]interface{} {
	result := make([]map[string]interface{}, len(dominoes))
	for i, domino := range dominoes {
		result[i] = map[string]interface{}{
			"left":  domino.Left,
			"right": domino.Right,
		}
	}
	return result
}

// convertBoardDominoes converts placed dominoes for JSON response
func (s *Server) convertBoardDominoes(dominoes []game.PlacedDomino) []map[string]interface{} {
	result := make([]map[string]interface{}, len(dominoes))
	for i, placed := range dominoes {
		result[i] = map[string]interface{}{
			"domino": map[string]interface{}{
				"left":  placed.Domino.Left,
				"right": placed.Domino.Right,
			},
			"side":     placed.Side,
			"position": placed.Position,
		}
	}
	return result
}

// StartServer is the main entry point for starting the MCP server
func StartServer() {
	server := NewServer(":3000")
	log.Fatal(server.Start())
}