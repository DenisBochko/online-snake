package game

type SnakeID uint64

type SnakeState struct {
	ID        SnakeID
	Body      []Point // последняя точка — голова
	Direction Direction
	Alive     bool
	Score     int
}

type State struct {
	Width  int
	Height int
	Apple  *Point
	Snakes []SnakeState
}
