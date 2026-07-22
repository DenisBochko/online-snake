package client

import "online-snake/internal/protocol"

func Render(state protocol.GameState) string {
	screen := NewScreen(state.Height, state.Width)

	if state.Apple != nil {
		screen.SetValue(*state.Apple, "@")
	}

	for _, snake := range state.Snakes {
		for _, pixel := range snake.Body {
			screen.SetValue(pixel, "o")
		}
	}

	return screen.ToString()
}
