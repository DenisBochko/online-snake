package client

import "online-snake/internal/protocol"

func ScoreForSnake(state protocol.GameState, snakeID uint64) int {
	for _, snake := range state.Snakes {
		if snake.ID == snakeID {
			return snake.Score
		}
	}

	return 0
}

func Render(state protocol.GameState) string {
	screen := NewScreen(state.Height, state.Width)

	if state.Apple != nil {
		screen.SetValue(*state.Apple, "@")
	}

	for _, snake := range state.Snakes {
		for index, pixel := range snake.Body {
			value := "o"
			if index == len(snake.Body)-1 {
				value = "O"
			}

			screen.SetValue(pixel, value)
		}
	}

	return screen.ToString()
}
