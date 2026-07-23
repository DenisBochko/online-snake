package client

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	"online-snake/internal/protocol"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientReceiveDeliversStateAndStopsOnContextCancellation(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := New(clientConn)
	states := make(chan protocol.GameState, 1)
	errs := make(chan error, 1)

	go func() {
		errs <- c.Receive(ctx, states)
	}()

	wantState := protocol.GameState{
		Width:  3,
		Height: 2,
		Apple:  &protocol.Point{X: 2, Y: 0},
		Snakes: []protocol.SnakeState{
			{
				ID:        1,
				Body:      []protocol.Point{{X: 0, Y: 1}},
				Direction: "right",
				Alive:     true,
			},
		},
	}

	message, err := protocol.NewMessage(protocol.StateMessage, wantState)
	require.NoError(t, err)
	require.NoError(t, json.NewEncoder(serverConn).Encode(message))

	select {
	case gotState := <-states:
		assert.Equal(t, wantState, gotState)
	case <-time.After(time.Second):
		t.Fatal("state was not received")
	}

	cancel()

	select {
	case err := <-errs:
		assert.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("Receive() did not stop after context cancellation")
	}
}

func TestClientReceiveReturnsGameOver(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()
	defer clientConn.Close()

	c := New(clientConn)
	errs := make(chan error, 1)

	go func() {
		errs <- c.Receive(context.Background(), make(chan protocol.GameState))
	}()

	message, err := protocol.NewMessage(
		protocol.GameOverMessage,
		protocol.GameOver{Message: "your snake crashed"},
	)
	require.NoError(t, err)
	require.NoError(t, json.NewEncoder(serverConn).Encode(message))

	select {
	case err := <-errs:
		assert.ErrorIs(t, err, ErrGameOver)
	case <-time.After(time.Second):
		t.Fatal("Receive() did not return game over")
	}
}

func TestClientReceiveSavesSnakeIDFromWelcome(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()
	defer clientConn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c := New(clientConn)
	errs := make(chan error, 1)

	go func() {
		errs <- c.Receive(ctx, make(chan protocol.GameState))
	}()

	message, err := protocol.NewMessage(
		protocol.WelcomeMessage,
		protocol.Welcome{SnakeID: 42},
	)
	require.NoError(t, err)
	require.NoError(t, json.NewEncoder(serverConn).Encode(message))

	require.Eventually(t, func() bool {
		snakeID, ok := c.SnakeID()
		return ok && snakeID == 42
	}, time.Second, 10*time.Millisecond)

	cancel()

	select {
	case err := <-errs:
		assert.NoError(t, err)
	case <-time.After(time.Second):
		t.Fatal("Receive() did not stop after context cancellation")
	}
}
