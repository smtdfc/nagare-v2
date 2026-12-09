package controllers

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/smtdfc/nagare/core/conversation"
	"github.com/smtdfc/nagare/core/datastore/database"
	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/datastore/filesystem"
	"github.com/smtdfc/nagare/core/domains"
	"github.com/smtdfc/nagare/core/modelprovider"
	"github.com/smtdfc/nagare/core/transport/http/mappers"
	"github.com/smtdfc/nagare/core/transport/http/services"
	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestChannelController(t *testing.T) (*ChannelController, *conversation.SessionManager) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	providerMgr := modelprovider.NewModelProviderManager(
		logger.NewLogger(),
		repositories.NewModelProviderRepository(db),
	)
	manager := conversation.NewSessionManager(
		logger.NewLogger(),
		repositories.NewSessionRepository(db),
		repositories.NewMessageRepository(db),
		repositories.NewPluginRepository(db),
		repositories.NewChannelRepository(db),
		providerMgr,
		nil,
	)
	service := services.NewChannelService(manager, mappers.NewChannelMapper())
	return NewChannelController(service), manager
}

func TestChannelController_ListAndUpdate(t *testing.T) {
	controller, manager := newTestChannelController(t)
	ctx := context.Background()

	session, err := manager.CreateUserSession(ctx, &domains.Session{Title: "Chat"})
	require.NoError(t, err)
	channel, err := manager.GetChannelBySessionID(ctx, session.ID)
	require.NoError(t, err)

	app := fiber.New()
	app.Get("/channels", controller.List)
	app.Patch("/channels/:id", controller.Update)

	response, err := app.Test(httptest.NewRequest("GET", "/channels", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)

	var listPayload struct {
		Data struct {
			Channels []struct {
				ID           string `json:"id"`
				SessionTitle string `json:"session_title"`
				IsActive     bool   `json:"is_active"`
			} `json:"channels"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&listPayload))
	require.Len(t, listPayload.Data.Channels, 1)
	assert.Equal(t, channel.ID, listPayload.Data.Channels[0].ID)
	assert.Equal(t, "Chat", listPayload.Data.Channels[0].SessionTitle)
	assert.True(t, listPayload.Data.Channels[0].IsActive)

	request := httptest.NewRequest("PATCH", "/channels/"+channel.ID, strings.NewReader(`{"is_active":false}`))
	request.Header.Set("Content-Type", "application/json")
	response, err = app.Test(request)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)

	var updatePayload struct {
		Data struct {
			Channel struct {
				IsActive      bool `json:"is_active"`
				AllowMessages bool `json:"allow_messages"`
			} `json:"channel"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&updatePayload))
	assert.False(t, updatePayload.Data.Channel.IsActive)
	assert.True(t, updatePayload.Data.Channel.AllowMessages)
}
