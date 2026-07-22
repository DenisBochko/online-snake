package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"online-snake/internal/protocol"

	"github.com/eiannone/keyboard"
)

var ErrQuit = errors.New("quit requested")

type Client struct {
	conn net.Conn
}

func New(conn net.Conn) *Client {
	return &Client{
		conn: conn,
	}
}

func (c *Client) Receive(
	ctx context.Context,
	states chan<- protocol.GameState,
) error {
	done := make(chan struct{})
	defer close(done)

	go func() {
		select {
		case <-ctx.Done():
			_ = c.conn.Close()
		case <-done:
		}
	}()

	decoder := json.NewDecoder(c.conn)

	for {
		var message protocol.Message
		if err := decoder.Decode(&message); err != nil {
			if ctx.Err() != nil {
				return nil
			}

			return fmt.Errorf("failed to decode message: %w", err)
		}

		if message.Type != protocol.StateMessage {
			continue
		}

		var state protocol.GameState
		if err := message.UnmarshalPayload(&state); err != nil {
			return err
		}

		select {
		case states <- state:
		case <-ctx.Done():
			return nil
		}
	}
}

func SendInputs(ctx context.Context, conn net.Conn) error {
	keysEvents, err := keyboard.GetKeys(10)
	if err != nil {
		return err
	}

	defer func() {
		_ = keyboard.Close()
	}()

	encoder := json.NewEncoder(conn)

	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-keysEvents:
			if !ok {
				return nil
			}
			if event.Err != nil {
				return event.Err
			}

			var direction string

			switch event.Rune {
			case 'q':
				return ErrQuit
			case 'w':
				direction = "up"
			case 's':
				direction = "down"
			case 'a':
				direction = "left"
			case 'd':
				direction = "right"
			default:
				continue
			}

			input := protocol.Input{
				Direction: direction,
			}

			msg, err := protocol.NewMessage(
				protocol.InputMessage,
				input,
			)
			if err != nil {
				return fmt.Errorf("failed to create input message: %w", err)
			}

			if err := encoder.Encode(msg); err != nil {
				return fmt.Errorf("failed to encode message: %w", err)
			}
		}
	}
}
