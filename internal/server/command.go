package server

import "online-snake/internal/game"

type inputCommand struct {
	snakeID   game.SnakeID
	direction game.Direction
}
