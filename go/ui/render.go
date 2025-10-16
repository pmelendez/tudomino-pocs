package ui

import (
	"fmt"
	"image/color"
	"math"
	"tudomino/game"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// Domino dimensions
	DominoWidth  = 60
	DominoHeight = 120

	// Board layout
	BoardCenterX = 640
	BoardCenterY = 300
	BoardMargin  = 100

	// Player hand layout
	HandY       = 600
	HandSpacing = 70

	// Colors
	DominoColor     = color.RGBA{240, 235, 210, 255} // Cream color
	PipColor        = color.RGBA{50, 50, 50, 255}    // Dark gray
	BorderColor     = color.RGBA{100, 100, 100, 255} // Gray border
	HighlightColor  = color.RGBA{100, 200, 100, 255} // Green highlight
	BackgroundColor = color.RGBA{34, 139, 34, 255}   // Forest green
	TextColor       = color.RGBA{255, 255, 255, 255} // White text
)

// DominoRenderer handles rendering domino graphics
type DominoRenderer struct {
	dominoImages map[string]*ebiten.Image // Cache of domino images
}

// NewDominoRenderer creates a new domino renderer
func NewDominoRenderer() *DominoRenderer {
	return &DominoRenderer{
		dominoImages: make(map[string]*ebiten.Image),
	}
}

// GetDominoImage returns a cached domino image or creates it if needed
func (dr *DominoRenderer) GetDominoImage(domino game.Domino) *ebiten.Image {
	key := fmt.Sprintf("%d-%d", domino.Left, domino.Right)

	if img, exists := dr.dominoImages[key]; exists {
		return img
	}

	// Create new domino image
	img := dr.createDominoImage(domino)
	dr.dominoImages[key] = img
	return img
}

// createDominoImage generates a domino image using vector graphics
func (dr *DominoRenderer) createDominoImage(domino game.Domino) *ebiten.Image {
	img := ebiten.NewImage(DominoWidth, DominoHeight)

	// Draw domino background with rounded corners
	vector.DrawFilledRect(img, 2, 2, DominoWidth-4, DominoHeight-4, DominoColor, false)
	vector.StrokeRect(img, 2, 2, DominoWidth-4, DominoHeight-4, 2, BorderColor, false)

	// Draw center line
	vector.StrokeLine(img, 2, DominoHeight/2, DominoWidth-2, DominoHeight/2, 1, BorderColor, false)

	// Draw pips for top half (left value)
	dr.drawPips(img, domino.Left, 0, DominoHeight/2-2)

	// Draw pips for bottom half (right value)
	dr.drawPips(img, domino.Right, DominoHeight/2+2, DominoHeight-2)

	return img
}

// drawPips draws the pip pattern for a given value in the specified area
func (dr *DominoRenderer) drawPips(img *ebiten.Image, value int, topY, bottomY float32) {
	if value == 0 {
		return // No pips to draw
	}

	centerX := float32(DominoWidth / 2)
	centerY := (topY + bottomY) / 2
	quarterY := (bottomY - topY) / 4
	pipRadius := float32(4)

	switch value {
	case 1:
		// Center pip
		vector.DrawFilledCircle(img, centerX, centerY, pipRadius, PipColor, false)

	case 2:
		// Top-left and bottom-right
		vector.DrawFilledCircle(img, centerX-12, centerY-quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX+12, centerY+quarterY, pipRadius, PipColor, false)

	case 3:
		// Diagonal line
		vector.DrawFilledCircle(img, centerX-12, centerY-quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX, centerY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX+12, centerY+quarterY, pipRadius, PipColor, false)

	case 4:
		// Four corners
		vector.DrawFilledCircle(img, centerX-12, centerY-quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX+12, centerY-quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX-12, centerY+quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX+12, centerY+quarterY, pipRadius, PipColor, false)

	case 5:
		// Four corners plus center
		vector.DrawFilledCircle(img, centerX-12, centerY-quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX+12, centerY-quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX, centerY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX-12, centerY+quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX+12, centerY+quarterY, pipRadius, PipColor, false)

	case 6:
		// Two columns of three
		vector.DrawFilledCircle(img, centerX-12, centerY-quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX-12, centerY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX-12, centerY+quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX+12, centerY-quarterY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX+12, centerY, pipRadius, PipColor, false)
		vector.DrawFilledCircle(img, centerX+12, centerY+quarterY, pipRadius, PipColor, false)
	}
}

// Renderer handles all game rendering
type Renderer struct {
	dominoRenderer *DominoRenderer
	playerImage    *ebiten.Image
	botImage       *ebiten.Image
}

// NewRenderer creates a new renderer
func NewRenderer() *Renderer {
	r := &Renderer{
		dominoRenderer: NewDominoRenderer(),
	}

	// Load player images (using placeholder for now)
	r.playerImage = ebiten.NewImage(32, 32)
	r.playerImage.Fill(color.RGBA{0, 0, 255, 255}) // Blue for human player

	r.botImage = ebiten.NewImage(32, 32)
	r.botImage.Fill(color.RGBA{255, 0, 0, 255}) // Red for bots

	return r
}

// Render draws the entire game state to the screen
func (r *Renderer) Render(screen *ebiten.Image, gameState *game.State, hoveredDomino *game.Domino, hoveredSide string) {
	// Clear screen with background color
	screen.Fill(BackgroundColor)

	// Render game board
	r.renderBoard(screen, gameState)

	// Render players
	r.renderPlayers(screen, gameState)

	// Render human player's hand
	r.renderHumanHand(screen, gameState, hoveredDomino)

	// Render UI elements
	r.renderUI(screen, gameState)

	// Render valid move highlights if hovering
	if hoveredDomino != nil && hoveredSide != "" {
		r.renderMovePreview(screen, gameState, *hoveredDomino, hoveredSide)
	}
}

// renderBoard draws the domino chain on the board
func (r *Renderer) renderBoard(screen *ebiten.Image, gameState *game.State) {
	if len(gameState.Board.Dominoes) == 0 {
		// Draw placeholder for first domino
		vector.StrokeRect(screen, BoardCenterX-DominoWidth/2, BoardCenterY-DominoHeight/2,
			DominoWidth, DominoHeight, 2, color.RGBA{255, 255, 255, 100}, false)
		ebitenutil.DebugPrintAt(screen, "Double-6\nstarts here", BoardCenterX-35, BoardCenterY-10)
		return
	}

	// Calculate positions for domino chain
	positions := r.calculateBoardPositions(gameState.Board.Dominoes)

	// Render each domino
	for i, placedDomino := range gameState.Board.Dominoes {
		pos := positions[i]
		dominoImg := r.dominoRenderer.GetDominoImage(placedDomino.Domino)

		opts := &ebiten.DrawImageOptions{}

		// Apply rotation if needed
		if pos.Rotated {
			opts.GeoM.Translate(-DominoWidth/2, -DominoHeight/2)
			opts.GeoM.Rotate(math.Pi / 2)
			opts.GeoM.Translate(DominoHeight/2, DominoWidth/2)
		}

		opts.GeoM.Translate(pos.X, pos.Y)
		screen.DrawImage(dominoImg, opts)
	}

	// Show board ends
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Left: %d", gameState.Board.LeftEnd), 10, 250)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Right: %d", gameState.Board.RightEnd), 10, 270)
}

// DominoPosition represents the position and orientation of a domino on the board
type DominoPosition struct {
	X       float64
	Y       float64
	Rotated bool
}

// calculateBoardPositions determines where each domino should be positioned on the board
func (r *Renderer) calculateBoardPositions(dominoes []game.PlacedDomino) []DominoPosition {
	positions := make([]DominoPosition, len(dominoes))

	if len(dominoes) == 0 {
		return positions
	}

	// Start with the first domino in the center
	positions[0] = DominoPosition{
		X:       BoardCenterX - DominoWidth/2,
		Y:       BoardCenterY - DominoHeight/2,
		Rotated: false,
	}

	// Layout subsequent dominoes in a simple chain
	currentX := float64(BoardCenterX)
	currentY := float64(BoardCenterY)

	for i := 1; i < len(dominoes); i++ {
		placed := dominoes[i]

		if placed.Side == "left" {
			// Place to the left
			currentX -= DominoWidth + 5
			positions[i] = DominoPosition{
				X:       currentX - DominoWidth/2,
				Y:       currentY - DominoHeight/2,
				Rotated: false,
			}
		} else {
			// Place to the right
			currentX += DominoWidth + 5
			positions[i] = DominoPosition{
				X:       currentX - DominoWidth/2,
				Y:       currentY - DominoHeight/2,
				Rotated: false,
			}
		}
	}

	return positions
}

// renderPlayers draws the player information around the board
func (r *Renderer) renderPlayers(screen *ebiten.Image, gameState *game.State) {
	positions := []struct{ x, y int }{
		{640, 650}, // Bottom (human)
		{50, 350},  // Left
		{640, 50},  // Top
		{1200, 350}, // Right
	}

	for _, player := range gameState.Players {
		pos := positions[player.Position]

		// Draw player image
		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Translate(float64(pos.x-16), float64(pos.y-16))

		if player.IsBot() {
			screen.DrawImage(r.botImage, opts)
		} else {
			screen.DrawImage(r.playerImage, opts)
		}

		// Highlight current player
		if player.ID == gameState.CurrentPlayer {
			vector.StrokeRect(screen, float32(pos.x-20), float32(pos.y-20), 40, 40, 3, HighlightColor, false)
		}

		// Draw player info
		info := fmt.Sprintf("%s\nTeam %d\n%d dominoes", player.Name, player.Team, player.HandCount())
		if player.IsOut {
			info += "\n(OUT)"
		}

		ebitenutil.DebugPrintAt(screen, info, pos.x-30, pos.y+25)
	}
}

// renderHumanHand draws the human player's dominoes at the bottom of the screen
func (r *Renderer) renderHumanHand(screen *ebiten.Image, gameState *game.State, hoveredDomino *game.Domino) {
	human := gameState.Players[0] // Human is always player 0

	startX := 640 - (len(human.Hand)*HandSpacing)/2

	for i, domino := range human.Hand {
		x := startX + i*HandSpacing
		y := HandY

		dominoImg := r.dominoRenderer.GetDominoImage(domino)
		opts := &ebiten.DrawImageOptions{}
		opts.GeoM.Translate(float64(x-DominoWidth/2), float64(y-DominoHeight/2))

		// Highlight if hovered
		if hoveredDomino != nil && *hoveredDomino == domino {
			vector.StrokeRect(screen, float32(x-DominoWidth/2-2), float32(y-DominoHeight/2-2),
				DominoWidth+4, DominoHeight+4, 3, HighlightColor, false)
		}

		screen.DrawImage(dominoImg, opts)
	}
}

// renderUI draws the game interface elements
func (r *Renderer) renderUI(screen *ebiten.Image, gameState *game.State) {
	// Team scores
	scoreText := fmt.Sprintf("TUDOMINO GAME\n\nTeam 0: %d points\nTeam 1: %d points\n\nGame %d",
		gameState.TeamScores[0], gameState.TeamScores[1], gameState.GameNumber)

	if gameState.TieCarryover > 0 {
		scoreText += fmt.Sprintf("\nNext game worth: %d points", 1+gameState.TieCarryover)
	}

	ebitenutil.DebugPrintAt(screen, scoreText, 10, 10)

	// Game log
	logY := 400
	ebitenutil.DebugPrintAt(screen, "RECENT EVENTS:", 10, logY)
	for i, event := range gameState.GameLog {
		if i >= 8 { // Limit displayed events
			break
		}
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("• %s", event), 10, logY+20+i*15)
	}

	// Current player indication
	currentPlayer := gameState.GetCurrentPlayer()
	turnText := fmt.Sprintf("Current turn: %s", currentPlayer.Name)
	if currentPlayer.IsBot() {
		turnText += " (thinking...)"
	}
	ebitenutil.DebugPrintAt(screen, turnText, 10, 200)

	// Game completion message
	if gameState.IsComplete {
		winText := fmt.Sprintf("MATCH COMPLETE!\nTeam %d WINS!", gameState.Winner)
		ebitenutil.DebugPrintAt(screen, winText, 640-60, 100)
	}
}

// renderMovePreview shows where a domino would be placed
func (r *Renderer) renderMovePreview(screen *ebiten.Image, gameState *game.State, domino game.Domino, side string) {
	// Simple preview - just highlight the board end
	var x, y float32

	if side == "left" {
		x = BoardCenterX - 150
		y = BoardCenterY
	} else {
		x = BoardCenterX + 150
		y = BoardCenterY
	}

	vector.DrawFilledRect(screen, x-5, y-5, 10, 10, HighlightColor, false)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Place %s here", domino.String()), int(x)-40, int(y)+20)
}