package controllers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/smtdfc/nagare/core/transport/http/services"
	"github.com/smtdfc/nagare/core/transport/http/utils"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type SessionController struct {
	sessionService *services.SessionService
}

func (m *SessionController) Create(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.CreateSessionRequest](ctx)
	if err != nil {
		return err
	}

	response, err := m.sessionService.CreateSession(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusCreated)
}

func (m *SessionController) Get(ctx fiber.Ctx) error {
	response, err := m.sessionService.GetSession(ctx.Context(), &rest.GetSessionRequest{
		ID: ctx.Params("id"),
	})
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

func (m *SessionController) List(ctx fiber.Ctx) error {
	response, err := m.sessionService.ListSessions(ctx.Context())
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

func (m *SessionController) Update(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.UpdateSessionRequest](ctx)
	if err != nil {
		return err
	}
	request.ID = ctx.Params("id")

	response, err := m.sessionService.UpdateSession(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

func (m *SessionController) Delete(ctx fiber.Ctx) error {
	response, err := m.sessionService.DeleteSession(ctx.Context(), &rest.DeleteSessionRequest{
		ID: ctx.Params("id"),
	})
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

func (m *SessionController) GetHistory(ctx fiber.Ctx) error {
	var cursor *string
	if value := ctx.Query("cursor"); value != "" {
		cursor = &value
	}

	response, err := m.sessionService.GetHistory(ctx.Context(), &rest.GetHistoryRequest{
		ID:     ctx.Params("id"),
		Cursor: cursor,
	})
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

func (m *SessionController) SendMessage(ctx fiber.Ctx) error {
	request, err := utils.ParseBody[rest.SendMessageRequest](ctx)
	if err != nil {
		return err
	}
	request.ID = ctx.Params("id")

	response, err := m.sessionService.SendMessage(ctx.Context(), request)
	if err != nil {
		return err
	}

	return utils.ResponseSuccess(ctx, response, fiber.StatusOK)
}

// @Injectable
func NewSessionController(sessionService *services.SessionService) *SessionController {
	return &SessionController{sessionService: sessionService}
}
