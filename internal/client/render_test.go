package client

import (
	"online-snake/internal/protocol"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRender(t *testing.T) {
	state := protocol.GameState{
		Width:  3,
		Height: 2,
		Apple:  &protocol.Point{X: 2, Y: 0},
		Snakes: []protocol.SnakeState{
			{
				Body: []protocol.Point{
					{X: 0, Y: 1},
					{X: 1, Y: 1},
				},
			},
		},
	}

	expectedResult := "..@\noO.\n"

	gotResult := Render(state)

	assert.Equal(t, expectedResult, gotResult)
}

func TestScoreForSnake(t *testing.T) {
	state := protocol.GameState{
		Snakes: []protocol.SnakeState{
			{ID: 1, Score: 3},
			{ID: 2, Score: 7},
		},
	}

	assert.Equal(t, 7, ScoreForSnake(state, 2))
	assert.Equal(t, 0, ScoreForSnake(state, 10))
}
