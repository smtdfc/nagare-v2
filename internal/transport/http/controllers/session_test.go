package controllers

import (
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
	"github.com/smtdfc/nagare/core/transport/http/mappers"
	"github.com/smtdfc/nagare/core/transport/http/services"
	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestSessionController(t *testing.T) *SessionController {
	t.Helper()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := repositories.NewSessionRepository(db)
	manager := conversation.NewSessionManager(logger.NewLogger(), repo)
	service := services.NewSessionService(mappers.NewSessionMapper(), manager)
	return NewSessionController(service)
}

func TestNewSessionController(t *testing.T) {
	service := services.NewSessionService(mappers.NewSessionMapper(), nil)
	controller := NewSessionController(service)

	require.NotNil(t, controller)
	assert.Same(t, service, controller.sessionService)
}

func TestSessionController_CreateGetUpdateDelete(t *testing.T) {
	controller := newTestSessionController(t)
	app := fiber.New()
	app.Post("/sessions", controller.Create)
	app.Get("/sessions/:id", controller.Get)
	app.Put("/sessions/:id", controller.Update)
	app.Delete("/sessions/:id", controller.Delete)

	createdRequest := httptest.NewRequest("POST", "/sessions", strings.NewReader(`{"session":{"title":"Chat","current_model":"gpt-4","current_provider_id":"provider-1"}}`))
	createdRequest.Header.Set("Content-Type", "application/json")
	createdResponse, err := app.Test(createdRequest)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, createdResponse.StatusCode)

	var createdPayload struct {
		Data struct {
			Session struct {
				ID string `json:"id"`
			} `json:"session"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(createdResponse.Body).Decode(&createdPayload))
	id := createdPayload.Data.Session.ID
	require.NotEmpty(t, id)

	getResponse, err := app.Test(httptest.NewRequest("GET", "/sessions/"+id, nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, getResponse.StatusCode)

	updateRequest := httptest.NewRequest("PUT", "/sessions/"+id, strings.NewReader(`{"session":{"title":"Renamed","current_model":"gpt-4o","current_provider_id":"provider-2"}}`))
	updateRequest.Header.Set("Content-Type", "application/json")
	updateResponse, err := app.Test(updateRequest)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, updateResponse.StatusCode)

	deleteResponse, err := app.Test(httptest.NewRequest("DELETE", "/sessions/"+id, nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, deleteResponse.StatusCode)

	var deletePayload map[string]any
	require.NoError(t, json.NewDecoder(deleteResponse.Body).Decode(&deletePayload))
	assert.Equal(t, true, deletePayload["is_success"])
	assert.Equal(t, map[string]any{}, deletePayload["data"])

	getDeletedResponse, err := app.Test(httptest.NewRequest("GET", "/sessions/"+id, nil))
	require.NoError(t, err)
	assert.NotEqual(t, fiber.StatusOK, getDeletedResponse.StatusCode)
}

func TestSessionController_List(t *testing.T) {
	controller := newTestSessionController(t)
	app := fiber.New()
	app.Get("/sessions", controller.List)

	response, err := app.Test(httptest.NewRequest("GET", "/sessions", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, response.StatusCode)
}
