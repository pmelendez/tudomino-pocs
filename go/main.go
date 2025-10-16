package main

import (
	"log"
	"os"
	"tudomino/mcp"
	"tudomino/ui"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	// Check command line arguments
	if len(os.Args) > 1 && os.Args[1] == "-mcp" {
		// Start MCP server mode
		log.Println("Starting TuDomino MCP Server...")
		mcp.StartServer()
	} else {
		// Start GUI mode
		log.Println("Starting TuDomino GUI...")
		runGUI()
	}
}

// runGUI starts the Ebitengine game window
func runGUI() {
	// Set window properties
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("TuDomino - Domino Game")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	// Create and initialize game
	game := ui.NewGame()
	if err := game.Init(); err != nil {
		log.Fatal("Failed to initialize game:", err)
	}

	// Run the game
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal("Game error:", err)
	}
}