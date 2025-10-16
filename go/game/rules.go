package game

import (
	"errors"
	"fmt"
)

// GameRules handles all rule validation and game logic
type GameRules struct{}

// NewGameRules creates a new game rules validator
func NewGameRules() *GameRules {
	return &GameRules{}
}

// ValidateMove checks if a move is legal according to game rules
func (r *GameRules) ValidateMove(gameState *State, player *Player, domino Domino, side string) error {
	// Check if player is out
	if player.IsOut {
		return errors.New("player is out and cannot make moves")
	}

	// Check if it's the player's turn
	if gameState.CurrentPlayer != player.ID {
		return errors.New("it's not this player's turn")
	}

	// Check if player has the domino
	if !player.HasDomino(domino) {
		return errors.New("player doesn't have this domino")
	}

	// Check if it's the first move (must be double-6)
	if len(gameState.Board.Dominoes) == 0 {
		if !domino.IsDouble() || domino.Left != 6 || domino.Right != 6 {
			return errors.New("first move must be double-6")
		}
		// For first move, side doesn't matter
		return nil
	}

	// Validate side parameter
	if side != "left" && side != "right" {
		return errors.New("side must be 'left' or 'right'")
	}

	// Check if domino can connect to the specified side
	var targetEnd int
	if side == "left" {
		targetEnd = gameState.Board.LeftEnd
	} else {
		targetEnd = gameState.Board.RightEnd
	}

	if !domino.CanConnect(targetEnd) {
		return fmt.Errorf("domino %s cannot connect to %s end (pip %d)", domino.String(), side, targetEnd)
	}

	return nil
}

// ValidatePass checks if a player can legally pass
func (r *GameRules) ValidatePass(gameState *State, player *Player) error {
	// Check if player is already out
	if player.IsOut {
		return errors.New("player is already out")
	}

	// Check if it's the player's turn
	if gameState.CurrentPlayer != player.ID {
		return errors.New("it's not this player's turn")
	}

	// Check if player actually has no valid moves
	validMoves := player.GetValidMoves(gameState.Board.LeftEnd, gameState.Board.RightEnd)
	if len(validMoves) > 0 {
		return errors.New("player has valid moves and cannot pass")
	}

	return nil
}

// CheckWinConditions determines if the game has ended and who won
func (r *GameRules) CheckWinConditions(gameState *State) (bool, int, string) {
	// Check if any player has played all dominoes (regular win)
	for _, player := range gameState.Players {
		if player.HasWon() {
			return true, player.Team, "regular"
		}
	}

	// Check if all players are blocked (blocked game)
	allBlocked := true
	activePlayers := 0

	for _, player := range gameState.Players {
		if !player.IsOut {
			activePlayers++
			if player.CanPlay(gameState.Board.LeftEnd, gameState.Board.RightEnd) {
				allBlocked = false
				break
			}
		}
	}

	// If less than 2 players are active, it's blocked
	if activePlayers < 2 {
		allBlocked = true
	}

	if allBlocked {
		// Determine winner by lowest pip count
		team0Total := 0
		team1Total := 0

		for _, player := range gameState.Players {
			if player.Team == 0 {
				team0Total += player.HandValue()
			} else {
				team1Total += player.HandValue()
			}
		}

		if team0Total < team1Total {
			return true, 0, "blocked"
		} else if team1Total < team0Total {
			return true, 1, "blocked"
		} else {
			// Tie - game is worth 2 points for next winner
			return true, -1, "tie"
		}
	}

	return false, -1, ""
}

// GetStartingPlayer determines which player should start the game (has double-6)
func (r *GameRules) GetStartingPlayer(players []*Player) (int, error) {
	for _, player := range players {
		if player.HasDouble6() {
			return player.ID, nil
		}
	}
	return -1, errors.New("no player has double-6")
}

// GetNextPlayer returns the ID of the next player in turn order
func (r *GameRules) GetNextPlayer(currentPlayer int, players []*Player) int {
	// Turn order is clockwise: 0 -> 1 -> 2 -> 3 -> 0
	for i := 1; i <= 4; i++ {
		nextPlayer := (currentPlayer + i) % 4
		if !players[nextPlayer].IsOut {
			return nextPlayer
		}
	}
	// If we get here, all players are out (shouldn't happen in normal play)
	return currentPlayer
}

// CalculatePoints determines how many points to award for a win
func (r *GameRules) CalculatePoints(winType string, tieCarryover int) int {
	switch winType {
	case "regular":
		return 1 + tieCarryover
	case "blocked":
		return 1 + tieCarryover
	case "tie":
		return 0 // No points awarded, but tieCarryover increases
	default:
		return 0
	}
}

// IsGameComplete checks if a team has reached the winning score
func (r *GameRules) IsGameComplete(teamScores []int) (bool, int) {
	const winningScore = 6

	for team, score := range teamScores {
		if score >= winningScore {
			return true, team
		}
	}
	return false, -1
}

// ValidateGameSetup checks if the game is properly set up
func (r *GameRules) ValidateGameSetup(players []*Player) error {
	if len(players) != 4 {
		return errors.New("game requires exactly 4 players")
	}

	// Check team assignments
	team0Count := 0
	team1Count := 0

	for _, player := range players {
		if player.Team == 0 {
			team0Count++
		} else if player.Team == 1 {
			team1Count++
		} else {
			return fmt.Errorf("invalid team assignment for player %d", player.ID)
		}

		// Check hand size
		if len(player.Hand) != 7 {
			return fmt.Errorf("player %d should have 7 dominoes, has %d", player.ID, len(player.Hand))
		}
	}

	if team0Count != 2 || team1Count != 2 {
		return errors.New("each team must have exactly 2 players")
	}

	return nil
}

// CanPlayerMakeAnyMove checks if a player has any valid moves
func (r *GameRules) CanPlayerMakeAnyMove(player *Player, leftEnd, rightEnd int) bool {
	if player.IsOut {
		return false
	}

	validMoves := player.GetValidMoves(leftEnd, rightEnd)
	return len(validMoves) > 0
}

// GetValidMovesForPlayer returns all valid moves for a specific player
func (r *GameRules) GetValidMovesForPlayer(player *Player, leftEnd, rightEnd int) []MoveOption {
	var moves []MoveOption

	if player.IsOut {
		return moves
	}

	validDominoes := player.GetValidMoves(leftEnd, rightEnd)

	for _, domino := range validDominoes {
		// Check which sides this domino can be played on
		if domino.CanConnect(leftEnd) {
			moves = append(moves, MoveOption{
				Domino: domino,
				Side:   "left",
			})
		}
		if domino.CanConnect(rightEnd) && leftEnd != rightEnd {
			// Only add right side if it's different from left
			moves = append(moves, MoveOption{
				Domino: domino,
				Side:   "right",
			})
		}
	}

	return moves
}

// MoveOption represents a possible move a player can make
type MoveOption struct {
	Domino Domino
	Side   string
}