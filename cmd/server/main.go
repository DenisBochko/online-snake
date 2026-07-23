package main

import (
	"context"
	"flag"
	"log"
	"net"
	"online-snake/internal/game"
	"online-snake/internal/server"
	"os/signal"
	"syscall"
)

const defaultListenAddress = ":8080"

func main() {
	listenAddress := flag.String(
		"addr",
		defaultListenAddress,
		"TCP address to listen on, for example :8080 or 192.168.1.10:8080",
	)
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	listener, err := net.Listen("tcp", *listenAddress)
	if err != nil {
		log.Printf("failed to listen on %s: %v", *listenAddress, err)
		return
	}
	defer listener.Close()

	log.Printf("server listens on %s", listener.Addr())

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
