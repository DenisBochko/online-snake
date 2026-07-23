package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"online-snake/internal/client"
	"online-snake/internal/protocol"
	"os/signal"
	"syscall"
	"time"
)

const defaultServerAddress = "127.0.0.1:8080"

func main() {
	serverAddress := flag.String(
		"server",
		defaultServerAddress,
		"TCP address of the snake server, for example 192.168.1.10:8080",
	)
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	for {
		err := runClient(ctx, *serverAddress)
		switch {
		case err == nil || errors.Is(err, client.ErrQuit):
			return
		case errors.Is(err, client.ErrGameOver):
			clearConsole()
			fmt.Println("GAME OVER")
			fmt.Println("Переподключаемся к серверу...")

			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		default:
			if ctx.Err() == nil {
				log.Printf("client stopped: %v", err)
			}
			return
		}
	}
}

func runClient(ctx context.Context, serverAddress string) error {
	conn, err := net.Dial("tcp", serverAddress)
	if err != nil {
		return fmt.Errorf("connect to server: %w", err)
	}
	defer conn.Close()

	connectionContext, cancel := context.WithCancel(ctx)
	defer cancel()

	c := client.New(conn)
	states := make(chan protocol.GameState, 1)
	receiveErrors := make(chan error, 1)
	inputErrors := make(chan error, 1)

	go func() {
		receiveErrors <- c.Receive(connectionContext, states)
	}()
	go func() {
		inputErrors <- client.SendInputs(connectionContext, conn)
	}()

	for {
		select {
		case state := <-states:
			playerID, _ := c.SnakeID()
			score := client.ScoreForSnake(state, playerID)

			clearConsole()
			fmt.Printf("ONLINE SNAKE  |  Очки: %d\n", score)
			fmt.Println("W/A/S/D — движение  |  Q — выход")
			fmt.Println()
			fmt.Print(client.Render(state))

		case err := <-receiveErrors:
			cancel()
			_ = conn.Close()
			<-inputErrors
			return err
		case err := <-inputErrors:
			cancel()
			_ = conn.Close()
			<-receiveErrors
			return err
		case <-ctx.Done():
			return nil
		}
	}
}

func clearConsole() {
	fmt.Print("\033[H\033[2J")
}
