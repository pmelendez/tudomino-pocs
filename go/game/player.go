package game

import (
	"fmt"
)

// PlayerType represents the type of player
type PlayerType int

const (
	Human PlayerType = iota
	Bot
)

// Player represents a player in the game
type Player struct {
	ID       int
	Type     PlayerType
	Name     string
	Hand     DominoSet
	Team     int      // 0 or 1 (teams are 0-2 and 1-3)
	IsOut    bool     // true if player has passed and is out for the game
	Position Position // position on the board for UI
}

// Position represents where the player sits relative to the UI
type Position int

const (
	Bottom Position = iota // Human player
	Left
	Top
	Right
)

// NewPlayer creates a new player
func NewPlayer(id int, playerType PlayerType, name string, team int, position Position) *Player {
	return &Player{
		ID:       id,
		Type:     playerType,
		Name:     name,
		Hand:     make(DominoSet, 0),
		Team:     team,
		IsOut:    false,
		Position: position,
	}
}

// DealHand gives the player a set of dominoes
func (p *Player) DealHand(dominoes DominoSet) {
	p.Hand = dominoes
}

// PlayDomino removes and returns the specified domino from the player's hand
func (p *Player) PlayDomino(domino Domino) bool {
	return p.Hand.Remove(domino)
}

// HasDomino checks if the player has the specified domino
func (p *Player) HasDomino(domino Domino) bool {
	return p.Hand.Contains(domino)
}

// HasDouble6 checks if the player has the double-6 domino
func (p *Player) HasDouble6() bool {
	return p.Hand.FindDouble6()
}

// GetValidMoves returns all valid moves for this player given the current board state
func (p *Player) GetValidMoves(leftEnd, rightEnd int) DominoSet {
	if p.IsOut {
		return DominoSet{}
	}
	return p.Hand.GetValidMoves(leftEnd, rightEnd)
}

// CanPlay returns true if the player can make a valid move
func (p *Player) CanPlay(leftEnd, rightEnd int) bool {
	return !p.IsOut && len(p.GetValidMoves(leftEnd, rightEnd)) > 0
}

// PassTurn marks the player as out for the rest of the game
func (p *Player) PassTurn() {
	p.IsOut = true
}

// HasWon returns true if the player has played all their dominoes
func (p *Player) HasWon() bool {
	return len(p.Hand) == 0
}

// HandValue returns the total pip value of all dominoes in the player's hand
func (p *Player) HandValue() int {
	return p.Hand.TotalValue()
}

// HandCount returns the number of dominoes in the player's hand
func (p *Player) HandCount() int {
	return len(p.Hand)
}

// String returns a string representation of the player
func (p *Player) String() string {
	status := "Active"
	if p.IsOut {
		status = "Out"
	}
	return fmt.Sprintf("%s (Team %d, %d dominoes, %s)", p.Name, p.Team, len(p.Hand), status)
}

// Reset prepares the player for a new game
func (p *Player) Reset() {
	p.Hand = make(DominoSet, 0)
	p.IsOut = false
}

// IsBot returns true if this is a bot player
func (p *Player) IsBot() bool {
	return p.Type == Bot
}

// IsHuman returns true if this is a human player
func (p *Player) IsHuman() bool {
	return p.Type == Human
}

// GetTeammate returns the ID of the player's teammate (opposite position)
func (p *Player) GetTeammate() int {
	// Players 0,2 are team 0; players 1,3 are team 1
	// Teammates are opposite each other: 0↔2, 1↔3
	switch p.ID {
	case 0:
		return 2
	case 1:
		return 3
	case 2:
		return 0
	case 3:
		return 1
	default:
		return -1
	}
}