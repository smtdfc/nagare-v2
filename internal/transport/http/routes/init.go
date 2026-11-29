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
func NewRouterInitializer(app *fiber.App, modelProviderController *controllers.ModelProviderController) *RouteInitializer {
	utils.RegisterRoute(app, rest.AddModelProviderMethod, rest.AddModelProviderEndpoint, modelProviderController.Add)
	utils.RegisterRoute(app, rest.ListModelProvidersMethod, rest.ListModelProvidersEndpoint, modelProviderController.List)
	utils.RegisterRoute(app, rest.GetModelProviderMethod, rest.GetModelProviderEndpoint, modelProviderController.Get)
	utils.RegisterRoute(app, rest.UpdateModelProviderMethod, rest.UpdateModelProviderEndpoint, modelProviderController.Update)
	utils.RegisterRoute(app, rest.DeleteModelProviderMethod, rest.DeleteModelProviderEndpoint, modelProviderController.Delete)
	return &RouteInitializer{}
}
