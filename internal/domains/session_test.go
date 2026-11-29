package domains

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSessionType_Values(t *testing.T) {
	assert.Equal(t, SessionType("user"), UserSession)
	assert.Equal(t, SessionType("plugin"), PluginSession)
}

func TestSession_StoresFields(t *testing.T) {
	session := &Session{
		ID:       "session-1",
		Title:    "Chat",
		Type:     UserSession,
		PluginID: "plugin-1",
	}

	assert.Equal(t, "session-1", session.ID)
	assert.Equal(t, "Chat", session.Title)
	assert.Equal(t, UserSession, session.Type)
	assert.Equal(t, "plugin-1", session.PluginID)
}
