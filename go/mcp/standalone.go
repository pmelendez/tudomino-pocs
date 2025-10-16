package mcp

import (
	"fmt"
	"tudomino/game"
)

// StandaloneGame wraps the game state for headless operation
type StandaloneGame struct {
	state *game.State
}

// NewStandaloneGame creates a new standalone game instance
func NewStandaloneGame() *StandaloneGame {
	return &StandaloneGame{
		state: game.NewState(),
	}
}

// Init initializes the game
func (sg *StandaloneGame) Init() error {
	return sg.state.StartNewGame()
}

// GetState returns the current game state
func (sg *StandaloneGame) GetState() *game.State {
	return sg.state
}

// MakeMove makes a move for the specified player
func (sg *StandaloneGame) MakeMove(playerID int, domino game.Domino, side string) error {
	if sg.state.CurrentPlayer != playerID {
		return fmt.Errorf("not player %d's turn", playerID)
	}
	return sg.state.MakeMove(domino, side)
}

// PassTurn allows a player to pass
func (sg *StandaloneGame) PassTurn(playerID int) error {
	if sg.state.CurrentPlayer != playerID {
		return fmt.Errorf("not player %d's turn", playerID)
	}
	return sg.state.PassTurn()
}

// SimulateTurn simulates a bot turn
func (sg *StandaloneGame) SimulateTurn() error {
	currentPlayer := sg.state.GetCurrentPlayer()
	if !currentPlayer.IsBot() {
		return fmt.Errorf("current player is not a bot")
	}

	// Create bot AI and make move
	botAI := game.NewBotAI(currentPlayer, sg.state)
	domino, side, shouldPass := botAI.MakeMove()

	if shouldPass {
		return sg.state.PassTurn()
	}

	if domino != nil {
		return sg.state.MakeMove(*domino, side)
	}

	return nil
}

// Reset resets the game
func (sg *StandaloneGame) Reset() {
	sg.state.Reset()
}