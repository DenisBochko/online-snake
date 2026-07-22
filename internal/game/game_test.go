package game

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGameAddSnake(t *testing.T) {
	g, err := New(Config{Width: 8, Height: 4, InitialLength: 3})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	id, err := g.AddSnake()
	if err != nil {
		t.Fatalf("AddSnake() error = %v", err)
	}

	if id != 1 {
		t.Errorf("AddSnake() ID = %d, want 1", id)
	}

	s, ok := g.snakes[id]
	if !ok {
		t.Fatalf("snake with ID %d was not stored", id)
	}

	if !s.alive {
		t.Error("new snake must be alive")
	}

	if len(s.body) != g.config.InitialLength {
		t.Errorf("snake length = %d, want %d", len(s.body), g.config.InitialLength)
	}

	if g.apple == nil {
		t.Fatal("AddSnake() must create an apple")
	}

	for _, point := range s.body {
		if point.X < 0 || point.X >= g.config.Width || point.Y < 0 || point.Y >= g.config.Height {
			t.Errorf("snake contains point outside board: %+v", point)
		}
	}

	for _, point := range s.body {
		if point == g.apple.Point {
			t.Errorf("apple overlaps snake at %+v", point)
		}
	}
}

func TestGameAddSnakeCreatesNonOverlappingSnakes(t *testing.T) {
	g, err := New(Config{Width: 10, Height: 2, InitialLength: 3})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	firstID, err := g.AddSnake()
	if err != nil {
		t.Fatalf("first AddSnake() error = %v", err)
	}

	secondID, err := g.AddSnake()
	if err != nil {
		t.Fatalf("second AddSnake() error = %v", err)
	}

	if firstID == secondID {
		t.Errorf("snake IDs must be unique, both are %d", firstID)
	}

	occupied := make(map[Point]SnakeID)
	for id, s := range g.snakes {
		for _, point := range s.body {
			if otherID, exists := occupied[point]; exists {
				t.Errorf("snakes %d and %d overlap at %+v", id, otherID, point)
			}
			occupied[point] = id
		}
	}
}

func TestGameAddSnakeReturnsErrorWhenNoPositionExists(t *testing.T) {
	g, err := New(Config{Width: 3, Height: 1, InitialLength: 2})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if _, err := g.AddSnake(); err != nil {
		t.Fatalf("first AddSnake() error = %v", err)
	}

	if _, err := g.AddSnake(); !errors.Is(err, ErrNoFreePosition) {
		t.Errorf("second AddSnake() error = %v, want %v", err, ErrNoFreePosition)
	}
}

func TestGameAddSnakeKeepsExistingAppleAndDoesNotSpawnOnIt(t *testing.T) {
	g, err := New(Config{Width: 6, Height: 1, InitialLength: 2})
	require.NoError(t, err)

	g.snakes[1] = newSnake([]Point{{X: 0, Y: 0}, {X: 1, Y: 0}}, Right)
	g.nextSnakeID = 2
	applePoint := Point{X: 2, Y: 0}
	g.apple = &Apple{Point: applePoint}

	id, err := g.AddSnake()
	require.NoError(t, err)

	assert.Equal(t, SnakeID(2), id)
	assert.Equal(t, applePoint, g.apple.Point)
	for _, point := range g.snakes[id].body {
		assert.NotEqual(t, applePoint, point, "snake must not spawn on the apple")
	}
}

func TestGameAddSnakeRollsBackWhenAppleCannotBePlaced(t *testing.T) {
	g, err := New(Config{Width: 1, Height: 1, InitialLength: 1})
	require.NoError(t, err)

	id, err := g.AddSnake()

	assert.Zero(t, id)
	assert.ErrorIs(t, err, ErrNoFreePosition)
	assert.Empty(t, g.snakes)
	assert.Nil(t, g.apple)
	assert.Equal(t, SnakeID(1), g.nextSnakeID)
}

func TestGameAddSnakeDoesNotPlaceBodyOutsideBoard(t *testing.T) {
	g, err := New(Config{Width: 5, Height: 1, InitialLength: 3})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	// После этой змейки на поле остаются только две клетки — (3, 0) и (4, 0).
	// Новой змейке длины 3 места нет.
	g.snakes[42] = newSnake([]Point{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0}}, Right)

	if _, err := g.AddSnake(); !errors.Is(err, ErrNoFreePosition) {
		t.Errorf("AddSnake() error = %v, want %v", err, ErrNoFreePosition)
	}
}

func TestGameChangeDirection(t *testing.T) {
	tests := []struct {
		name         string
		id           SnakeID
		NewDirection Direction
		wantErr      error
	}{
		{
			name:         "successful",
			id:           1,
			NewDirection: Up,
			wantErr:      nil,
		},
		{
			name:         "snake not found",
			id:           999,
			NewDirection: Down,
			wantErr:      ErrUnknownSnake,
		},
	}

	g, err := New(Config{Width: 5, Height: 3, InitialLength: 3})
	require.NoError(t, err)

	_, err = g.AddSnake()
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := g.ChangeDirection(tt.id, tt.NewDirection)

			if tt.wantErr != nil {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGameTickMovesAliveSnake(t *testing.T) {
	g, err := New(Config{Width: 5, Height: 2, InitialLength: 3})
	require.NoError(t, err)

	id, err := g.AddSnake()
	require.NoError(t, err)
	g.apple = &Apple{Point: Point{X: 4, Y: 1}}

	events := g.Tick()

	assert.Empty(t, events)
	assert.Equal(t, []Point{
		{X: 1, Y: 0},
		{X: 2, Y: 0},
		{X: 3, Y: 0},
	}, g.snakes[id].body)
	assert.True(t, g.snakes[id].alive)
}

func TestGameTickGrowsSnakeWhenItEatsApple(t *testing.T) {
	g, err := New(Config{Width: 4, Height: 2, InitialLength: 1})
	require.NoError(t, err)

	const id SnakeID = 1
	g.snakes[id] = newSnake([]Point{{X: 1, Y: 0}}, Right)
	g.apple = &Apple{Point: Point{X: 2, Y: 0}}

	events := g.Tick()

	assert.Equal(t, []Event{{Type: AppleEaten, SnakeID: id}}, events)
	assert.Equal(t, 1, g.snakes[id].score)
	assert.Equal(t, []Point{{X: 1, Y: 0}, {X: 2, Y: 0}}, g.snakes[id].body)
}

func TestGameTickRespawnsAppleOutsideSnakeBody(t *testing.T) {
	g, err := New(Config{Width: 4, Height: 1, InitialLength: 1})
	require.NoError(t, err)

	const id SnakeID = 1
	g.snakes[id] = newSnake([]Point{{X: 1, Y: 0}}, Right)
	g.apple = &Apple{Point: Point{X: 2, Y: 0}}

	g.Tick()

	if assert.NotNil(t, g.apple) {
		assert.NotEqual(t, Point{X: 2, Y: 0}, g.apple.Point)
		for _, point := range g.snakes[id].body {
			assert.NotEqual(t, point, g.apple.Point, "apple must not overlap the snake")
		}
	}
}

func TestGameTickRemovesAppleWhenBoardBecomesFull(t *testing.T) {
	g, err := New(Config{Width: 2, Height: 1, InitialLength: 1})
	require.NoError(t, err)

	const id SnakeID = 1
	g.snakes[id] = newSnake([]Point{{X: 0, Y: 0}}, Right)
	g.apple = &Apple{Point: Point{X: 1, Y: 0}}

	events := g.Tick()

	assert.Equal(t, []Event{{Type: AppleEaten, SnakeID: id}}, events)
	assert.Nil(t, g.apple)
	assert.Equal(t, []Point{{X: 0, Y: 0}, {X: 1, Y: 0}}, g.snakes[id].body)
}

func TestGameTickDoesNotLetDeadSnakesEatApple(t *testing.T) {
	g, err := New(Config{Width: 3, Height: 1, InitialLength: 1})
	require.NoError(t, err)

	g.snakes[1] = newSnake([]Point{{X: 0, Y: 0}}, Right)
	g.snakes[2] = newSnake([]Point{{X: 2, Y: 0}}, Left)
	g.apple = &Apple{Point: Point{X: 1, Y: 0}}

	events := g.Tick()

	assert.Equal(t, []Event{
		{Type: SnakeDied, SnakeID: 1},
		{Type: SnakeDied, SnakeID: 2},
	}, events)
	assert.Zero(t, g.snakes[1].score)
	assert.Zero(t, g.snakes[2].score)
}

func TestGameTickKillsSnakeAtBoardEdge(t *testing.T) {
	g, err := New(Config{Width: 3, Height: 1, InitialLength: 1})
	require.NoError(t, err)

	const id SnakeID = 7
	g.snakes[id] = newSnake([]Point{{X: 2, Y: 0}}, Right)

	events := g.Tick()

	assert.Equal(t, []Event{{Type: SnakeDied, SnakeID: id}}, events)
	assert.False(t, g.snakes[id].alive)
	assert.Equal(t, []Point{{X: 2, Y: 0}}, g.snakes[id].body)
}

func TestGameTickDoesNotMoveDeadSnake(t *testing.T) {
	g, err := New(Config{Width: 3, Height: 1, InitialLength: 1})
	require.NoError(t, err)

	const id SnakeID = 7
	g.snakes[id] = newSnake([]Point{{X: 2, Y: 0}}, Right)

	firstEvents := g.Tick()
	secondEvents := g.Tick()

	assert.Equal(t, []Event{{Type: SnakeDied, SnakeID: id}}, firstEvents)
	assert.Empty(t, secondEvents)
	assert.Equal(t, []Point{{X: 2, Y: 0}}, g.snakes[id].body)
}

func TestGameTickKillsSnakeWhenItHitsItsBody(t *testing.T) {
	g, err := New(Config{Width: 4, Height: 4, InitialLength: 1})
	require.NoError(t, err)

	const id SnakeID = 11
	g.snakes[id] = newSnake([]Point{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
		{X: 0, Y: 1},
	}, Right)

	events := g.Tick()

	assert.Equal(t, []Event{{Type: SnakeDied, SnakeID: id}}, events)
	assert.False(t, g.snakes[id].alive)
	assert.Equal(t, []Point{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 1, Y: 1},
		{X: 0, Y: 1},
	}, g.snakes[id].body)
}

func TestGameTickAllowsSnakeToMoveIntoItsTail(t *testing.T) {
	g, err := New(Config{Width: 3, Height: 3, InitialLength: 1})
	require.NoError(t, err)

	const id SnakeID = 12
	g.snakes[id] = newSnake([]Point{
		{X: 0, Y: 0},
		{X: 0, Y: 1},
		{X: 1, Y: 1},
		{X: 1, Y: 0},
	}, Left)

	events := g.Tick()

	assert.Empty(t, events)
	assert.True(t, g.snakes[id].alive)
	assert.Equal(t, []Point{
		{X: 0, Y: 1},
		{X: 1, Y: 1},
		{X: 1, Y: 0},
		{X: 0, Y: 0},
	}, g.snakes[id].body)
}

func TestGameTickKillsSnakeWhenItHitsAnotherSnake(t *testing.T) {
	g, err := New(Config{Width: 4, Height: 3, InitialLength: 1})
	require.NoError(t, err)

	g.snakes[1] = newSnake([]Point{{X: 1, Y: 0}}, Right)
	g.snakes[2] = newSnake([]Point{{X: 2, Y: 0}}, Down)

	events := g.Tick()

	assert.Equal(t, []Event{{Type: SnakeDied, SnakeID: 1}}, events)
	assert.False(t, g.snakes[1].alive)
	assert.True(t, g.snakes[2].alive)
}

func TestGameTickKillsBothSnakesWhenHeadsMeet(t *testing.T) {
	g, err := New(Config{Width: 3, Height: 3, InitialLength: 1})
	require.NoError(t, err)

	g.snakes[1] = newSnake([]Point{{X: 0, Y: 1}}, Right)
	g.snakes[2] = newSnake([]Point{{X: 2, Y: 1}}, Left)

	events := g.Tick()

	assert.Equal(t, []Event{
		{Type: SnakeDied, SnakeID: 1},
		{Type: SnakeDied, SnakeID: 2},
	}, events)
	assert.False(t, g.snakes[1].alive)
	assert.False(t, g.snakes[2].alive)
}

func TestGameTickKillsBothSnakesWhenHeadsSwapPositions(t *testing.T) {
	g, err := New(Config{Width: 3, Height: 3, InitialLength: 1})
	require.NoError(t, err)

	g.snakes[1] = newSnake([]Point{{X: 0, Y: 1}}, Right)
	g.snakes[2] = newSnake([]Point{{X: 1, Y: 1}}, Left)

	events := g.Tick()

	assert.Equal(t, []Event{
		{Type: SnakeDied, SnakeID: 1},
		{Type: SnakeDied, SnakeID: 2},
	}, events)
	assert.False(t, g.snakes[1].alive)
	assert.False(t, g.snakes[2].alive)
}

func TestGameRemoveSnake(t *testing.T) {
	g, err := New(Config{Width: 3, Height: 3, InitialLength: 1})
	require.NoError(t, err)

	snakeID, err := g.AddSnake()
	require.NoError(t, err)

	assert.Equal(t, g.snakes[snakeID].body, []Point{{0, 0}})

	g.RemoveSnake(snakeID)

	assert.Len(t, g.snakes, 0)

	g.RemoveSnake(999)
}
