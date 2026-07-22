package client

import (
	"errors"
	"online-snake/internal/protocol"
	"strings"
)

var (
	xOutOfRangeErr = errors.New("x out of range")
	yOutOfRangeErr = errors.New("y out of rangeа")
)

type Screen struct {
	height int
	width  int
	board  [][]string
}

func NewScreen(height, width int) *Screen {
	return &Screen{
		height: height,
		width:  width,
		board:  fillBoard(height, width),
	}
}

func fillBoard(height, width int) [][]string {
	rows := make([][]string, 0, height)

	for range height {
		columns := make([]string, 0, width)
		for range width {
			columns = append(columns, ".")
		}

		rows = append(rows, columns)
	}

	return rows
}

func (s *Screen) SetValue(point protocol.Point, value string) error {
	x, y := point.X, point.Y

	if x < 0 || x > (s.width-1) {
		return xOutOfRangeErr
	}

	if y < 0 || y > (s.height-1) {
		return yOutOfRangeErr
	}

	s.board[y][x] = value

	return nil
}

func (s *Screen) ToString() string {
	var result strings.Builder

	for y, rows := range s.board {
		for x := range rows {
			result.WriteString(s.board[y][x])
		}
		result.WriteRune('\n')
	}

	return result.String()
}

// func (a *Area) Clear() {
// 	for y, rows := range a.board {
// 		for x, _ := range rows {
// 			a.board[y][x] = "."
// 		}
// 	}
// }

// func (a *Area) Print() {
// 	for _, rows := range a.board {
// 		for _, column := range rows {
// 			fmt.Print(column)
// 		}
// 		fmt.Println()
// 	}
// }
