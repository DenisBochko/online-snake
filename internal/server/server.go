package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"online-snake/internal/game"
	"online-snake/internal/protocol"
	"time"
)

const tickInterval = 500 * time.Millisecond

type Server struct {
	listener    net.Listener
	game        *game.Game
	inputs      chan inputCommand
	disconnects chan game.SnakeID         // канал отключений
	clients     map[game.SnakeID]net.Conn // все подключённые клиенты
}

func New(listener net.Listener, g *game.Game) *Server {
	return &Server{
		listener:    listener,
		game:        g,
		inputs:      make(chan inputCommand, 64),
		disconnects: make(chan game.SnakeID, 64),
		clients:     make(map[game.SnakeID]net.Conn, 64),
	}
}

func (s *Server) Run(ctx context.Context) error {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	acceptConnections := make(chan net.Conn)
	acceptErrors := make(chan error, 1)

	go s.acceptLoop(ctx, acceptConnections, acceptErrors)

	for {
		select {
		case <-ctx.Done():
			return nil

		case err := <-acceptErrors:
			return fmt.Errorf("accept connection: %w", err)

		case conn := <-acceptConnections:
			snakeID, err := s.game.AddSnake()
			if err != nil {
				conn.Close()
				return fmt.Errorf("failed to add snake: %w", err)
			}

			msg, err := protocol.NewMessage(
				protocol.WelcomeMessage,
				protocol.Welcome{SnakeID: uint64(snakeID)},
			)
			if err != nil {
				s.game.RemoveSnake(snakeID)
				conn.Close()

				return fmt.Errorf("failed to create welcome message: %w", err)
			}

			if err := json.NewEncoder(conn).Encode(msg); err != nil {
				s.game.RemoveSnake(snakeID)
				conn.Close()

				return fmt.Errorf("failed to send welcome message: %w", err)
			}

			s.clients[snakeID] = conn

			go s.handleConnection(ctx, conn, snakeID)
		case command := <-s.inputs:
			_ = s.game.ChangeDirection(
				command.snakeID,
				command.direction,
			)
		case id := <-s.disconnects:
			s.disconnectClient(id)
		case <-ticker.C:
			events := s.game.Tick()
			s.handleGameEvents(events)
			s.broadcastState()
		}
	}
}

func (s *Server) handleGameEvents(events []game.Event) {
	for _, event := range events {
		if event.Type != game.SnakeDied {
			continue
		}

		conn, exists := s.clients[event.SnakeID]
		if exists {
			message, err := protocol.NewMessage(
				protocol.GameOverMessage,
				protocol.GameOver{Message: "your snake crashed"},
			)
			if err == nil {
				if err := json.NewEncoder(conn).Encode(message); err != nil {
					log.Printf("cannot send game over to snake %d: %v", event.SnakeID, err)
				}
			}
		}

		s.disconnectClient(event.SnakeID)
	}
}

func (s *Server) acceptLoop(
	ctx context.Context,
	connections chan<- net.Conn,
	errors chan<- error,
) {
	go func() {
		<-ctx.Done()
		_ = s.listener.Close()
	}()

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return
			}

			errors <- fmt.Errorf("failed to accept connection: %w", err)

			return
		}

		select {
		case connections <- conn:
			log.Printf("client %s connected to server", conn.RemoteAddr())
		case <-ctx.Done():
			_ = conn.Close()
			return
		}
	}
}

func (s *Server) handleConnection(
	ctx context.Context,
	conn net.Conn,
	snakeID game.SnakeID,
) {
	defer func() {
		_ = conn.Close()

		select {
		case s.disconnects <- snakeID:
		case <-ctx.Done():
		}
	}()

	decoder := json.NewDecoder(conn)

	for {
		var message protocol.Message
		if err := decoder.Decode(&message); err != nil {
			return // клиент отключился или прислал битый JSON
		}

		if message.Type != protocol.InputMessage {
			continue
		}

		var input protocol.Input
		if err := message.UnmarshalPayload(&input); err != nil {
			continue
		}

		direction, err := directionFromString(input.Direction)
		if err != nil {
			continue
		}

		select {
		case s.inputs <- inputCommand{
			snakeID:   snakeID,
			direction: direction,
		}:
		case <-ctx.Done():
			return
		}
	}
}

func (s *Server) broadcastState() {
	gameState := s.game.GetState()

	netState := getNetStateFromGameState(gameState)

	msg, err := protocol.NewMessage(
		protocol.StateMessage,
		netState,
	)
	if err != nil {
		log.Println("ERROR: cannot create state message")
		return
	}

	for id, conn := range s.clients {
		if err := json.NewEncoder(conn).Encode(msg); err != nil {
			s.disconnectClient(id)
		}
	}
}

func (s *Server) disconnectClient(id game.SnakeID) {
	conn, exists := s.clients[id]
	if exists {
		log.Printf("client %s disconnected (snake %d)", conn.RemoteAddr(), id)
		_ = conn.Close()
		delete(s.clients, id)
	}

	s.game.RemoveSnake(id)
}
