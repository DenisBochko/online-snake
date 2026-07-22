package game

import (
	"errors"
	"testing"
)

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr error
	}{
		{
			name:    "valid config",
			config:  Config{Width: 10, Height: 10, InitialLength: 5},
			wantErr: nil,
		},
		{
			name:    "invalid width",
			config:  Config{Width: 0, Height: 10, InitialLength: 5},
			wantErr: ErrInvalidConfig,
		},
		{
			name:    "invalid height",
			config:  Config{Width: 10, Height: 0, InitialLength: 5},
			wantErr: ErrInvalidConfig,
		},
		{
			name:    "invalid initial length (too small)",
			config:  Config{Width: 10, Height: 10, InitialLength: 0},
			wantErr: ErrInvalidConfig,
		},
		{
			name:    "invalid initial length (too large)",
			config:  Config{Width: 10, Height: 12, InitialLength: 13},
			wantErr: ErrInvalidConfig,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.validate()

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
