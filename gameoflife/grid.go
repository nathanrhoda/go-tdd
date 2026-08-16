package gameoflife

// Grid is the aggregate root: a bounded universe of cells that evolves
// generation by generation.
type Grid struct {
	width  int
	height int
	alive  map[Position]bool
}

// NewGrid creates an empty grid of the given dimensions.
func NewGrid(width, height int) *Grid {
	return &Grid{width: width, height: height, alive: make(map[Position]bool)}
}

func (g *Grid) Width() int  { return g.width }
func (g *Grid) Height() int { return g.height }

// Seed brings the cells at the given positions to life.
func (g *Grid) Seed(positions ...Position) {
	for _, p := range positions {
		if g.contains(p) {
			g.alive[p] = true
		}
	}
}

// IsAlive reports whether the cell at p is alive.
func (g *Grid) IsAlive(p Position) bool {
	return g.alive[p]
}

// LiveNeighbours counts the live cells adjacent to p.
func (g *Grid) LiveNeighbours(p Position) int {
	count := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			if g.IsAlive(Position{X: p.X + dx, Y: p.Y + dy}) {
				count++
			}
		}
	}
	return count
}

// NextGeneration applies the rules to every cell and returns the resulting
// grid, leaving the current one unchanged.
func (g *Grid) NextGeneration() *Grid {
	next := NewGrid(g.width, g.height)
	for y := 0; y < g.height; y++ {
		for x := 0; x < g.width; x++ {
			p := Position{X: x, Y: y}
			if g.state(p).Next(g.LiveNeighbours(p)) == Alive {
				next.alive[p] = true
			}
		}
	}
	return next
}

// LiveCells returns the positions of all live cells in row-major order.
func (g *Grid) LiveCells() []Position {
	cells := []Position{}
	for y := 0; y < g.height; y++ {
		for x := 0; x < g.width; x++ {
			p := Position{X: x, Y: y}
			if g.IsAlive(p) {
				cells = append(cells, p)
			}
		}
	}
	return cells
}

func (g *Grid) state(p Position) CellState {
	if g.IsAlive(p) {
		return Alive
	}
	return Dead
}

func (g *Grid) contains(p Position) bool {
	return p.X >= 0 && p.X < g.width && p.Y >= 0 && p.Y < g.height
}
