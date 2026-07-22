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
