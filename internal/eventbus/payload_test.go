package eventbus

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPayload(t *testing.T) {
	payload := &Payload[string]{Data: "hello"}
	assert.Equal(t, "hello", payload.Data)
}

func TestAnyPayload(t *testing.T) {
	payload := &AnyPayload{Data: map[string]string{"key": "value"}}
	assert.Equal(t, map[string]string{"key": "value"}, payload.Data)
}
