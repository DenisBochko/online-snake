package game

import (
	"errors"
	"testing"
)

func TestCreateAppleUsesOnlyFreeCell(t *testing.T) {
	occupied := map[Point]struct{}{
		{X: 0, Y: 0}: {},
		{X: 1, Y: 0}: {},
		{X: 0, Y: 1}: {},
	}

	apple, err := CreateApple(2, 2, occupied)

	if err != nil {
		t.Fatalf("CreateApple() error = %v", err)
	}

	if apple.Point != (Point{X: 1, Y: 1}) {
		t.Errorf("CreateApple() = %+v, want point (1, 1)", apple.Point)
	}
}

func TestCreateAppleIsInsideBoardAndDoesNotOverlap(t *testing.T) {
	occupied := map[Point]struct{}{
		{X: 0, Y: 0}: {},
		{X: 1, Y: 1}: {},
	}

	apple, err := CreateApple(3, 2, occupied)

	if err != nil {
		t.Fatalf("CreateApple() error = %v", err)
	}

	if apple.X < 0 || apple.X >= 3 || apple.Y < 0 || apple.Y >= 2 {
		t.Errorf("CreateApple() returned point outside board: %+v", apple.Point)
	}

	if _, isOccupied := occupied[apple.Point]; isOccupied {
		t.Errorf("CreateApple() returned occupied point: %+v", apple.Point)
	}
}

func TestCreateAppleReturnsErrorWhenBoardIsFull(t *testing.T) {
	occupied := map[Point]struct{}{
		{X: 0, Y: 0}: {},
		{X: 1, Y: 0}: {},
		{X: 0, Y: 1}: {},
		{X: 1, Y: 1}: {},
	}

	_, err := CreateApple(2, 2, occupied)

	if !errors.Is(err, ErrNoFreePosition) {
		t.Errorf("CreateApple() error = %v, want %v", err, ErrNoFreePosition)
	}
}
