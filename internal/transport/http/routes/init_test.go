package routes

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
	"github.com/smtdfc/nagare/core/modelprovider"
	"github.com/smtdfc/nagare/core/transport/http/controllers"
	"github.com/smtdfc/nagare/core/transport/http/mappers"
	"github.com/smtdfc/nagare/core/transport/http/services"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRouterInitializer_RegistersModelProviderRoute(t *testing.T) {
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	repo := repositories.NewModelProviderRepository(db)
	manager := modelprovider.NewModelProviderManager(logger.NewLogger(), repo)
	service := services.NewModelProviderService(mappers.NewModelProviderMapper(), manager)
	controller := controllers.NewModelProviderController(service)
	sessionRepo := repositories.NewSessionRepository(db)
	sessionMgr := conversation.NewSessionManager(logger.NewLogger(), sessionRepo)
	sessionService := services.NewSessionService(mappers.NewSessionMapper(), sessionMgr)
	sessionController := controllers.NewSessionController(sessionService)
	app := fiber.New()

	initializer := NewRouterInitializer(app, controller, sessionController)
	require.NotNil(t, initializer)

	body := `{"model_provider":{"name":"OpenAI","base_url":"https://api.openai.com/v1","compatible":"openai","api_key":"secret"}}`
	request := httptest.NewRequest(string(rest.AddModelProviderMethod), rest.AddModelProviderEndpoint, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, response.StatusCode)

	getResponse, err := app.Test(httptest.NewRequest(string(rest.ListModelProvidersMethod), rest.ListModelProvidersEndpoint, nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, getResponse.StatusCode)

	var payload struct {
		Data struct {
			ModelProviders []map[string]any `json:"model_providers"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(getResponse.Body).Decode(&payload))
	require.Len(t, payload.Data.ModelProviders, 1)
	assert.Equal(t, "OpenAI", payload.Data.ModelProviders[0]["name"])
}
