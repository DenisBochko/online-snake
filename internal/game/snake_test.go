package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSnakeNextHead(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
		want      Point
	}{
		{name: "up", direction: Up, want: Point{X: 4, Y: 2}},
		{name: "down", direction: Down, want: Point{X: 4, Y: 4}},
		{name: "right", direction: Right, want: Point{X: 5, Y: 3}},
		{name: "left", direction: Left, want: Point{X: 3, Y: 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSnake([]Point{{X: 4, Y: 3}}, tt.direction)

			if got := s.nextHead(); got != tt.want {
				t.Errorf("nextHead() = %+v, want %+v", got, tt.want)
			}

			if got := s.head(); got != (Point{X: 4, Y: 3}) {
				t.Errorf("nextHead() changed snake head to %+v", got)
			}
		})
	}
}

func TestSnakeMove(t *testing.T) {
	tests := []struct {
		name     string
		grow     bool
		wantBody []Point
	}{
		{
			name:     "normal move removes tail",
			grow:     false,
			wantBody: []Point{{X: 2, Y: 1}, {X: 3, Y: 1}, {X: 4, Y: 1}},
		},
		{
			name:     "growing move keeps tail",
			grow:     true,
			wantBody: []Point{{X: 1, Y: 1}, {X: 2, Y: 1}, {X: 3, Y: 1}, {X: 4, Y: 1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSnake([]Point{{X: 1, Y: 1}, {X: 2, Y: 1}, {X: 3, Y: 1}}, Right)
			s.move(tt.grow)

			assert.Equal(t, tt.wantBody, s.body, "body after move")
		})
	}
}

func TestSnakeMoveWithLengthOne(t *testing.T) {
	s := newSnake([]Point{{X: 1, Y: 1}}, Right)

	s.move(false)

	assert.Equal(t, []Point{{X: 2, Y: 1}}, s.body, "body after move")
}

func TestSnakeChangeDirection(t *testing.T) {
	tests := []struct {
		name      string
		current   Direction
		requested Direction
		want      Direction
	}{
		{name: "turn left from up", current: Up, requested: Left, want: Left},
		{name: "turn right from up", current: Up, requested: Right, want: Right},
		{name: "cannot reverse up to down", current: Up, requested: Down, want: Up},
		{name: "cannot reverse left to right", current: Left, requested: Right, want: Left},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSnake([]Point{{X: 1, Y: 1}}, tt.current)
			s.changeDirection(tt.requested)

			if s.direction != tt.want {
				t.Errorf("direction = %v, want %v", s.direction, tt.want)
			}
		})
	}
}
