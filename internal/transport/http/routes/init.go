package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/smtdfc/nagare/core/transport/http/controllers"
	"github.com/smtdfc/nagare/core/transport/http/utils"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type RouteInitializer struct {
	modelProviderController *controllers.ModelProviderController
	sessionController       *controllers.SessionController
	settingController       *controllers.SettingController
	authController          *controllers.AuthController
}

func (r *RouteInitializer) Init(app *fiber.App) {
	utils.RegisterRoute(app, rest.GET, "/health", func(c fiber.Ctx) error {
		return c.Status(200).Send([]byte("OK"))
	})

	utils.RegisterRoute(app, rest.AddModelProviderMethod, rest.AddModelProviderEndpoint, r.modelProviderController.Add)
	utils.RegisterRoute(app, rest.ListModelProvidersMethod, rest.ListModelProvidersEndpoint, r.modelProviderController.List)
	utils.RegisterRoute(app, rest.GetModelProviderMethod, rest.GetModelProviderEndpoint, r.modelProviderController.Get)
	utils.RegisterRoute(app, rest.UpdateModelProviderMethod, rest.UpdateModelProviderEndpoint, r.modelProviderController.Update)
	utils.RegisterRoute(app, rest.DeleteModelProviderMethod, rest.DeleteModelProviderEndpoint, r.modelProviderController.Delete)
	utils.RegisterRoute(app, rest.GetModelsMethod, rest.GetModelsEndpoint, r.modelProviderController.GetModels)

	utils.RegisterRoute(app, rest.CreateSessionMethod, rest.CreateSessionEndpoint, r.sessionController.Create)
	utils.RegisterRoute(app, rest.ListSessionsMethod, rest.ListSessionsEndpoint, r.sessionController.List)
	utils.RegisterRoute(app, rest.GetSessionMethod, rest.GetSessionEndpoint, r.sessionController.Get)
	utils.RegisterRoute(app, rest.UpdateSessionMethod, rest.UpdateSessionEndpoint, r.sessionController.Update)
	utils.RegisterRoute(app, rest.DeleteSessionMethod, rest.DeleteSessionEndpoint, r.sessionController.Delete)
	utils.RegisterRoute(app, rest.GetHistoryMethod, rest.GetHistoryEndpoint, r.sessionController.GetHistory)
	utils.RegisterRoute(app, rest.SendMessageMethod, rest.SendMessageEndpoint, r.sessionController.SendMessage)

	utils.RegisterRoute(app, rest.GetGeneralSettingsMethod, rest.GetGeneralSettingsEndpoint, r.settingController.GetGeneral)
	utils.RegisterRoute(app, rest.UpdateGeneralSettingsMethod, rest.UpdateGeneralSettingsEndpoint, r.settingController.UpdateGeneral)

	utils.RegisterRoute(app, rest.VerifyAuthMethod, rest.VerifyAuthEndpoint, r.authController.Verify)
}

// @Injectable
func NewRouterInitializer(
	modelProviderController *controllers.ModelProviderController,
	sessionController *controllers.SessionController,
	settingController *controllers.SettingController,
	authController *controllers.AuthController,
) *RouteInitializer {
	return &RouteInitializer{
		modelProviderController: modelProviderController,
		sessionController:       sessionController,
		settingController:       settingController,
		authController:          authController,
	}
}
