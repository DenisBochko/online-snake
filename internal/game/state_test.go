package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGameGetStateContainsGameData(t *testing.T) {
	g, err := New(Config{Width: 5, Height: 4, InitialLength: 1})
	require.NoError(t, err)

	g.apple = &Apple{Point: Point{X: 4, Y: 3}}
	g.snakes[7] = newSnake([]Point{{X: 1, Y: 1}, {X: 2, Y: 1}}, Right)
	g.snakes[7].score = 3

	state := g.GetState()

	assert.Equal(t, 5, state.Width)
	assert.Equal(t, 4, state.Height)
	if assert.NotNil(t, state.Apple) {
		assert.Equal(t, Point{X: 4, Y: 3}, *state.Apple)
	}
	require.Len(t, state.Snakes, 1)
	assert.Equal(t, SnakeState{
		ID:        7,
		Body:      []Point{{X: 1, Y: 1}, {X: 2, Y: 1}},
		Direction: Right,
		Alive:     true,
		Score:     3,
	}, state.Snakes[0])
}

func TestGameGetStateReturnsNilAppleWhenThereIsNoApple(t *testing.T) {
	g, err := New(Config{Width: 3, Height: 2, InitialLength: 1})
	require.NoError(t, err)

	state := g.GetState()

	assert.Nil(t, state.Apple)
}

func TestGameGetStateDoesNotExposeMutableGameData(t *testing.T) {
	g, err := New(Config{Width: 4, Height: 2, InitialLength: 1})
	require.NoError(t, err)

	g.apple = &Apple{Point: Point{X: 3, Y: 1}}
	g.snakes[1] = newSnake([]Point{{X: 1, Y: 0}}, Right)

	state := g.GetState()
	require.Len(t, state.Snakes, 1)
	require.NotNil(t, state.Apple)

	state.Snakes[0].Body[0] = Point{X: 0, Y: 0}
	*state.Apple = Point{X: 0, Y: 1}

	assert.Equal(t, Point{X: 1, Y: 0}, g.snakes[1].body[0])
	assert.Equal(t, Point{X: 3, Y: 1}, g.apple.Point)
}

func TestGameGetStateSortsSnakesByID(t *testing.T) {
	g, err := New(Config{Width: 4, Height: 2, InitialLength: 1})
	require.NoError(t, err)

	g.apple = &Apple{Point: Point{X: 3, Y: 1}}
	g.snakes[9] = newSnake([]Point{{X: 1, Y: 0}}, Right)
	g.snakes[2] = newSnake([]Point{{X: 2, Y: 0}}, Left)

	state := g.GetState()

	require.Len(t, state.Snakes, 2)
	assert.Equal(t, SnakeID(2), state.Snakes[0].ID)
	assert.Equal(t, SnakeID(9), state.Snakes[1].ID)
}
