package game

import "math/rand/v2"

type Apple struct {
	Point
}

// CreateApple создаёт яблоко в случайной свободной клетке поля.
func CreateApple(width, height int, occupied map[Point]struct{}) (Apple, error) {
	freePoints := make([]Point, 0, width*height)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			point := Point{X: x, Y: y}
			if _, isOccupied := occupied[point]; !isOccupied {
				freePoints = append(freePoints, point)
			}
		}
	}

	if len(freePoints) == 0 {
		return Apple{}, ErrNoFreePosition
	}

	return Apple{Point: freePoints[rand.IntN(len(freePoints))]}, nil
}
