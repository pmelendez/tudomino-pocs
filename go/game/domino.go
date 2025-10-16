package game

import (
	"fmt"
	"math/rand"
	"sort"
)

// Domino represents a single domino tile with left and right pip values
type Domino struct {
	Left  int
	Right int
}

// NewDomino creates a new domino with the given pip values
func NewDomino(left, right int) Domino {
	return Domino{Left: left, Right: right}
}

// IsDouble returns true if both sides have the same number of pips
func (d Domino) IsDouble() bool {
	return d.Left == d.Right
}

// Value returns the total pip count of the domino
func (d Domino) Value() int {
	return d.Left + d.Right
}

// String returns a string representation of the domino
func (d Domino) String() string {
	return fmt.Sprintf("[%d|%d]", d.Left, d.Right)
}

// CanConnect returns true if this domino can connect to the given pip value
func (d Domino) CanConnect(pip int) bool {
	return d.Left == pip || d.Right == pip
}

// ConnectingSide returns which side connects to the given pip value
// Returns "left", "right", or "" if it can't connect
func (d Domino) ConnectingSide(pip int) string {
	if d.Left == pip {
		return "left"
	}
	if d.Right == pip {
		return "right"
	}
	return ""
}

// GetOtherSide returns the pip value on the opposite side from the connecting side
func (d Domino) GetOtherSide(connectingSide string) int {
	if connectingSide == "left" {
		return d.Right
	}
	return d.Left
}

// DominoSet represents a collection of dominoes
type DominoSet []Domino

// NewFullSet creates a complete set of 28 dominoes (0-0 to 6-6)
func NewFullSet() DominoSet {
	var set DominoSet
	for i := 0; i <= 6; i++ {
		for j := i; j <= 6; j++ {
			set = append(set, NewDomino(i, j))
		}
	}
	return set
}

// Shuffle randomizes the order of dominoes in the set
func (ds *DominoSet) Shuffle() {
	for i := range *ds {
		j := rand.Intn(i + 1)
		(*ds)[i], (*ds)[j] = (*ds)[j], (*ds)[i]
	}
}

// Deal removes and returns the specified number of dominoes from the set
func (ds *DominoSet) Deal(count int) DominoSet {
	if count > len(*ds) {
		count = len(*ds)
	}
	dealt := (*ds)[:count]
	*ds = (*ds)[count:]
	return dealt
}

// Contains checks if the set contains the specified domino
func (ds DominoSet) Contains(domino Domino) bool {
	for _, d := range ds {
		if d == domino {
			return true
		}
	}
	return false
}

// Remove removes a domino from the set if it exists
func (ds *DominoSet) Remove(domino Domino) bool {
	for i, d := range *ds {
		if d == domino {
			*ds = append((*ds)[:i], (*ds)[i+1:]...)
			return true
		}
	}
	return false
}

// TotalValue returns the sum of all domino values in the set
func (ds DominoSet) TotalValue() int {
	total := 0
	for _, d := range ds {
		total += d.Value()
	}
	return total
}

// SortByValue sorts dominoes by their total pip value (highest first)
func (ds DominoSet) SortByValue() {
	sort.Slice(ds, func(i, j int) bool {
		// Sort by value descending, with doubles preferred
		if ds[i].Value() == ds[j].Value() {
			return ds[i].IsDouble() && !ds[j].IsDouble()
		}
		return ds[i].Value() > ds[j].Value()
	})
}

// FindDouble6 returns true if the set contains the double-6 domino
func (ds DominoSet) FindDouble6() bool {
	return ds.Contains(NewDomino(6, 6))
}

// GetValidMoves returns all dominoes that can be played given the current board ends
func (ds DominoSet) GetValidMoves(leftEnd, rightEnd int) DominoSet {
	var validMoves DominoSet
	for _, domino := range ds {
		if domino.CanConnect(leftEnd) || domino.CanConnect(rightEnd) {
			validMoves = append(validMoves, domino)
		}
	}
	return validMoves
}

// IsEmpty returns true if the domino set is empty
func (ds DominoSet) IsEmpty() bool {
	return len(ds) == 0
}

// Count returns the number of dominoes in the set
func (ds DominoSet) Count() int {
	return len(ds)
}