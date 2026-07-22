package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"online-snake/internal/client"
	"online-snake/internal/protocol"
	"os/signal"
	"syscall"
)

const (
	network = "tcp"
	port    = ":8080"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	conn, err := net.Dial("tcp", ":8080")
	if err != nil {
		fmt.Printf("failed connect to server: %v\n", err)
		return
	}
	defer conn.Close()

	c := client.New(conn)

	states := make(chan protocol.GameState, 1)

	receiveErrors := make(chan error, 1)

	go func() {
		receiveErrors <- c.Receive(ctx, states)
	}()

	inputErrors := make(chan error, 1)

	go func() {
		inputErrors <- client.SendInputs(ctx, conn)
	}()

	for {
		select {
		case state := <-states:
			clearConsole()
			fmt.Print(client.Render(state))

		case err := <-receiveErrors:
			if err != nil && ctx.Err() == nil {
				log.Printf("receive state: %v", err)
			}
			return
		case err := <-inputErrors:
			if errors.Is(err, client.ErrQuit) {
				return
			}
			if err != nil && ctx.Err() == nil {
				log.Printf("send input: %v", err)
			}
			return
		case <-ctx.Done():
			return
		}
	}
}

func clearConsole() {
	fmt.Print("\033[H\033[2J")
}
