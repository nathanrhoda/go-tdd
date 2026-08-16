// Package gameoflife models Conway's Game of Life as a small domain:
// CellState and Position are value objects, Grid is the aggregate root
// that enforces the generation rules.
package gameoflife

// CellState is a value object representing whether a cell is alive or dead.
type CellState int

const (
	Dead CellState = iota
	Alive
)

// Next applies Conway's rules and returns the state a cell transitions to
// given its number of live neighbours.
func (s CellState) Next(liveNeighbours int) CellState {
	switch {
	case s == Alive && (liveNeighbours == 2 || liveNeighbours == 3):
		return Alive
	case s == Dead && liveNeighbours == 3:
		return Alive
	default:
		return Dead
	}
}

// Position is a value object identifying a cell's location on the grid.
type Position struct {
	X int
	Y int
}
