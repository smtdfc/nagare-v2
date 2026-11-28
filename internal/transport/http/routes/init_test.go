package routes

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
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
	app := fiber.New()

	initializer := NewRouterInitializer(app, controller)
	require.NotNil(t, initializer)

	body := `{"model_provider":{"name":"OpenAI","base_url":"https://api.openai.com/v1","compatible":"openai","api_key":"secret"}}`
	request := httptest.NewRequest(string(rest.AddModelProviderMethod), rest.AddModelProviderEndpoint, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, response.StatusCode)

	getResponse, err := app.Test(httptest.NewRequest("GET", rest.AddModelProviderEndpoint, nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusMethodNotAllowed, getResponse.StatusCode)
}
