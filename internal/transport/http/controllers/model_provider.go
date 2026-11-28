package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/smtdfc/nagare/core/transport/http/services"
	"github.com/smtdfc/nagare/core/transport/http/utils"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type ModelProviderController struct {
	modelProviderService *services.ModelProviderService
}

func (m *ModelProviderController) Add(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.AddModelProviderRequest](ctx)
	if err != nil {
		return err
	}

	response, err := m.modelProviderService.AddModelProvider(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusCreated)
}

// @Injectable
func NewModelProviderController(modelProviderService *services.ModelProviderService) *ModelProviderController {
	return &ModelProviderController{modelProviderService: modelProviderService}
}
