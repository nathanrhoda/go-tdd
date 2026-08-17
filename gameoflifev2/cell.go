// Package gameoflifev2 models Conway's Game of Life with the same domain
// as package gameoflife (CellState and Position value objects, Grid
// aggregate root) but implemented without any for loops: all iteration
// is expressed as recursion over positions.
package gameoflifev2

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

// Neighbours returns the eight positions adjacent to p.
func (p Position) Neighbours() []Position {
	return []Position{
		{X: p.X - 1, Y: p.Y - 1}, {X: p.X, Y: p.Y - 1}, {X: p.X + 1, Y: p.Y - 1},
		{X: p.X - 1, Y: p.Y}, {X: p.X + 1, Y: p.Y},
		{X: p.X - 1, Y: p.Y + 1}, {X: p.X, Y: p.Y + 1}, {X: p.X + 1, Y: p.Y + 1},
	}
}
