package gameoflife_test

import (
	"testing"

	"go-tdd/gameoflife"

	"github.com/stretchr/testify/assert"
)

func TestNewGridStartsEmpty(t *testing.T) {
	grid := gameoflife.NewGrid(3, 3)

	assert.Equal(t, 3, grid.Width())
	assert.Equal(t, 3, grid.Height())
	assert.False(t, grid.IsAlive(gameoflife.Position{X: 1, Y: 1}))
}

func TestSeedBringsCellsToLife(t *testing.T) {
	grid := gameoflife.NewGrid(3, 3)

	grid.Seed(gameoflife.Position{X: 0, Y: 0}, gameoflife.Position{X: 1, Y: 1})

	assert.True(t, grid.IsAlive(gameoflife.Position{X: 0, Y: 0}))
	assert.True(t, grid.IsAlive(gameoflife.Position{X: 1, Y: 1}))
	assert.False(t, grid.IsAlive(gameoflife.Position{X: 2, Y: 2}))
}

func TestLiveNeighbours(t *testing.T) {
	grid := gameoflife.NewGrid(3, 3)
	grid.Seed(
		gameoflife.Position{X: 0, Y: 0},
		gameoflife.Position{X: 1, Y: 0},
		gameoflife.Position{X: 2, Y: 0},
	)

	assert.Equal(t, 2, grid.LiveNeighbours(gameoflife.Position{X: 1, Y: 0}))
	assert.Equal(t, 3, grid.LiveNeighbours(gameoflife.Position{X: 1, Y: 1}))
	assert.Equal(t, 0, grid.LiveNeighbours(gameoflife.Position{X: 1, Y: 2}))
}

func TestNextGenerationLonelyCellDies(t *testing.T) {
	grid := gameoflife.NewGrid(3, 3)
	grid.Seed(gameoflife.Position{X: 1, Y: 1})

	next := grid.NextGeneration()

	assert.False(t, next.IsAlive(gameoflife.Position{X: 1, Y: 1}))
}

func TestNextGenerationBlockIsStill(t *testing.T) {
	grid := gameoflife.NewGrid(4, 4)
	block := []gameoflife.Position{
		{X: 1, Y: 1}, {X: 2, Y: 1},
		{X: 1, Y: 2}, {X: 2, Y: 2},
	}
	grid.Seed(block...)

	next := grid.NextGeneration()

	for _, p := range block {
		assert.True(t, next.IsAlive(p), "block cell %v should stay alive", p)
	}
	assert.Equal(t, block, next.LiveCells())
}

func TestNextGenerationBlinkerOscillates(t *testing.T) {
	grid := gameoflife.NewGrid(5, 5)
	horizontal := []gameoflife.Position{{X: 1, Y: 2}, {X: 2, Y: 2}, {X: 3, Y: 2}}
	vertical := []gameoflife.Position{{X: 2, Y: 1}, {X: 2, Y: 2}, {X: 2, Y: 3}}
	grid.Seed(horizontal...)

	gen1 := grid.NextGeneration()
	assert.Equal(t, vertical, gen1.LiveCells())

	gen2 := gen1.NextGeneration()
	assert.Equal(t, horizontal, gen2.LiveCells())
}

func TestNextGenerationDoesNotMutateOriginal(t *testing.T) {
	grid := gameoflife.NewGrid(3, 3)
	grid.Seed(gameoflife.Position{X: 1, Y: 1})

	grid.NextGeneration()

	assert.True(t, grid.IsAlive(gameoflife.Position{X: 1, Y: 1}))
}
