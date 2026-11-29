package mappers

import (
	"testing"

	"github.com/smtdfc/nagare/core/domains"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionMapper_ToDto(t *testing.T) {
	mapper := NewSessionMapper()
	entity := &domains.Session{ID: "1", Title: "Chat", Type: domains.PluginSession, PluginID: "plugin-1"}

	got := mapper.ToDto(entity)

	require.NotNil(t, got)
	assert.Equal(t, "1", got.ID)
	assert.Equal(t, "Chat", got.Title)
	assert.Equal(t, rest.SessionTypePlugin, got.Type)
	assert.Equal(t, "plugin-1", got.PluginID)
}

func TestSessionMapper_Nil(t *testing.T) {
	mapper := NewSessionMapper()
	assert.Nil(t, mapper.ToDto(nil))
	assert.Nil(t, mapper.ToDtoList(nil))
	assert.Nil(t, mapper.ToDomainFromCreateDto(nil))
	assert.Nil(t, mapper.ToDomainFromUpdateDto(nil))
}

func TestSessionMapper_ListAndCreateUpdate(t *testing.T) {
	mapper := NewSessionMapper()
	listed := mapper.ToDtoList([]*domains.Session{{ID: "1", Title: "One", Type: domains.UserSession}})
	require.Len(t, listed, 1)
	assert.Equal(t, "1", listed[0].ID)

	created := mapper.ToDomainFromCreateDto(&rest.SessionCreate{Title: "Chat"})
	require.NotNil(t, created)
	assert.Equal(t, "Chat", created.Title)

	updated := mapper.ToDomainFromUpdateDto(&rest.SessionUpdate{Title: "Renamed"})
	require.NotNil(t, updated)
	assert.Equal(t, "Renamed", updated.Title)
}
