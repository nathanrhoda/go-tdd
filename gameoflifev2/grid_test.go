package gameoflifev2_test

import (
	"testing"

	"go-tdd/gameoflifev2"

	"github.com/stretchr/testify/assert"
)

func TestNewGridStartsEmpty(t *testing.T) {
	grid := gameoflifev2.NewGrid(3, 3)

	assert.Equal(t, 3, grid.Width())
	assert.Equal(t, 3, grid.Height())
	assert.False(t, grid.IsAlive(gameoflifev2.Position{X: 1, Y: 1}))
	assert.Empty(t, grid.LiveCells())
}

func TestSeedBringsCellsToLife(t *testing.T) {
	grid := gameoflifev2.NewGrid(3, 3)

	grid.Seed(gameoflifev2.Position{X: 0, Y: 0}, gameoflifev2.Position{X: 1, Y: 1})

	assert.True(t, grid.IsAlive(gameoflifev2.Position{X: 0, Y: 0}))
	assert.True(t, grid.IsAlive(gameoflifev2.Position{X: 1, Y: 1}))
	assert.False(t, grid.IsAlive(gameoflifev2.Position{X: 2, Y: 2}))
}

func TestSeedIgnoresOutOfBoundsPositions(t *testing.T) {
	grid := gameoflifev2.NewGrid(3, 3)

	grid.Seed(
		gameoflifev2.Position{X: -1, Y: 0},
		gameoflifev2.Position{X: 3, Y: 0},
		gameoflifev2.Position{X: 0, Y: -1},
		gameoflifev2.Position{X: 0, Y: 3},
		gameoflifev2.Position{X: 1, Y: 1},
	)

	assert.Equal(t, []gameoflifev2.Position{{X: 1, Y: 1}}, grid.LiveCells())
}

func TestLiveNeighbours(t *testing.T) {
	grid := gameoflifev2.NewGrid(3, 3)
	grid.Seed(
		gameoflifev2.Position{X: 0, Y: 0},
		gameoflifev2.Position{X: 1, Y: 0},
		gameoflifev2.Position{X: 2, Y: 0},
	)

	assert.Equal(t, 2, grid.LiveNeighbours(gameoflifev2.Position{X: 1, Y: 0}))
	assert.Equal(t, 3, grid.LiveNeighbours(gameoflifev2.Position{X: 1, Y: 1}))
	assert.Equal(t, 0, grid.LiveNeighbours(gameoflifev2.Position{X: 1, Y: 2}))
}

func TestNextGenerationLonelyCellDies(t *testing.T) {
	grid := gameoflifev2.NewGrid(3, 3)
	grid.Seed(gameoflifev2.Position{X: 1, Y: 1})

	next := grid.NextGeneration()

	assert.False(t, next.IsAlive(gameoflifev2.Position{X: 1, Y: 1}))
	assert.Empty(t, next.LiveCells())
}

func TestNextGenerationBlockIsStill(t *testing.T) {
	grid := gameoflifev2.NewGrid(4, 4)
	block := []gameoflifev2.Position{
		{X: 1, Y: 1}, {X: 2, Y: 1},
		{X: 1, Y: 2}, {X: 2, Y: 2},
	}
	grid.Seed(block...)

	next := grid.NextGeneration()

	assert.Equal(t, block, next.LiveCells())
}

func TestNextGenerationBlinkerOscillates(t *testing.T) {
	grid := gameoflifev2.NewGrid(5, 5)
	horizontal := []gameoflifev2.Position{{X: 1, Y: 2}, {X: 2, Y: 2}, {X: 3, Y: 2}}
	vertical := []gameoflifev2.Position{{X: 2, Y: 1}, {X: 2, Y: 2}, {X: 2, Y: 3}}
	grid.Seed(horizontal...)

	gen1 := grid.NextGeneration()
	assert.Equal(t, vertical, gen1.LiveCells())

	gen2 := gen1.NextGeneration()
	assert.Equal(t, horizontal, gen2.LiveCells())
}

func TestNextGenerationDoesNotMutateOriginal(t *testing.T) {
	grid := gameoflifev2.NewGrid(3, 3)
	grid.Seed(gameoflifev2.Position{X: 1, Y: 1})

	next := grid.NextGeneration()

	assert.NotSame(t, grid, next)
	assert.True(t, grid.IsAlive(gameoflifev2.Position{X: 1, Y: 1}))
}
