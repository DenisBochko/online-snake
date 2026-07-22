package server

import (
	"errors"
	"online-snake/internal/game"
	"online-snake/internal/protocol"
)

var ErrInvalidDirection = errors.New("invalid direction")

func getNetStateFromGameState(state game.State) protocol.GameState {
	snakes := make([]protocol.SnakeState, 0, len(state.Snakes))

	for _, snake := range state.Snakes {
		var snakeState protocol.SnakeState

		snakeState.ID = uint64(snake.ID)
		snakeState.Alive = snake.Alive
		snakeState.Score = snake.Score
		snakeState.Direction = directionToString(snake.Direction)

		snakePoints := make([]protocol.Point, 0, len(snake.Body))
		for _, p := range snake.Body {
			snakePoints = append(snakePoints, protocol.Point{
				X: p.X, Y: p.Y,
			})
		}

		snakeState.Body = snakePoints

		snakes = append(snakes, snakeState)
	}

	var apple *protocol.Point

	if state.Apple != nil {
		applePoint := protocol.Point{
			X: state.Apple.X,
			Y: state.Apple.Y,
		}
		apple = &applePoint
	}

	return protocol.GameState{
		Width:  state.Width,
		Height: state.Height,
		Apple:  apple,
		Snakes: snakes,
	}
}

func directionToString(direction game.Direction) string {
	switch direction {
	case game.Up:
		return "up"
	case game.Down:
		return "down"
	case game.Left:
		return "left"
	case game.Right:
		return "right"
	default:
		return ""
	}
}

func directionFromString(value string) (game.Direction, error) {
	switch value {
	case "up":
		return game.Up, nil
	case "down":
		return game.Down, nil
	case "left":
		return game.Left, nil
	case "right":
		return game.Right, nil
	default:
		return 0, ErrInvalidDirection
	}
}
