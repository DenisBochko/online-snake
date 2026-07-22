package game

import (
	"errors"
	"fmt"
)

var ErrInvalidConfig = errors.New("invalid game configuration")

type Config struct {
	Width         int // >0
	Height        int // >0
	InitialLength int // 0<length<10
}

func (c Config) validate() error {
	if c.Width <= 0 {
		return fmt.Errorf("%w: width must be grater than 0", ErrInvalidConfig)
	}

	if c.Height <= 0 {
		return fmt.Errorf("%w: height must be grater than 0", ErrInvalidConfig)
	}

	if c.InitialLength > max(c.Width, c.Height) || c.InitialLength <= 0 {
		return fmt.Errorf("%w: initial length must be less than the larger of width or height", ErrInvalidConfig)
	}

	return nil
}
