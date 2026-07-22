package game

import (
	"errors"
	"fmt"
	"sort"
)

var (
	ErrUnknownSnake   = errors.New("snake does not exist")
	ErrNoFreePosition = errors.New("no free position available")
)

type Game struct {
	config      Config
	snakes      map[SnakeID]*snake
	nextSnakeID SnakeID
	apple       *Apple
}

func New(config Config) (*Game, error) {
	const (
		baseSnakeID       SnakeID = 1
		baseCountOfSnakes int     = 10
	)

	if err := config.validate(); err != nil {
		return nil, err
	}

	return &Game{
		config:      config,
		snakes:      make(map[SnakeID]*snake, baseCountOfSnakes),
		nextSnakeID: baseSnakeID,
		apple:       nil,
	}, nil
}

func (g *Game) AddSnake() (snakeID SnakeID, err error) {
	snakeID = g.nextSnakeID

	// Вычисляем координаты, занятые змейками
	occupiedPoints := make(map[Point]struct{}, g.config.Height*g.config.Width)
	for _, snake := range g.snakes {
		for _, point := range snake.body {
			occupiedPoints[point] = struct{}{}
		}
	}

	// Добавляем существующее яблоко в occupiedPoints, если оно есть
	if g.apple != nil {
		occupiedPoints[g.apple.Point] = struct{}{}
	}

	// Пробуем найти свободную позицию по горизонтали
	for y := range g.config.Height {
		for x := 0; x < g.config.Width-g.config.InitialLength+1; x++ {
			points := make([]Point, g.config.InitialLength)
			for i := 0; i < g.config.InitialLength; i++ {
				points[i] = Point{X: x + i, Y: y}
			}

			// Проверяем, заняты ли эти точки
			isOccupied := false
			for _, point := range points {
				if _, exists := occupiedPoints[point]; exists {
					isOccupied = true
					break
				}
			}

			if !isOccupied {
				// создаём новую змейку
				g.snakes[snakeID] = newSnake(points, Right)

				// добавляем точки новой змейки в occupiedPoints
				for _, point := range g.snakes[snakeID].body {
					occupiedPoints[point] = struct{}{}
				}

				// создаём яблоко
				if g.apple == nil {
					apple, err := CreateApple(g.config.Width, g.config.Height, occupiedPoints)
					if err != nil {
						delete(g.snakes, snakeID) // удаляем змейку, если не удалось создать яблоко

						return 0, fmt.Errorf("failed to create apple: %w", err)
					}

					g.apple = &apple
				}

				g.nextSnakeID++

				return snakeID, nil
			}
		}
	}

	// Пробуем найти свободную позицию по вертикали
	for x := range g.config.Width {
		for y := 0; y < g.config.Height-g.config.InitialLength+1; y++ {
			points := make([]Point, g.config.InitialLength)
			for i := 0; i < g.config.InitialLength; i++ {
				points[i] = Point{X: x, Y: y + i}
			}

			// Проверяем, заняты ли эти точки
			isOccupied := false
			for _, point := range points {
				if _, exists := occupiedPoints[point]; exists {
					isOccupied = true
					break
				}
			}

			if !isOccupied {
				// создаём новую змейку
				g.snakes[snakeID] = newSnake(points, Down)

				// добавляем точки новой змейки в occupiedPoints
				for _, point := range g.snakes[snakeID].body {
					occupiedPoints[point] = struct{}{}
				}

				// создаём яблоко
				if g.apple == nil {
					apple, err := CreateApple(g.config.Width, g.config.Height, occupiedPoints)
					if err != nil {
						delete(g.snakes, snakeID) // удаляем змейку, если не удалось создать яблоко

						return 0, fmt.Errorf("failed to create apple: %w", err)
					}

					g.apple = &apple
				}

				g.nextSnakeID++

				return snakeID, nil
			}
		}
	}

	// Если не удалось найти свободную позицию, возвращаем ошибку
	return 0, ErrNoFreePosition
}

func (g *Game) ChangeDirection(id SnakeID, direction Direction) error {
	snake, exists := g.snakes[id]
	if !exists {
		return ErrUnknownSnake
	}

	snake.changeDirection(direction)

	return nil
}

type EventType string

const (
	SnakeJoined EventType = "snake_joined"
	SnakeDied   EventType = "snake_died"
	AppleEaten  EventType = "apple_eaten"
)

type Event struct {
	Type    EventType
	SnakeID SnakeID
}

func (g *Game) Tick() []Event {
	ids := g.aliveSnakeIDs()
	nextHeads := make(map[SnakeID]Point, len(ids))
	dead := make(map[SnakeID]struct{})

	for _, id := range ids {
		nextHeads[id] = g.snakes[id].nextHead()
	}

	for _, id := range ids {
		snake := g.snakes[id]
		nextHead := nextHeads[id]

		if !g.isInside(nextHead) || snake.hitsBody(nextHead) {
			dead[id] = struct{}{}
		}
	}

	for _, id := range ids {
		if _, isDead := dead[id]; isDead {
			continue
		}

		if g.hitsOtherSnake(id, nextHeads[id]) {
			dead[id] = struct{}{}
		}
	}

	headsAt := make(map[Point][]SnakeID, len(ids))
	for _, id := range ids {
		if _, isDead := dead[id]; isDead {
			continue
		}

		head := nextHeads[id]
		headsAt[head] = append(headsAt[head], id)
	}

	for _, idsAtPoint := range headsAt {
		if len(idsAtPoint) < 2 {
			continue
		}

		for _, id := range idsAtPoint {
			dead[id] = struct{}{}
		}
	}

	appleIsEaten := false

	events := make([]Event, 0, len(dead))
	for _, id := range ids {
		snake := g.snakes[id]
		if _, isDead := dead[id]; isDead {
			snake.alive = false
			events = append(events, Event{Type: SnakeDied, SnakeID: id})
			continue
		}

		// змейка растёт или нет
		grow := g.apple != nil && nextHeads[id] == g.apple.Point

		snake.move(grow)

		if grow {
			appleIsEaten = true

			snake.score++
			events = append(events, Event{
				Type:    AppleEaten,
				SnakeID: id,
			})
		}
	}

	if appleIsEaten {
		occupiedPoints := make(map[Point]struct{})

		for _, snake := range g.snakes {
			for _, point := range snake.body {
				occupiedPoints[point] = struct{}{}
			}
		}

		apple, err := CreateApple(
			g.config.Width,
			g.config.Height,
			occupiedPoints,
		)

		if err != nil {
			g.apple = nil
		} else {
			g.apple = &apple
		}
	}

	return events
}

func (g *Game) aliveSnakeIDs() []SnakeID {
	ids := make([]SnakeID, 0, len(g.snakes))
	for id, snake := range g.snakes {
		if snake.alive {
			ids = append(ids, id)
		}
	}

	sort.Slice(ids, func(i, j int) bool {
		return ids[i] < ids[j]
	})

	return ids
}

func (g *Game) hitsOtherSnake(id SnakeID, point Point) bool {
	for otherID, otherSnake := range g.snakes {
		if otherID == id || !otherSnake.alive {
			continue
		}

		if otherSnake.contains(point) {
			return true
		}
	}

	return false
}

func (g *Game) isInside(p Point) bool {
	if p.X < 0 || p.X >= g.config.Width {
		return false
	}
	if p.Y < 0 || p.Y >= g.config.Height {
		return false
	}
	return true
}

func (g *Game) GetState() State {
	snakeStates := make([]SnakeState, 0, len(g.snakes))
	for id, snake := range g.snakes {
		snakeStates = append(snakeStates, SnakeState{
			ID:        id,
			Body:      append([]Point(nil), snake.body...),
			Direction: snake.direction,
			Alive:     snake.alive,
			Score:     snake.score,
		})
	}

	sort.Slice(snakeStates, func(i, j int) bool {
		return snakeStates[i].ID < snakeStates[j].ID
	})

	var apple *Point
	if g.apple != nil {
		// Копируем яблоко, чтобы извне никто не мог поменять его состояние
		applePoint := g.apple.Point
		apple = &applePoint
	}

	return State{
		Width:  g.config.Width,
		Height: g.config.Height,
		Apple:  apple,
		Snakes: snakeStates,
	}
}

func (g *Game) RemoveSnake(id SnakeID) {
	delete(g.snakes, id)
}
