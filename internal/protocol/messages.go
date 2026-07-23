package protocol

import (
	"encoding/json"
	"fmt"
)

type MessageType string

const (
	InputMessage    MessageType = "input"
	WelcomeMessage  MessageType = "welcome"
	StateMessage    MessageType = "state"
	GameOverMessage MessageType = "game_over"
	ErrorMessage    MessageType = "error"
)

type Message struct {
	Type    MessageType     `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func NewMessage(messageType MessageType, payload any) (Message, error) {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return Message{}, fmt.Errorf("failed to marshal payload: %w", err)
	}

	return Message{
		Type:    messageType,
		Payload: payloadJSON,
	}, nil
}

func (m Message) UnmarshalPayload(target any) error {
	if err := json.Unmarshal(m.Payload, target); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	return nil
}

type Input struct {
	Direction string `json:"direction"`
}

type Welcome struct {
	SnakeID uint64 `json:"snake_id"`
}

type Error struct {
	Message string `json:"message"`
}

type GameOver struct {
	Message string `json:"message"`
}

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type SnakeState struct {
	ID        uint64  `json:"id"`
	Body      []Point `json:"body"`
	Direction string  `json:"direction"`
	Alive     bool    `json:"alive"`
	Score     int     `json:"score"`
}

type GameState struct {
	Width  int          `json:"width"`
	Height int          `json:"height"`
	Apple  *Point       `json:"apple"`
	Snakes []SnakeState `json:"snakes"`
}
