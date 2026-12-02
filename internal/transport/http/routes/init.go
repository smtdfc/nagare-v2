package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/smtdfc/nagare/core/transport/http/controllers"
	"github.com/smtdfc/nagare/core/transport/http/utils"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type RouteInitializer struct {
}

// @Injectable
func NewRouterInitializer(
	app *fiber.App,
	modelProviderController *controllers.ModelProviderController,
	sessionController *controllers.SessionController,
	settingController *controllers.SettingController,
) *RouteInitializer {
	utils.RegisterRoute(app, rest.AddModelProviderMethod, rest.AddModelProviderEndpoint, modelProviderController.Add)
	utils.RegisterRoute(app, rest.ListModelProvidersMethod, rest.ListModelProvidersEndpoint, modelProviderController.List)
	utils.RegisterRoute(app, rest.GetModelProviderMethod, rest.GetModelProviderEndpoint, modelProviderController.Get)
	utils.RegisterRoute(app, rest.UpdateModelProviderMethod, rest.UpdateModelProviderEndpoint, modelProviderController.Update)
	utils.RegisterRoute(app, rest.DeleteModelProviderMethod, rest.DeleteModelProviderEndpoint, modelProviderController.Delete)

	utils.RegisterRoute(app, rest.CreateSessionMethod, rest.CreateSessionEndpoint, sessionController.Create)
	utils.RegisterRoute(app, rest.ListSessionsMethod, rest.ListSessionsEndpoint, sessionController.List)
	utils.RegisterRoute(app, rest.GetSessionMethod, rest.GetSessionEndpoint, sessionController.Get)
	utils.RegisterRoute(app, rest.UpdateSessionMethod, rest.UpdateSessionEndpoint, sessionController.Update)
	utils.RegisterRoute(app, rest.DeleteSessionMethod, rest.DeleteSessionEndpoint, sessionController.Delete)
	utils.RegisterRoute(app, rest.GetHistoryMethod, rest.GetHistoryEndpoint, sessionController.GetHistory)
	utils.RegisterRoute(app, rest.SendMessageMethod, rest.SendMessageEndpoint, sessionController.SendMessage)

	utils.RegisterRoute(app, rest.GetGeneralSettingsMethod, rest.GetGeneralSettingsEndpoint, settingController.GetGeneral)
	utils.RegisterRoute(app, rest.UpdateGeneralSettingsMethod, rest.UpdateGeneralSettingsEndpoint, settingController.UpdateGeneral)
	return &RouteInitializer{}
}
