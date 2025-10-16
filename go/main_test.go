package main

import (
	"testing"
	"tudomino/game"
)

func TestGameLogic(t *testing.T) {
	// Test basic game functionality without GUI
	state := game.NewState()

	// Start a new game
	err := state.StartNewGame()
	if err != nil {
		t.Fatalf("Failed to start new game: %v", err)
	}

	// Verify initial state
	if len(state.Players) != 4 {
		t.Errorf("Expected 4 players, got %d", len(state.Players))
	}

	// Verify each player has 7 dominoes
	for i, player := range state.Players {
		if player.HandCount() != 7 {
			t.Errorf("Player %d has %d dominoes, expected 7", i, player.HandCount())
		}
	}

	// Verify team assignments
	if state.Players[0].Team != 0 || state.Players[2].Team != 0 {
		t.Error("Players 0 and 2 should be on team 0")
	}
	if state.Players[1].Team != 1 || state.Players[3].Team != 1 {
		t.Error("Players 1 and 3 should be on team 1")
	}

	// Verify starting player has double-6
	startingPlayer := state.Players[state.CurrentPlayer]
	if !startingPlayer.HasDouble6() {
		t.Error("Starting player should have double-6")
	}

	t.Logf("Game initialized successfully. Starting player: %s", startingPlayer.Name)
}

func TestDominoLogic(t *testing.T) {
	// Test domino creation and functionality
	domino := game.NewDomino(3, 5)

	if domino.Left != 3 || domino.Right != 5 {
		t.Errorf("Domino values incorrect: got %d|%d, expected 3|5", domino.Left, domino.Right)
	}

	if domino.Value() != 8 {
		t.Errorf("Domino value incorrect: got %d, expected 8", domino.Value())
	}

	if domino.IsDouble() {
		t.Error("Domino 3|5 should not be a double")
	}

	// Test double domino
	double6 := game.NewDomino(6, 6)
	if !double6.IsDouble() {
		t.Error("Domino 6|6 should be a double")
	}

	// Test connections
	if !domino.CanConnect(3) {
		t.Error("Domino 3|5 should connect to pip 3")
	}

	if !domino.CanConnect(5) {
		t.Error("Domino 3|5 should connect to pip 5")
	}

	if domino.CanConnect(2) {
		t.Error("Domino 3|5 should not connect to pip 2")
	}
}

func TestDominoSet(t *testing.T) {
	// Test domino set functionality
	set := game.NewFullSet()

	if len(set) != 28 {
		t.Errorf("Full set should have 28 dominoes, got %d", len(set))
	}

	// Test dealing
	hand := set.Deal(7)
	if len(hand) != 7 {
		t.Errorf("Dealt hand should have 7 dominoes, got %d", len(hand))
	}

	if len(set) != 21 {
		t.Errorf("Set should have 21 dominoes after dealing 7, got %d", len(set))
	}

	// Test contains
	if !hand.Contains(hand[0]) {
		t.Error("Hand should contain its own dominoes")
	}

	// Test remove
	removed := hand.Remove(hand[0])
	if !removed {
		t.Error("Should be able to remove domino from hand")
	}

	if len(hand) != 6 {
		t.Errorf("Hand should have 6 dominoes after removal, got %d", len(hand))
	}
}

func TestGameRules(t *testing.T) {
	// Test game rules
	rules := game.NewGameRules()

	// Create a test game state
	state := game.NewState()
	state.StartNewGame()

	currentPlayer := state.GetCurrentPlayer()

	// Test that first move must be double-6
	double6 := game.NewDomino(6, 6)
	if !currentPlayer.HasDomino(double6) {
		t.Skip("Current player doesn't have double-6 for this test")
	}

	err := rules.ValidateMove(state, currentPlayer, double6, "left")
	if err != nil {
		t.Errorf("Double-6 should be valid first move: %v", err)
	}

	// Test invalid first move
	invalidFirst := game.NewDomino(3, 4)
	if currentPlayer.HasDomino(invalidFirst) {
		err = rules.ValidateMove(state, currentPlayer, invalidFirst, "left")
		if err == nil {
			t.Error("Non-double-6 should not be valid first move")
		}
	}
}

func TestBotAI(t *testing.T) {
	// Test bot AI functionality
	state := game.NewState()
	state.StartNewGame()

	// Find a bot player
	var botPlayer *game.Player
	for _, player := range state.Players {
		if player.IsBot() {
			botPlayer = player
			break
		}
	}

	if botPlayer == nil {
		t.Fatal("No bot players found")
	}

	// Create bot AI
	botAI := game.NewBotAI(botPlayer, state)

	// Test delay
	delay := botAI.GetMoveDelay()
	if delay.Seconds() != 1.0 {
		t.Errorf("Expected 1 second delay, got %v", delay)
	}

	t.Logf("Bot AI test completed for %s", botPlayer.Name)
}

func TestMatchFlow(t *testing.T) {
	// Test a simplified match flow
	state := game.NewState()
	state.StartNewGame()

	initialGameNumber := state.GameNumber
	if initialGameNumber != 1 {
		t.Errorf("Initial game number should be 1, got %d", initialGameNumber)
	}

	// Test team scores
	if len(state.TeamScores) != 2 {
		t.Errorf("Should have 2 team scores, got %d", len(state.TeamScores))
	}

	if state.TeamScores[0] != 0 || state.TeamScores[1] != 0 {
		t.Error("Initial team scores should be 0")
	}

	// Test game completion check
	complete, winner := state.Rules.IsGameComplete(state.TeamScores)
	if complete {
		t.Error("Game should not be complete with 0-0 score")
	}

	// Test with winning score
	state.TeamScores[0] = 6
	complete, winner = state.Rules.IsGameComplete(state.TeamScores)
	if !complete || winner != 0 {
		t.Error("Game should be complete with team 0 having 6 points")
	}

	t.Logf("Match flow test completed successfully")
}