package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/smtdfc/nagare/core/transport/http/controllers"
	"github.com/smtdfc/nagare/core/transport/http/middlewares"
	"github.com/smtdfc/nagare/core/transport/http/utils"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type RouteInitializer struct {
	modelProviderController *controllers.ModelProviderController
	sessionController       *controllers.SessionController
	settingController       *controllers.SettingController
	authController          *controllers.AuthController
}

func (r *RouteInitializer) Init(app *fiber.App, authMiddleware *middlewares.AuthMiddleware) {
	utils.RegisterRoute(app, rest.GET, "/health", func(c fiber.Ctx) error {
		return c.Status(200).Send([]byte("OK"))
	})

	utils.RegisterRoute(app, rest.AddModelProviderMethod, rest.AddModelProviderEndpoint, authMiddleware.Handle, r.modelProviderController.Add)
	utils.RegisterRoute(app, rest.ListModelProvidersMethod, rest.ListModelProvidersEndpoint, authMiddleware.Handle, r.modelProviderController.List)
	utils.RegisterRoute(app, rest.GetModelProviderMethod, rest.GetModelProviderEndpoint, authMiddleware.Handle, r.modelProviderController.Get)
	utils.RegisterRoute(app, rest.UpdateModelProviderMethod, rest.UpdateModelProviderEndpoint, authMiddleware.Handle, r.modelProviderController.Update)
	utils.RegisterRoute(app, rest.DeleteModelProviderMethod, rest.DeleteModelProviderEndpoint, authMiddleware.Handle, r.modelProviderController.Delete)
	utils.RegisterRoute(app, rest.GetModelsMethod, rest.GetModelsEndpoint, authMiddleware.Handle, r.modelProviderController.GetModels)

	utils.RegisterRoute(app, rest.CreateSessionMethod, rest.CreateSessionEndpoint, authMiddleware.Handle, r.sessionController.Create)
	utils.RegisterRoute(app, rest.ListSessionsMethod, rest.ListSessionsEndpoint, authMiddleware.Handle, r.sessionController.List)
	utils.RegisterRoute(app, rest.GetSessionMethod, rest.GetSessionEndpoint, authMiddleware.Handle, r.sessionController.Get)
	utils.RegisterRoute(app, rest.UpdateSessionMethod, rest.UpdateSessionEndpoint, authMiddleware.Handle, r.sessionController.Update)
	utils.RegisterRoute(app, rest.DeleteSessionMethod, rest.DeleteSessionEndpoint, authMiddleware.Handle, r.sessionController.Delete)
	utils.RegisterRoute(app, rest.GetHistoryMethod, rest.GetHistoryEndpoint, authMiddleware.Handle, r.sessionController.GetHistory)
	utils.RegisterRoute(app, rest.SendMessageMethod, rest.SendMessageEndpoint, authMiddleware.Handle, r.sessionController.SendMessage)
	utils.RegisterRoute(app, rest.RenameSessionMethod, rest.RenameSessionEndpoint, authMiddleware.Handle, r.sessionController.Rename)
	utils.RegisterRoute(app, rest.SwitchModelMethod, rest.SwitchModelEndpoint, authMiddleware.Handle, r.sessionController.SwitchModel)
	utils.RegisterRoute(app, rest.ApproveHILMethod, rest.ApproveHILEndpoint, r.sessionController.Approve)

	utils.RegisterRoute(app, rest.GetConversationSettingsMethod, rest.GetConversationSettingsEndpoint, authMiddleware.Handle, r.settingController.GetGeneral)
	utils.RegisterRoute(app, rest.UpdateConversationSettingsMethod, rest.UpdateConversationSettingsEndpoint, authMiddleware.Handle, r.settingController.UpdateGeneral)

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
