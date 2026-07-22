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

	expectedResult := "..@\noo.\n"

	gotResult := Render(state)

	assert.Equal(t, expectedResult, gotResult)
}
