package ui

import (
	"fmt"
	"tudomino/game"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// InputHandler manages user input for the game
type InputHandler struct {
	lastMouseX     int
	lastMouseY     int
	hoveredDomino  *game.Domino
	hoveredSide    string
	selectedDomino *game.Domino
}

// NewInputHandler creates a new input handler
func NewInputHandler() *InputHandler {
	return &InputHandler{}
}

// Update processes input for the current frame
func (ih *InputHandler) Update(gameState *game.State) error {
	// Only process input if it's the human player's turn
	currentPlayer := gameState.GetCurrentPlayer()
	if currentPlayer.IsBot() {
		ih.hoveredDomino = nil
		ih.hoveredSide = ""
		ih.selectedDomino = nil
		return nil
	}

	// Get mouse position
	mouseX, mouseY := ebiten.CursorPosition()
	ih.lastMouseX = mouseX
	ih.lastMouseY = mouseY

	// Update hover state
	ih.updateHover(gameState, mouseX, mouseY)

	// Handle mouse clicks
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return ih.handleClick(gameState, mouseX, mouseY)
	}

	// Handle keyboard input for debugging/testing
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) && !currentPlayer.CanPlay(gameState.Board.LeftEnd, gameState.Board.RightEnd) {
		// Allow spacebar to pass if no valid moves
		return gameState.PassTurn()
	}

	return nil
}

// updateHover updates which domino and side is being hovered
func (ih *InputHandler) updateHover(gameState *game.State, mouseX, mouseY int) {
	ih.hoveredDomino = nil
	ih.hoveredSide = ""

	human := gameState.Players[0] // Human is always player 0

	// Check if hovering over a domino in the hand
	dominoHovered := ih.getDominoAt(human.Hand, mouseX, mouseY)
	if dominoHovered != nil {
		ih.hoveredDomino = dominoHovered

		// Determine which side this domino can be played on
		validMoves := gameState.GetValidMoves()
		for _, move := range validMoves {
			if move.Domino == *dominoHovered {
				ih.hoveredSide = move.Side
				break
			}
		}
	}
}

// getDominoAt returns the domino at the given screen coordinates, or nil if none
func (ih *InputHandler) getDominoAt(hand game.DominoSet, mouseX, mouseY int) *game.Domino {
	startX := 640 - (len(hand)*HandSpacing)/2

	for i, domino := range hand {
		x := startX + i*HandSpacing
		y := HandY

		// Check if mouse is within domino bounds
		if mouseX >= x-DominoWidth/2 && mouseX <= x+DominoWidth/2 &&
			mouseY >= y-DominoHeight/2 && mouseY <= y+DominoHeight/2 {
			return &domino
		}
	}

	return nil
}

// handleClick processes a mouse click
func (ih *InputHandler) handleClick(gameState *game.State, mouseX, mouseY int) error {
	human := gameState.Players[0] // Human is always player 0

	// Check if clicking on a domino in hand
	clickedDomino := ih.getDominoAt(human.Hand, mouseX, mouseY)
	if clickedDomino != nil {
		// Try to play this domino
		return ih.attemptPlay(gameState, *clickedDomino)
	}

	// Check if clicking on board areas for side selection
	if ih.selectedDomino != nil {
		side := ih.getBoardSideAt(gameState, mouseX, mouseY)
		if side != "" {
			err := gameState.MakeMove(*ih.selectedDomino, side)
			ih.selectedDomino = nil // Clear selection after attempt
			return err
		}
	}

	// Check if clicking pass button area (bottom right corner)
	if mouseX > 1100 && mouseY > 600 {
		if !human.CanPlay(gameState.Board.LeftEnd, gameState.Board.RightEnd) {
			return gameState.PassTurn()
		}
	}

	return nil
}

// attemptPlay attempts to play the given domino
func (ih *InputHandler) attemptPlay(gameState *game.State, domino game.Domino) error {
	validMoves := gameState.GetValidMoves()

	// Find all valid moves for this domino
	var possibleSides []string
	for _, move := range validMoves {
		if move.Domino == domino {
			possibleSides = append(possibleSides, move.Side)
		}
	}

	if len(possibleSides) == 0 {
		// Invalid domino
		gameState.AddToLog(fmt.Sprintf("Cannot play %s - no valid moves", domino.String()))
		return nil
	}

	if len(possibleSides) == 1 {
		// Only one option, play it immediately
		return gameState.MakeMove(domino, possibleSides[0])
	}

	// Multiple options - need side selection
	ih.selectedDomino = &domino
	gameState.AddToLog(fmt.Sprintf("Selected %s - click left or right side of board", domino.String()))
	return nil
}

// getBoardSideAt determines which side of the board was clicked
func (ih *InputHandler) getBoardSideAt(gameState *game.State, mouseX, mouseY int) string {
	// Simple implementation - left half vs right half of screen
	if mouseX < 640 {
		return "left"
	} else if mouseX > 640 {
		return "right"
	}
	return ""
}

// GetHoveredDomino returns the currently hovered domino
func (ih *InputHandler) GetHoveredDomino() *game.Domino {
	return ih.hoveredDomino
}

// GetHoveredSide returns the side that would be played for the hovered domino
func (ih *InputHandler) GetHoveredSide() string {
	return ih.hoveredSide
}

// GetSelectedDomino returns the currently selected domino (waiting for side selection)
func (ih *InputHandler) GetSelectedDomino() *game.Domino {
	return ih.selectedDomino
}

// IsWaitingForSideSelection returns true if a domino is selected and waiting for side selection
func (ih *InputHandler) IsWaitingForSideSelection() bool {
	return ih.selectedDomino != nil
}

// ClearSelection clears any domino selection
func (ih *InputHandler) ClearSelection() {
	ih.selectedDomino = nil
}

// GetDebugInfo returns debug information about the current input state
func (ih *InputHandler) GetDebugInfo() string {
	info := fmt.Sprintf("Mouse: (%d, %d)", ih.lastMouseX, ih.lastMouseY)

	if ih.hoveredDomino != nil {
		info += fmt.Sprintf("\nHovered: %s (%s)", ih.hoveredDomino.String(), ih.hoveredSide)
	}

	if ih.selectedDomino != nil {
		info += fmt.Sprintf("\nSelected: %s (click board side)", ih.selectedDomino.String())
	}

	return info
}