package server

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	"online-snake/internal/game"
	"online-snake/internal/protocol"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleConnectionForwardsInputAndReportsDisconnect(t *testing.T) {
	serverConn, clientConn := net.Pipe()

	s := &Server{
		inputs:      make(chan inputCommand, 1),
		disconnects: make(chan game.SnakeID, 1),
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const snakeID game.SnakeID = 42

	done := make(chan struct{})
	go func() {
		s.handleConnection(ctx, serverConn, snakeID)
		close(done)
	}()

	message, err := protocol.NewMessage(
		protocol.InputMessage,
		protocol.Input{Direction: "left"},
	)
	require.NoError(t, err)
	require.NoError(t, json.NewEncoder(clientConn).Encode(message))

	select {
	case command := <-s.inputs:
		assert.Equal(t, snakeID, command.snakeID)
		assert.Equal(t, game.Left, command.direction)
	case <-time.After(time.Second):
		t.Fatal("input command was not received")
	}

	require.NoError(t, clientConn.Close())

	select {
	case disconnectedID := <-s.disconnects:
		assert.Equal(t, snakeID, disconnectedID)
	case <-time.After(time.Second):
		t.Fatal("disconnect was not reported")
	}

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handleConnection did not stop")
	}
}

func TestHandleGameEventsSendsGameOverAndRemovesSnake(t *testing.T) {
	g, err := game.New(game.Config{Width: 5, Height: 5, InitialLength: 3})
	require.NoError(t, err)

	snakeID, err := g.AddSnake()
	require.NoError(t, err)

	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	s := &Server{
		game:    g,
		clients: map[game.SnakeID]net.Conn{snakeID: serverConn},
	}

	done := make(chan struct{})
	go func() {
		s.handleGameEvents([]game.Event{{Type: game.SnakeDied, SnakeID: snakeID}})
		close(done)
	}()

	var message protocol.Message
	require.NoError(t, json.NewDecoder(clientConn).Decode(&message))
	assert.Equal(t, protocol.GameOverMessage, message.Type)

	var gameOver protocol.GameOver
	require.NoError(t, message.UnmarshalPayload(&gameOver))
	assert.Equal(t, "your snake crashed", gameOver.Message)

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handleGameEvents did not stop")
	}

	assert.ErrorIs(t, g.ChangeDirection(snakeID, game.Left), game.ErrUnknownSnake)
}
