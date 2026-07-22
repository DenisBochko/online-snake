package main

import (
	"context"
	"log"
	"net"
	"online-snake/internal/game"
	"online-snake/internal/server"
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

	tcpAddr, _ := net.ResolveTCPAddr(network, port)

	listener, _ := net.ListenTCP(network, tcpAddr)
	defer listener.Close()

	cfg := game.Config{
		Width:         20,
		Height:        10,
		InitialLength: 3,
	}

	game, err := game.New(cfg)
	if err != nil {
		log.Printf("failed to create game: %v", err)

		return
	}

	s := server.New(listener, game)

	if err := s.Run(ctx); err != nil {
		log.Printf("failed to run server: %v", err)

		return
	}
}
