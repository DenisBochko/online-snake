package game

// Direction направление движения змейки.
type Direction uint8

const (
	Up Direction = iota
	Down
	Right
	Left
)
