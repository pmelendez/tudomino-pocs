package game

import (
	"time"
)

// BotAI handles the artificial intelligence for bot players
type BotAI struct {
	player *Player
	game   *State
}

// NewBotAI creates a new bot AI for the given player
func NewBotAI(player *Player, gameState *State) *BotAI {
	return &BotAI{
		player: player,
		game:   gameState,
	}
}

// MakeMove decides and executes the best move for the bot
// Returns the domino played and the side it was played on, or nil if passing
func (ai *BotAI) MakeMove() (*Domino, string, bool) {
	// Add a delay to make bot moves visible
	time.Sleep(1 * time.Second)

	// Get valid moves
	validMoves := ai.player.GetValidMoves(ai.game.Board.LeftEnd, ai.game.Board.RightEnd)

	if len(validMoves) == 0 {
		// No valid moves - bot must pass and is out
		return nil, "", true // passing
	}

	// Choose the best move using simple strategy
	chosenDomino := ai.chooseBestDomino(validMoves)
	side := ai.chooseBestSide(chosenDomino)

	return &chosenDomino, side, false
}

// chooseBestDomino selects the best domino to play based on simple AI strategy
func (ai *BotAI) chooseBestDomino(validMoves DominoSet) Domino {
	if len(validMoves) == 0 {
		return Domino{} // Should not happen
	}

	// Strategy:
	// 1. Prefer doubles (they block opponents)
	// 2. Play highest value domino
	// 3. Prefer dominoes that create better board positions

	var bestDomino Domino
	bestScore := -1

	for _, domino := range validMoves {
		score := ai.scoreDomino(domino)
		if score > bestScore {
			bestScore = score
			bestDomino = domino
		}
	}

	return bestDomino
}

// scoreDomino assigns a score to a domino based on AI strategy
func (ai *BotAI) scoreDomino(domino Domino) int {
	score := domino.Value() // Base score is the pip value

	// Bonus for doubles
	if domino.IsDouble() {
		score += 20 // Strong preference for doubles
	}

	// Bonus for high-value dominoes
	if domino.Value() >= 10 {
		score += 5
	}

	// Small bonus for playing dominoes that might help teammate
	// (This is a simplified heuristic)
	if ai.wouldHelpTeammate(domino) {
		score += 3
	}

	return score
}

// wouldHelpTeammate is a simple heuristic to determine if playing this domino might help the teammate
func (ai *BotAI) wouldHelpTeammate(domino Domino) bool {
	// Simple heuristic: assume common pip values (4, 5, 6) are more likely to help
	leftPip := domino.Left
	rightPip := domino.Right

	commonPips := []int{4, 5, 6}
	for _, pip := range commonPips {
		if leftPip == pip || rightPip == pip {
			return true
		}
	}

	return false
}

// chooseBestSide determines which side of the board to play the domino on
func (ai *BotAI) chooseBestSide(domino Domino) string {
	leftEnd := ai.game.Board.LeftEnd
	rightEnd := ai.game.Board.RightEnd

	canPlayLeft := domino.CanConnect(leftEnd)
	canPlayRight := domino.CanConnect(rightEnd)

	// If only one side is possible, play there
	if canPlayLeft && !canPlayRight {
		return "left"
	}
	if canPlayRight && !canPlayLeft {
		return "right"
	}

	// If both sides are possible, choose strategically
	if canPlayLeft && canPlayRight {
		// Simple strategy: prefer the side that creates a better board state
		leftScore := ai.scoreBoardPosition(domino, "left")
		rightScore := ai.scoreBoardPosition(domino, "right")

		if leftScore >= rightScore {
			return "left"
		}
		return "right"
	}

	// Should not reach here if domino was in valid moves
	return "left"
}

// scoreBoardPosition scores how good it would be to play the domino on the given side
func (ai *BotAI) scoreBoardPosition(domino Domino, side string) int {
	score := 0

	var newEndPip int
	if side == "left" {
		connectingSide := domino.ConnectingSide(ai.game.Board.LeftEnd)
		newEndPip = domino.GetOtherSide(connectingSide)
	} else {
		connectingSide := domino.ConnectingSide(ai.game.Board.RightEnd)
		newEndPip = domino.GetOtherSide(connectingSide)
	}

	// Prefer creating common pip values that teammates might have
	commonPips := []int{4, 5, 6}
	for _, pip := range commonPips {
		if newEndPip == pip {
			score += 5
			break
		}
	}

	// Slight preference for lower pip values (harder for opponents to block)
	if newEndPip <= 3 {
		score += 2
	}

	return score
}

// ShouldPass determines if the bot should pass (this should only be called when there are no valid moves)
func (ai *BotAI) ShouldPass() bool {
	// Bot should pass if it has no valid moves
	validMoves := ai.player.GetValidMoves(ai.game.Board.LeftEnd, ai.game.Board.RightEnd)
	return len(validMoves) == 0
}

// GetMoveDelay returns how long the bot should wait before making a move
func (ai *BotAI) GetMoveDelay() time.Duration {
	return 1 * time.Second
}