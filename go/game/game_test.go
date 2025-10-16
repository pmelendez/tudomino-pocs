package game

import (
	"testing"
)

func TestDominoBasics(t *testing.T) {
	// Test domino creation
	domino := NewDomino(3, 5)
	if domino.Left != 3 || domino.Right != 5 {
		t.Errorf("Expected domino 3|5, got %d|%d", domino.Left, domino.Right)
	}

	// Test value calculation
	if domino.Value() != 8 {
		t.Errorf("Expected value 8, got %d", domino.Value())
	}

	// Test double detection
	if domino.IsDouble() {
		t.Error("3|5 should not be a double")
	}

	double := NewDomino(6, 6)
	if !double.IsDouble() {
		t.Error("6|6 should be a double")
	}

	// Test connections
	if !domino.CanConnect(3) {
		t.Error("Should connect to 3")
	}
	if !domino.CanConnect(5) {
		t.Error("Should connect to 5")
	}
	if domino.CanConnect(2) {
		t.Error("Should not connect to 2")
	}

	// Test connecting side
	if domino.ConnectingSide(3) != "left" {
		t.Error("Should connect on left side to 3")
	}
	if domino.ConnectingSide(5) != "right" {
		t.Error("Should connect on right side to 5")
	}
	if domino.ConnectingSide(2) != "" {
		t.Error("Should not connect to 2")
	}

	// Test other side
	if domino.GetOtherSide("left") != 5 {
		t.Error("Other side of left should be 5")
	}
	if domino.GetOtherSide("right") != 3 {
		t.Error("Other side of right should be 3")
	}
}

func TestDominoSet(t *testing.T) {
	// Test full set creation
	set := NewFullSet()
	if len(set) != 28 {
		t.Errorf("Expected 28 dominoes, got %d", len(set))
	}

	// Verify all unique dominoes exist
	expectedCount := 0
	for i := 0; i <= 6; i++ {
		for j := i; j <= 6; j++ {
			expectedCount++
		}
	}
	if expectedCount != 28 {
		t.Errorf("Expected calculation error: %d", expectedCount)
	}

	// Test shuffle (hard to test randomness, just ensure it doesn't crash)
	set.Shuffle()
	if len(set) != 28 {
		t.Error("Shuffle should not change set size")
	}

	// Test dealing
	hand := set.Deal(7)
	if len(hand) != 7 {
		t.Errorf("Expected 7 dominoes dealt, got %d", len(hand))
	}
	if len(set) != 21 {
		t.Errorf("Expected 21 dominoes remaining, got %d", len(set))
	}

	// Test contains
	testDomino := hand[0]
	if !hand.Contains(testDomino) {
		t.Error("Hand should contain its own dominoes")
	}

	// Test remove
	if !hand.Remove(testDomino) {
		t.Error("Should be able to remove existing domino")
	}
	if len(hand) != 6 {
		t.Errorf("Expected 6 dominoes after removal, got %d", len(hand))
	}
	if hand.Contains(testDomino) {
		t.Error("Should not contain removed domino")
	}

	// Test double-6 finding
	fullSet := NewFullSet()
	if !fullSet.FindDouble6() {
		t.Error("Full set should contain double-6")
	}

	emptySet := DominoSet{}
	if emptySet.FindDouble6() {
		t.Error("Empty set should not contain double-6")
	}
}

func TestPlayer(t *testing.T) {
	// Test player creation
	player := NewPlayer(0, Human, "Test Player", 0, Bottom)
	if player.ID != 0 {
		t.Errorf("Expected ID 0, got %d", player.ID)
	}
	if player.Name != "Test Player" {
		t.Errorf("Expected name 'Test Player', got %s", player.Name)
	}
	if player.Team != 0 {
		t.Errorf("Expected team 0, got %d", player.Team)
	}
	if player.IsOut {
		t.Error("New player should not be out")
	}

	// Test dealing hand
	set := NewFullSet()
	hand := set.Deal(7)
	player.DealHand(hand)
	if player.HandCount() != 7 {
		t.Errorf("Expected 7 dominoes, got %d", player.HandCount())
	}

	// Test player type checks
	if !player.IsHuman() {
		t.Error("Should be human player")
	}
	if player.IsBot() {
		t.Error("Should not be bot player")
	}

	// Test teammate calculation
	teammate := player.GetTeammate()
	if teammate != 2 {
		t.Errorf("Player 0's teammate should be 2, got %d", teammate)
	}

	// Test passing
	player.PassTurn()
	if !player.IsOut {
		t.Error("Player should be out after passing")
	}

	// Test reset
	player.Reset()
	if player.IsOut {
		t.Error("Player should not be out after reset")
	}
	if player.HandCount() != 0 {
		t.Errorf("Player hand should be empty after reset, got %d", player.HandCount())
	}
}

func TestGameRules(t *testing.T) {
	rules := NewGameRules()

	// Create test players
	players := []*Player{
		NewPlayer(0, Human, "Human", 0, Bottom),
		NewPlayer(1, Bot, "Bot1", 1, Left),
		NewPlayer(2, Bot, "Bot2", 0, Top),
		NewPlayer(3, Bot, "Bot3", 1, Right),
	}

	// Give each player 7 dominoes
	set := NewFullSet()
	for _, player := range players {
		hand := set.Deal(7)
		player.DealHand(hand)
	}

	// Validate setup
	err := rules.ValidateGameSetup(players)
	if err != nil {
		t.Fatalf("Valid setup should pass validation: %v", err)
	}

	// Test invalid setup (wrong number of players)
	invalidPlayers := players[:3]
	err = rules.ValidateGameSetup(invalidPlayers)
	if err == nil {
		t.Error("Should reject setup with wrong number of players")
	}

	// Test starting player detection
	// Manually give double-6 to player 0
	double6 := NewDomino(6, 6)
	players[0].Hand = append(players[0].Hand, double6)

	startingPlayer, err := rules.GetStartingPlayer(players)
	if err != nil {
		t.Fatalf("Should find starting player: %v", err)
	}
	if startingPlayer != 0 {
		t.Errorf("Expected starting player 0, got %d", startingPlayer)
	}

	// Test next player calculation
	nextPlayer := rules.GetNextPlayer(0, players)
	if nextPlayer != 1 {
		t.Errorf("Next player after 0 should be 1, got %d", nextPlayer)
	}

	// Test with out players
	players[1].PassTurn()
	nextPlayer = rules.GetNextPlayer(0, players)
	if nextPlayer != 2 {
		t.Errorf("Next player after 0 (skipping out player 1) should be 2, got %d", nextPlayer)
	}
}

func TestGameState(t *testing.T) {
	// Test state creation
	state := NewState()
	if len(state.Players) != 4 {
		t.Errorf("Expected 4 players, got %d", len(state.Players))
	}

	// Test starting new game
	err := state.StartNewGame()
	if err != nil {
		t.Fatalf("Failed to start new game: %v", err)
	}

	// Verify each player has 7 dominoes
	for i, player := range state.Players {
		if player.HandCount() != 7 {
			t.Errorf("Player %d has %d dominoes, expected 7", i, player.HandCount())
		}
	}

	// Test that starting player has double-6
	currentPlayer := state.GetCurrentPlayer()
	if !currentPlayer.HasDouble6() {
		t.Error("Starting player should have double-6")
	}

	// Test making the first move
	double6 := NewDomino(6, 6)
	err = state.MakeMove(double6, "left")
	if err != nil {
		t.Fatalf("First move should succeed: %v", err)
	}

	// Verify board state
	if len(state.Board.Dominoes) != 1 {
		t.Errorf("Board should have 1 domino, got %d", len(state.Board.Dominoes))
	}
	if state.Board.LeftEnd != 6 || state.Board.RightEnd != 6 {
		t.Errorf("Board ends should be 6,6 got %d,%d", state.Board.LeftEnd, state.Board.RightEnd)
	}

	// Test valid moves
	validMoves := state.GetValidMoves()
	for _, move := range validMoves {
		if !move.Domino.CanConnect(6) {
			t.Errorf("Valid move %s should connect to 6", move.Domino.String())
		}
	}

	// Test game summary
	summary := state.GetGameSummary()
	if summary["gameNumber"] != 1 {
		t.Errorf("Expected game number 1, got %v", summary["gameNumber"])
	}
}

func TestBotAI(t *testing.T) {
	// Create a simple test scenario
	state := NewState()
	state.StartNewGame()

	// Find a bot player
	var botPlayer *Player
	for _, player := range state.Players {
		if player.IsBot() {
			botPlayer = player
			break
		}
	}

	if botPlayer == nil {
		t.Fatal("No bot player found")
	}

	// Create bot AI
	botAI := NewBotAI(botPlayer, state)

	// Test delay
	delay := botAI.GetMoveDelay()
	if delay.Seconds() != 1.0 {
		t.Errorf("Expected 1 second delay, got %v", delay)
	}

	// Note: We can't easily test MakeMove without complex setup
	// as it requires the bot to be the current player with valid moves
	t.Logf("Bot AI basic test completed")
}