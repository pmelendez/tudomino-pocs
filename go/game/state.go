package game

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

// Board represents the game board with played dominoes
type Board struct {
	Dominoes []PlacedDomino // All dominoes played on the board
	LeftEnd  int            // The pip value at the left end of the chain
	RightEnd int            // The pip value at the right end of the chain
}

// PlacedDomino represents a domino that has been placed on the board
type PlacedDomino struct {
	Domino   Domino
	Side     string // "left" or "right" - which side of the board it was played on
	Position int    // Position in the chain for rendering
}

// State represents the complete game state
type State struct {
	Players       []*Player     // All 4 players
	Board         *Board        // The game board
	CurrentPlayer int           // ID of player whose turn it is
	Rules         *GameRules    // Game rules validator
	TeamScores    []int         // Scores for each team [team0, team1]
	TieCarryover  int           // Extra points carried over from tied games
	GameNumber    int           // Current game number in the match
	IsComplete    bool          // True if the entire match is complete
	Winner        int           // Winning team (-1 if not complete)
	GameLog       []string      // Recent game events for UI display
	DominoSet     DominoSet     // Remaining dominoes (should be empty after dealing)
	LastMove      *Move         // The last move made
	IsBlocked     bool          // True if the game is blocked
}

// Move represents a single move in the game
type Move struct {
	PlayerID int
	Domino   *Domino // nil for pass
	Side     string  // "left", "right", or "" for pass
	IsPass   bool
}

// NewState creates a new game state
func NewState() *State {
	// Seed random number generator
	rand.Seed(time.Now().UnixNano())

	state := &State{
		Players:      make([]*Player, 4),
		Board:        &Board{Dominoes: make([]PlacedDomino, 0)},
		Rules:        NewGameRules(),
		TeamScores:   []int{0, 0},
		TieCarryover: 0,
		GameNumber:   1,
		IsComplete:   false,
		Winner:       -1,
		GameLog:      make([]string, 0),
		DominoSet:    NewFullSet(),
		IsBlocked:    false,
	}

	// Create players
	state.Players[0] = NewPlayer(0, Human, "Human", 0, Bottom)
	state.Players[1] = NewPlayer(1, Bot, "Bot 1", 1, Left)
	state.Players[2] = NewPlayer(2, Bot, "Bot 2", 0, Top)
	state.Players[3] = NewPlayer(3, Bot, "Bot 3", 1, Right)

	return state
}

// StartNewGame initializes a new game within the match
func (s *State) StartNewGame() error {
	// Reset players
	for _, player := range s.Players {
		player.Reset()
	}

	// Reset board
	s.Board = &Board{Dominoes: make([]PlacedDomino, 0)}

	// Reset game state
	s.IsBlocked = false
	s.LastMove = nil

	// Create and shuffle new domino set
	s.DominoSet = NewFullSet()
	s.DominoSet.Shuffle()

	// Deal 7 dominoes to each player
	for _, player := range s.Players {
		hand := s.DominoSet.Deal(7)
		player.DealHand(hand)
	}

	// Determine starting player (has double-6)
	startingPlayer, err := s.Rules.GetStartingPlayer(s.Players)
	if err != nil {
		return fmt.Errorf("failed to determine starting player: %w", err)
	}

	s.CurrentPlayer = startingPlayer

	// Validate game setup
	if err := s.Rules.ValidateGameSetup(s.Players); err != nil {
		return fmt.Errorf("invalid game setup: %w", err)
	}

	s.AddToLog(fmt.Sprintf("Game %d started. %s goes first with double-6.", s.GameNumber, s.Players[startingPlayer].Name))

	return nil
}

// MakeMove attempts to make a move for the current player
func (s *State) MakeMove(domino Domino, side string) error {
	player := s.Players[s.CurrentPlayer]

	// Validate the move
	if err := s.Rules.ValidateMove(s, player, domino, side); err != nil {
		return fmt.Errorf("invalid move: %w", err)
	}

	// Remove domino from player's hand
	if !player.PlayDomino(domino) {
		return errors.New("failed to remove domino from player's hand")
	}

	// Place domino on board
	s.placeDominoOnBoard(domino, side)

	// Record the move
	s.LastMove = &Move{
		PlayerID: s.CurrentPlayer,
		Domino:   &domino,
		Side:     side,
		IsPass:   false,
	}

	// Add to game log
	s.AddToLog(fmt.Sprintf("%s played %s on %s side", player.Name, domino.String(), side))

	// Check for win conditions
	if gameEnded, winningTeam, winType := s.Rules.CheckWinConditions(s); gameEnded {
		s.handleGameEnd(winningTeam, winType)
		return nil
	}

	// Move to next player
	s.CurrentPlayer = s.Rules.GetNextPlayer(s.CurrentPlayer, s.Players)

	return nil
}

// PassTurn allows the current player to pass their turn
func (s *State) PassTurn() error {
	player := s.Players[s.CurrentPlayer]

	// Validate the pass
	if err := s.Rules.ValidatePass(s, player); err != nil {
		return fmt.Errorf("invalid pass: %w", err)
	}

	// Mark player as out
	player.PassTurn()

	// Record the move
	s.LastMove = &Move{
		PlayerID: s.CurrentPlayer,
		Domino:   nil,
		Side:     "",
		IsPass:   true,
	}

	// Add to game log
	s.AddToLog(fmt.Sprintf("%s passed and is out for this game", player.Name))

	// Check for win conditions (game might be blocked now)
	if gameEnded, winningTeam, winType := s.Rules.CheckWinConditions(s); gameEnded {
		s.handleGameEnd(winningTeam, winType)
		return nil
	}

	// Move to next player
	s.CurrentPlayer = s.Rules.GetNextPlayer(s.CurrentPlayer, s.Players)

	return nil
}

// placeDominoOnBoard places a domino on the specified side of the board
func (s *State) placeDominoOnBoard(domino Domino, side string) {
	placedDomino := PlacedDomino{
		Domino: domino,
		Side:   side,
	}

	if len(s.Board.Dominoes) == 0 {
		// First domino (must be double-6)
		s.Board.Dominoes = append(s.Board.Dominoes, placedDomino)
		s.Board.LeftEnd = domino.Left
		s.Board.RightEnd = domino.Right
		placedDomino.Position = 0
	} else if side == "left" {
		// Add to left side
		connectingSide := domino.ConnectingSide(s.Board.LeftEnd)
		newLeftEnd := domino.GetOtherSide(connectingSide)
		s.Board.LeftEnd = newLeftEnd

		// Insert at beginning
		placedDomino.Position = 0
		s.Board.Dominoes = append([]PlacedDomino{placedDomino}, s.Board.Dominoes...)

		// Update positions of existing dominoes
		for i := 1; i < len(s.Board.Dominoes); i++ {
			s.Board.Dominoes[i].Position = i
		}
	} else {
		// Add to right side
		connectingSide := domino.ConnectingSide(s.Board.RightEnd)
		newRightEnd := domino.GetOtherSide(connectingSide)
		s.Board.RightEnd = newRightEnd

		// Append to end
		placedDomino.Position = len(s.Board.Dominoes)
		s.Board.Dominoes = append(s.Board.Dominoes, placedDomino)
	}
}

// handleGameEnd processes the end of a game
func (s *State) handleGameEnd(winningTeam int, winType string) {
	if winType == "tie" {
		s.TieCarryover++
		s.AddToLog(fmt.Sprintf("Game %d ended in a tie! Next game worth %d points.", s.GameNumber, 1+s.TieCarryover))
	} else {
		points := s.Rules.CalculatePoints(winType, s.TieCarryover)
		s.TeamScores[winningTeam] += points
		s.TieCarryover = 0

		s.AddToLog(fmt.Sprintf("Team %d wins game %d (%s) for %d points! Score: Team 0: %d, Team 1: %d",
			winningTeam, s.GameNumber, winType, points, s.TeamScores[0], s.TeamScores[1]))
	}

	// Check if match is complete
	if matchComplete, matchWinner := s.Rules.IsGameComplete(s.TeamScores); matchComplete {
		s.IsComplete = true
		s.Winner = matchWinner
		s.AddToLog(fmt.Sprintf("Match complete! Team %d wins the match!", matchWinner))
	} else {
		// Prepare for next game
		s.GameNumber++
	}
}

// GetCurrentPlayer returns the current player
func (s *State) GetCurrentPlayer() *Player {
	return s.Players[s.CurrentPlayer]
}

// GetValidMoves returns all valid moves for the current player
func (s *State) GetValidMoves() []MoveOption {
	return s.Rules.GetValidMovesForPlayer(s.GetCurrentPlayer(), s.Board.LeftEnd, s.Board.RightEnd)
}

// CanCurrentPlayerPlay returns true if the current player can make a move
func (s *State) CanCurrentPlayerPlay() bool {
	return s.Rules.CanPlayerMakeAnyMove(s.GetCurrentPlayer(), s.Board.LeftEnd, s.Board.RightEnd)
}

// AddToLog adds an event to the game log, keeping only the last 10 entries
func (s *State) AddToLog(message string) {
	s.GameLog = append(s.GameLog, message)
	if len(s.GameLog) > 10 {
		s.GameLog = s.GameLog[1:]
	}
}

// GetGameSummary returns a summary of the current game state
func (s *State) GetGameSummary() map[string]interface{} {
	summary := map[string]interface{}{
		"gameNumber":    s.GameNumber,
		"currentPlayer": s.CurrentPlayer,
		"teamScores":    s.TeamScores,
		"tieCarryover":  s.TieCarryover,
		"isComplete":    s.IsComplete,
		"winner":        s.Winner,
		"board": map[string]interface{}{
			"leftEnd":     s.Board.LeftEnd,
			"rightEnd":    s.Board.RightEnd,
			"dominoCount": len(s.Board.Dominoes),
		},
		"players": make([]map[string]interface{}, 4),
		"gameLog": s.GameLog,
	}

	for i, player := range s.Players {
		summary["players"].([]map[string]interface{})[i] = map[string]interface{}{
			"id":        player.ID,
			"name":      player.Name,
			"team":      player.Team,
			"handCount": player.HandCount(),
			"isOut":     player.IsOut,
			"isBot":     player.IsBot(),
		}
	}

	return summary
}

// Reset resets the entire match state
func (s *State) Reset() {
	s.TeamScores = []int{0, 0}
	s.TieCarryover = 0
	s.GameNumber = 1
	s.IsComplete = false
	s.Winner = -1
	s.GameLog = make([]string, 0)
	s.IsBlocked = false
	s.LastMove = nil

	for _, player := range s.Players {
		player.Reset()
	}

	s.Board = &Board{Dominoes: make([]PlacedDomino, 0)}
}