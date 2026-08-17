package gameoflifev2

// Grid is the aggregate root: a bounded universe of cells that evolves
// generation by generation. All traversal is recursive; no for loops.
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

// Seed brings the cells at the given positions to life, ignoring positions
// outside the grid.
func (g *Grid) Seed(positions ...Position) {
	g.seed(positions)
}

func (g *Grid) seed(positions []Position) {
	if len(positions) == 0 {
		return
	}
	if g.contains(positions[0]) {
		g.alive[positions[0]] = true
	}
	g.seed(positions[1:])
}

// IsAlive reports whether the cell at p is alive.
func (g *Grid) IsAlive(p Position) bool {
	return g.alive[p]
}

// LiveNeighbours counts the live cells adjacent to p.
func (g *Grid) LiveNeighbours(p Position) int {
	return g.countAlive(p.Neighbours())
}

func (g *Grid) countAlive(positions []Position) int {
	if len(positions) == 0 {
		return 0
	}
	count := 0
	if g.IsAlive(positions[0]) {
		count = 1
	}
	return count + g.countAlive(positions[1:])
}

// NextGeneration applies the rules to every cell and returns the resulting
// grid, leaving the current one unchanged.
func (g *Grid) NextGeneration() *Grid {
	next := NewGrid(g.width, g.height)
	g.evolve(next, g.positions())
	return next
}

func (g *Grid) evolve(next *Grid, positions []Position) {
	if len(positions) == 0 {
		return
	}
	p := positions[0]
	if g.state(p).Next(g.LiveNeighbours(p)) == Alive {
		next.alive[p] = true
	}
	g.evolve(next, positions[1:])
}

// LiveCells returns the positions of all live cells in row-major order.
func (g *Grid) LiveCells() []Position {
	return g.collectAlive(g.positions())
}

func (g *Grid) collectAlive(positions []Position) []Position {
	if len(positions) == 0 {
		return []Position{}
	}
	rest := g.collectAlive(positions[1:])
	if g.IsAlive(positions[0]) {
		return append([]Position{positions[0]}, rest...)
	}
	return rest
}

// positions returns every position on the grid in row-major order.
func (g *Grid) positions() []Position {
	return g.positionsFrom(0)
}

func (g *Grid) positionsFrom(index int) []Position {
	if index >= g.width*g.height {
		return nil
	}
	p := Position{X: index % g.width, Y: index / g.width}
	return append([]Position{p}, g.positionsFrom(index+1)...)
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
