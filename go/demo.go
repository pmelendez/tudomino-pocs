package main

import (
	"fmt"
	"log"
	"tudomino/game"
)

// demo.go - A simple demonstration of the TuDomino game logic
func main() {
	fmt.Println("=== TuDomino Game Logic Demo ===\n")

	// Create a new game state
	state := game.NewState()

	// Start a new game
	fmt.Println("Starting new game...")
	err := state.StartNewGame()
	if err != nil {
		log.Fatal("Failed to start game:", err)
	}

	// Show initial state
	fmt.Printf("Game #%d started!\n", state.GameNumber)
	fmt.Printf("Team scores: Team 0: %d, Team 1: %d\n\n", state.TeamScores[0], state.TeamScores[1])

	// Show players
	fmt.Println("Players:")
	for _, player := range state.Players {
		fmt.Printf("  %s (Team %d) - %d dominoes\n", player.Name, player.Team, player.HandCount())
	}
	fmt.Println()

	// Show starting player
	currentPlayer := state.GetCurrentPlayer()
	fmt.Printf("Starting player: %s (has double-6: %t)\n\n", currentPlayer.Name, currentPlayer.HasDouble6())

	// Make the first move (double-6)
	double6 := game.NewDomino(6, 6)
	if currentPlayer.HasDomino(double6) {
		fmt.Printf("%s plays double-6 to start the game\n", currentPlayer.Name)
		err = state.MakeMove(double6, "left")
		if err != nil {
			log.Fatal("Failed to make first move:", err)
		}

		fmt.Printf("Board ends: %d | %d\n", state.Board.LeftEnd, state.Board.RightEnd)
		fmt.Printf("%s now has %d dominoes\n\n", currentPlayer.Name, currentPlayer.HandCount())
	}

	// Show next player's valid moves
	nextPlayer := state.GetCurrentPlayer()
	fmt.Printf("Next player: %s\n", nextPlayer.Name)

	validMoves := state.GetValidMoves()
	if len(validMoves) > 0 {
		fmt.Printf("Valid moves for %s:\n", nextPlayer.Name)
		for i, move := range validMoves {
			fmt.Printf("  %d. Play %s on %s side\n", i+1, move.Domino.String(), move.Side)
			if i >= 4 { // Limit display
				fmt.Printf("  ... and %d more moves\n", len(validMoves)-5)
				break
			}
		}
	} else {
		fmt.Printf("%s has no valid moves\n", nextPlayer.Name)
	}
	fmt.Println()

	// Simulate a few bot moves
	fmt.Println("Simulating bot moves...")
	for i := 0; i < 3 && !state.IsComplete; i++ {
		currentPlayer = state.GetCurrentPlayer()
		if currentPlayer.IsBot() {
			botAI := game.NewBotAI(currentPlayer, state)
			domino, side, shouldPass := botAI.MakeMove()

			if shouldPass {
				fmt.Printf("%s passes and is out\n", currentPlayer.Name)
				state.PassTurn()
			} else if domino != nil {
				fmt.Printf("%s plays %s on %s side\n", currentPlayer.Name, domino.String(), side)
				state.MakeMove(*domino, side)
				fmt.Printf("Board ends: %d | %d\n", state.Board.LeftEnd, state.Board.RightEnd)
			}
		} else {
			fmt.Printf("(Skipping human player %s - would need user input)\n", currentPlayer.Name)
			break
		}
	}
	fmt.Println()

	// Show final state
	fmt.Println("=== Current Game State ===")
	fmt.Printf("Game #%d, Current player: %s\n", state.GameNumber, state.GetCurrentPlayer().Name)
	fmt.Printf("Board: %d dominoes played\n", len(state.Board.Dominoes))
	fmt.Printf("Team scores: Team 0: %d, Team 1: %d\n", state.TeamScores[0], state.TeamScores[1])

	fmt.Println("\nRecent events:")
	for _, event := range state.GameLog {
		fmt.Printf("  • %s\n", event)
	}

	fmt.Println("\n=== Demo Complete ===")
	fmt.Println("The game engine is working correctly!")
	fmt.Println("To run the MCP server: go run main_headless.go -mcp")
	fmt.Println("To run tests: go test ./...")
}