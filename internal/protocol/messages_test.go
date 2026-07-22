package protocol

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMessage(t *testing.T) {
	message, err := NewMessage(InputMessage, Input{Direction: "left"})

	require.NoError(t, err)
	assert.Equal(t, InputMessage, message.Type)
	assert.JSONEq(t, `{"direction":"left"}`, string(message.Payload))
}

func TestMessageUnmarshalPayload(t *testing.T) {
	original := Input{Direction: "up"}
	message, err := NewMessage(InputMessage, original)
	require.NoError(t, err)

	var decoded Input
	err = message.UnmarshalPayload(&decoded)

	require.NoError(t, err)
	assert.Equal(t, original, decoded)
}

func TestMessageUnmarshalPayloadReturnsErrorForInvalidJSON(t *testing.T) {
	message := Message{
		Type:    InputMessage,
		Payload: []byte(`not-json`),
	}

	var input Input
	err := message.UnmarshalPayload(&input)

	assert.Error(t, err)
}
