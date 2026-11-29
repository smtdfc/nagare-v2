package rest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionJSON(t *testing.T) {
	session := &Session{
		ID:       "session-1",
		Title:    "Chat",
		Type:     SessionTypeUser,
		PluginID: "plugin-1",
	}

	payload, err := json.Marshal(session)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"session-1","title":"Chat","type":"user","plugin_id":"plugin-1"}`, string(payload))
}

func TestSessionJSON_OmitsEmptyPluginID(t *testing.T) {
	payload, err := json.Marshal(&Session{ID: "session-1", Title: "Chat", Type: SessionTypeUser})
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"session-1","title":"Chat","type":"user"}`, string(payload))
}

func TestCreateSessionRequestJSON(t *testing.T) {
	request := &CreateSessionRequest{Session: SessionCreate{Title: "Chat"}}
	payload, err := json.Marshal(request)
	require.NoError(t, err)
	assert.JSONEq(t, `{"session":{"title":"Chat"}}`, string(payload))
}

func TestSessionEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/sessions", CreateSessionEndpoint)
	assert.Equal(t, POST, CreateSessionMethod)
	assert.Equal(t, "/api/v1/sessions/:id", GetSessionEndpoint)
	assert.Equal(t, GET, GetSessionMethod)
	assert.Equal(t, GET, ListSessionsMethod)
	assert.Equal(t, PUT, UpdateSessionMethod)
	assert.Equal(t, DELETE, DeleteSessionMethod)
}
