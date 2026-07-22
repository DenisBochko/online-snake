package game

type snake struct {
	body      []Point
	direction Direction
	alive     bool
	score     int
}

// newSnake создаёт новую змейку с заданным телом и направлением движения.
func newSnake(body []Point, direction Direction) *snake {
	return &snake{
		body:      body,
		direction: direction,
		alive:     true,
		score:     0,
	}
}

// head возвращает последнюю точку тела. (является головой)
func (s *snake) head() Point {
	return s.body[len(s.body)-1]
}

// changeDirection изменяет направление движения змейки.
func (s *snake) changeDirection(direction Direction) {
	if s.direction == Up && direction == Down {
		return
	}
	if s.direction == Down && direction == Up {
		return
	}
	if s.direction == Right && direction == Left {
		return
	}
	if s.direction == Left && direction == Right {
		return
	}

	s.direction = direction
}

// nextHead вычисляет следующую позицию, но ничего не меняет.
func (s *snake) nextHead() Point {
	switch s.direction {
	case Up:
		return Point{
			X: s.head().X,
			Y: s.head().Y - 1,
		}
	case Down:
		return Point{
			X: s.head().X,
			Y: s.head().Y + 1,
		}
	case Right:
		return Point{
			X: s.head().X + 1,
			Y: s.head().Y,
		}
	case Left:
		return Point{
			X: s.head().X - 1,
			Y: s.head().Y,
		}
	}

	return s.head()
}

// move перемещает змейку в направлении её головы.
// Если grow = true, то хвост не удаляется.
func (s *snake) move(grow bool) {
	nextHead := s.nextHead()

	if !grow {
		s.body = s.body[1:]
	}

	s.body = append(s.body, nextHead)
}

func (s *snake) hitsBody(point Point) bool {
	// не включаем хвост
	for _, p := range s.body[1:] {
		if p == point {
			return true
		}
	}
	return false
}

func (s *snake) contains(point Point) bool {
	for _, p := range s.body {
		if p == point {
			return true
		}
	}

	return false
}
