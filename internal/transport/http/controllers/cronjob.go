package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/smtdfc/nagare/core/transport/http/services"
	"github.com/smtdfc/nagare/core/transport/http/utils"
)

type CronJobController struct {
	cronJobService *services.CronJobService
}

func (c *CronJobController) List(ctx fiber.Ctx) error {
	data, err := c.cronJobService.ListBySession(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, data, fiber.StatusOK)
}

func (c *CronJobController) Delete(ctx fiber.Ctx) error {
	if err := c.cronJobService.Delete(ctx.Context(), ctx.Params("id")); err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, struct{}{}, fiber.StatusOK)
}

// @Injectable
func NewCronJobController(cronJobService *services.CronJobService) *CronJobController {
	return &CronJobController{cronJobService: cronJobService}
}
