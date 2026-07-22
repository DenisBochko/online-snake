package server

import (
	"testing"

	"online-snake/internal/game"
	"online-snake/internal/protocol"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetNetStateFromGameState(t *testing.T) {
	apple := game.Point{X: 4, Y: 3}
	state := game.State{
		Width:  5,
		Height: 4,
		Apple:  &apple,
		Snakes: []game.SnakeState{
			{
				ID:        7,
				Body:      []game.Point{{X: 1, Y: 1}, {X: 2, Y: 1}},
				Direction: game.Left,
				Alive:     true,
				Score:     3,
			},
		},
	}

	got := getNetStateFromGameState(state)
	want := protocol.GameState{
		Width:  5,
		Height: 4,
		Apple:  &protocol.Point{X: 4, Y: 3},
		Snakes: []protocol.SnakeState{
			{
				ID:        7,
				Body:      []protocol.Point{{X: 1, Y: 1}, {X: 2, Y: 1}},
				Direction: "left",
				Alive:     true,
				Score:     3,
			},
		},
	}

	assert.Equal(t, want, got)
}

func TestGetNetStateFromGameStateReturnsNilApple(t *testing.T) {
	got := getNetStateFromGameState(game.State{Width: 3, Height: 2})

	assert.Nil(t, got.Apple)
}

func TestGetNetStateFromGameStateCopiesMutableData(t *testing.T) {
	apple := game.Point{X: 3, Y: 1}
	state := game.State{
		Apple: &apple,
		Snakes: []game.SnakeState{
			{ID: 1, Body: []game.Point{{X: 1, Y: 0}}},
		},
	}

	got := getNetStateFromGameState(state)
	require.NotNil(t, got.Apple)

	got.Apple.X = 0
	got.Snakes[0].Body[0].X = 0

	assert.Equal(t, game.Point{X: 3, Y: 1}, *state.Apple)
	assert.Equal(t, game.Point{X: 1, Y: 0}, state.Snakes[0].Body[0])
}

func TestDirectionFromString(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		direction game.Direction
		wantErr   error
	}{
		{
			name:      "up",
			value:     "up",
			direction: game.Up,
			wantErr:   nil,
		},
		{
			name:      "down",
			value:     "down",
			direction: game.Down,
			wantErr:   nil,
		},
		{
			name:      "left",
			value:     "left",
			direction: game.Left,
			wantErr:   nil,
		},
		{
			name:      "right",
			value:     "right",
			direction: game.Right,
			wantErr:   nil,
		},
		{
			name:      "error",
			value:     "minions like bananas",
			direction: game.Direction(0),
			wantErr:   ErrInvalidDirection,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRes, gotErr := directionFromString(tt.value)

			assert.Equal(t, tt.direction, gotRes)
			assert.ErrorIs(t, gotErr, tt.wantErr)
		})
	}
}
