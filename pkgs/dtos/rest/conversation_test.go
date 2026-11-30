package rest

import (
	"encoding/json"
	"testing"

	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetHistoryRequestJSON(t *testing.T) {
	cursor := "message-1"
	payload, err := json.Marshal(&GetHistoryRequest{ID: "session-1", Cursor: &cursor})
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"session-1","cursor":"message-1"}`, string(payload))
}

func TestGetHistoryEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/sessions/:id/history", GetHistoryEndpoint)
	assert.Equal(t, GET, GetHistoryMethod)
}

func TestConversationJSON(t *testing.T) {
	conversation := &Conversation{
		Session: &Session{ID: "session-1", Title: "Chat", Type: SessionTypeUser},
		Messages: []message.Message{
			message.NewTextMessage("hello", message.User),
		},
	}

	payload, err := json.Marshal(&GetHistoryResponse{Conversation: conversation})
	require.NoError(t, err)
	assert.JSONEq(t, `{"conversation":{"session":{"id":"session-1","title":"Chat","type":"user"},"messages":[{"ID":"`+conversation.Messages[0].GetID()+`","InvokeID":"","Type":"text","Content":"hello","Role":"user"}]}}`, string(payload))
}
