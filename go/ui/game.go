package ui

import (
	"fmt"
	"time"
	"tudomino/game"

	"github.com/hajimehoshi/ebiten/v2"
)

// Game implements the ebiten.Game interface
type Game struct {
	state         *game.State
	renderer      *Renderer
	inputHandler  *InputHandler
	botTimers     map[int]time.Time // Track when each bot should make their move
	initialized   bool
	lastBotUpdate time.Time
}

// NewGame creates a new game instance
func NewGame() *Game {
	return &Game{
		state:        game.NewState(),
		renderer:     NewRenderer(),
		inputHandler: NewInputHandler(),
		botTimers:    make(map[int]time.Time),
		initialized:  false,
	}
}

// Init initializes the game
func (g *Game) Init() error {
	if g.initialized {
		return nil
	}

	// Start the first game
	if err := g.state.StartNewGame(); err != nil {
		return fmt.Errorf("failed to start new game: %w", err)
	}

	g.initialized = true
	g.lastBotUpdate = time.Now()

	return nil
}

// Update updates the game logic (called 60 times per second)
func (g *Game) Update() error {
	if !g.initialized {
		if err := g.Init(); err != nil {
			return err
		}
	}

	// Handle input
	if err := g.inputHandler.Update(g.state); err != nil {
		g.state.AddToLog(fmt.Sprintf("Error: %s", err.Error()))
	}

	// Handle bot AI
	if err := g.updateBots(); err != nil {
		g.state.AddToLog(fmt.Sprintf("Bot Error: %s", err.Error()))
	}

	// Check if we need to start a new game after a game ends
	if g.shouldStartNewGame() {
		if err := g.state.StartNewGame(); err != nil {
			g.state.AddToLog(fmt.Sprintf("Failed to start new game: %s", err.Error()))
		}
	}

	return nil
}

// updateBots handles bot AI decisions
func (g *Game) updateBots() error {
	if g.state.IsComplete {
		return nil // Match is over
	}

	currentPlayer := g.state.GetCurrentPlayer()
	if !currentPlayer.IsBot() {
		return nil // Not a bot's turn
	}

	now := time.Now()

	// Check if we need to start the timer for this bot
	if _, exists := g.botTimers[currentPlayer.ID]; !exists {
		g.botTimers[currentPlayer.ID] = now.Add(1 * time.Second)
		return nil
	}

	// Check if enough time has passed for the bot to move
	if now.Before(g.botTimers[currentPlayer.ID]) {
		return nil // Still waiting
	}

	// Bot should make a move now
	delete(g.botTimers, currentPlayer.ID) // Clear the timer

	// Create bot AI and make a move
	botAI := game.NewBotAI(currentPlayer, g.state)
	domino, side, shouldPass := botAI.MakeMove()

	if shouldPass {
		return g.state.PassTurn()
	}

	if domino != nil {
		return g.state.MakeMove(*domino, side)
	}

	return nil
}

// shouldStartNewGame determines if we should automatically start a new game
func (g *Game) shouldStartNewGame() bool {
	// Don't auto-start if match is complete
	if g.state.IsComplete {
		return false
	}

	// Check if current game has ended but match continues
	if gameEnded, _, _ := g.state.Rules.CheckWinConditions(g.state); gameEnded {
		// Small delay before starting next game
		if time.Since(g.lastBotUpdate) > 3*time.Second {
			g.lastBotUpdate = time.Now()
			return true
		}
	}

	return false
}

// Draw renders the game (called every frame)
func (g *Game) Draw(screen *ebiten.Image) {
	if !g.initialized {
		// Show loading screen
		screen.Fill(BackgroundColor)
		return
	}

	// Get hover information from input handler
	hoveredDomino := g.inputHandler.GetHoveredDomino()
	hoveredSide := g.inputHandler.GetHoveredSide()

	// Render the game
	g.renderer.Render(screen, g.state, hoveredDomino, hoveredSide)

	// Show debug info if needed
	g.renderDebugInfo(screen)
}

// renderDebugInfo renders debugging information
func (g *Game) renderDebugInfo(screen *ebiten.Image) {
	debugY := 720 - 100

	// Input debug info
	if g.inputHandler.IsWaitingForSideSelection() {
		debugText := "Click LEFT or RIGHT side of board to place domino"
		debugText += "\nOr press SPACE to cancel"
		ebiten.DrawImage(screen, ebiten.NewImageFromImage(screen), &ebiten.DrawImageOptions{})
		// ebitenutil.DebugPrintAt(screen, debugText, 400, debugY)
	}

	// Bot timer info (for debugging)
	currentPlayer := g.state.GetCurrentPlayer()
	if currentPlayer.IsBot() {
		if timer, exists := g.botTimers[currentPlayer.ID]; exists {
			remaining := timer.Sub(time.Now())
			if remaining > 0 {
				// debugText := fmt.Sprintf("Bot thinking... %.1fs", remaining.Seconds())
				// ebitenutil.DebugPrintAt(screen, debugText, 400, debugY-20)
			}
		}
	}

	// Pass button for human player
	if !currentPlayer.IsBot() && !g.state.CanCurrentPlayerPlay() {
		// ebitenutil.DebugPrintAt(screen, "PASS (click here or press SPACE)", 1050, 620)
	}
}

// Layout returns the screen size
func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 1280, 720
}

// Reset resets the entire game
func (g *Game) Reset() {
	g.state.Reset()
	g.botTimers = make(map[int]time.Time)
	g.inputHandler.ClearSelection()
	g.initialized = false
}

// GetState returns the current game state (for external access)
func (g *Game) GetState() *game.State {
	return g.state
}

// MakeMove allows external control of moves (for MCP server)
func (g *Game) MakeMove(playerID int, domino game.Domino, side string) error {
	if g.state.CurrentPlayer != playerID {
		return fmt.Errorf("not player %d's turn", playerID)
	}

	return g.state.MakeMove(domino, side)
}

// PassTurn allows external control of passing (for MCP server)
func (g *Game) PassTurn(playerID int) error {
	if g.state.CurrentPlayer != playerID {
		return fmt.Errorf("not player %d's turn", playerID)
	}

	return g.state.PassTurn()
}

// SimulateTurn allows the current bot to make a move immediately (for MCP server)
func (g *Game) SimulateTurn() error {
	currentPlayer := g.state.GetCurrentPlayer()
	if !currentPlayer.IsBot() {
		return fmt.Errorf("current player is not a bot")
	}

	// Force bot to move immediately
	delete(g.botTimers, currentPlayer.ID)
	return g.updateBots()
}