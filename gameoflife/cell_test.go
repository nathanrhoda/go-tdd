package gameoflife_test

import (
	"testing"

	"go-tdd/gameoflife"

	"github.com/stretchr/testify/assert"
)

func TestCellNextState(t *testing.T) {
	tests := []struct {
		name           string
		state          gameoflife.CellState
		liveNeighbours int
		expected       gameoflife.CellState
	}{
		{name: "live cell with fewer than two live neighbours dies (underpopulation)", state: gameoflife.Alive, liveNeighbours: 1, expected: gameoflife.Dead},
		{name: "live cell with two live neighbours survives", state: gameoflife.Alive, liveNeighbours: 2, expected: gameoflife.Alive},
		{name: "live cell with three live neighbours survives", state: gameoflife.Alive, liveNeighbours: 3, expected: gameoflife.Alive},
		{name: "live cell with more than three live neighbours dies (overpopulation)", state: gameoflife.Alive, liveNeighbours: 4, expected: gameoflife.Dead},
		{name: "dead cell with exactly three live neighbours becomes alive (reproduction)", state: gameoflife.Dead, liveNeighbours: 3, expected: gameoflife.Alive},
		{name: "dead cell with two live neighbours stays dead", state: gameoflife.Dead, liveNeighbours: 2, expected: gameoflife.Dead},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.state.Next(tt.liveNeighbours))
		})
	}
}
