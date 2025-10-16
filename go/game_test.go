package main

import (
	"testing"
	"tudomino/game"
)

func TestCoreGameLogic(t *testing.T) {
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

func TestDomino(t *testing.T) {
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

func TestDominSet(t *testing.T) {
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

func TestGamePlay(t *testing.T) {
	// Test actual gameplay
	state := game.NewState()
	err := state.StartNewGame()
	if err != nil {
		t.Fatalf("Failed to start game: %v", err)
	}

	// First move must be double-6
	currentPlayer := state.GetCurrentPlayer()
	double6 := game.NewDomino(6, 6)

	if !currentPlayer.HasDomino(double6) {
		t.Fatal("Starting player should have double-6")
	}

	// Make the first move
	err = state.MakeMove(double6, "left")
	if err != nil {
		t.Fatalf("Failed to make first move: %v", err)
	}

	// Verify board state
	if len(state.Board.Dominoes) != 1 {
		t.Errorf("Board should have 1 domino, got %d", len(state.Board.Dominoes))
	}

	if state.Board.LeftEnd != 6 || state.Board.RightEnd != 6 {
		t.Errorf("Board ends should be 6|6, got %d|%d", state.Board.LeftEnd, state.Board.RightEnd)
	}

	// Verify player no longer has double-6
	if currentPlayer.HasDomino(double6) {
		t.Error("Player should no longer have double-6 after playing it")
	}

	// Verify turn advanced
	if state.CurrentPlayer == currentPlayer.ID {
		t.Error("Turn should have advanced to next player")
	}

	t.Logf("Successfully played first move. Board: %d|%d", state.Board.LeftEnd, state.Board.RightEnd)
}

func TestBotBehavior(t *testing.T) {
	// Test bot AI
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

	// Test that bot can make decisions
	delay := botAI.GetMoveDelay()
	if delay.Seconds() != 1.0 {
		t.Errorf("Expected 1 second delay, got %v", delay)
	}

	t.Logf("Bot AI test completed for %s", botPlayer.Name)
}

func TestGameSummary(t *testing.T) {
	// Test game state summary
	state := game.NewState()
	state.StartNewGame()

	summary := state.GetGameSummary()

	// Check summary structure
	if summary["gameNumber"] != 1 {
		t.Errorf("Expected game number 1, got %v", summary["gameNumber"])
	}

	if len(summary["teamScores"].([]int)) != 2 {
		t.Error("Expected 2 team scores")
	}

	players := summary["players"].([]map[string]interface{})
	if len(players) != 4 {
		t.Errorf("Expected 4 players in summary, got %d", len(players))
	}

	t.Logf("Game summary test completed")
}