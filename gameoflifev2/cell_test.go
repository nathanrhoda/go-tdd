package gameoflifev2_test

import (
	"testing"

	"go-tdd/gameoflifev2"

	"github.com/stretchr/testify/assert"
)

func TestLiveCellWithFewerThanTwoLiveNeighboursDies(t *testing.T) {
	assert.Equal(t, gameoflifev2.Dead, gameoflifev2.Alive.Next(0))
	assert.Equal(t, gameoflifev2.Dead, gameoflifev2.Alive.Next(1))
}

func TestLiveCellWithTwoOrThreeLiveNeighboursSurvives(t *testing.T) {
	assert.Equal(t, gameoflifev2.Alive, gameoflifev2.Alive.Next(2))
	assert.Equal(t, gameoflifev2.Alive, gameoflifev2.Alive.Next(3))
}

func TestLiveCellWithMoreThanThreeLiveNeighboursDies(t *testing.T) {
	assert.Equal(t, gameoflifev2.Dead, gameoflifev2.Alive.Next(4))
	assert.Equal(t, gameoflifev2.Dead, gameoflifev2.Alive.Next(8))
}

func TestDeadCellWithExactlyThreeLiveNeighboursBecomesAlive(t *testing.T) {
	assert.Equal(t, gameoflifev2.Alive, gameoflifev2.Dead.Next(3))
}

func TestDeadCellOtherwiseStaysDead(t *testing.T) {
	assert.Equal(t, gameoflifev2.Dead, gameoflifev2.Dead.Next(2))
	assert.Equal(t, gameoflifev2.Dead, gameoflifev2.Dead.Next(4))
}
