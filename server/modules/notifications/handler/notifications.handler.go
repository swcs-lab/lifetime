package handler

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"lifetime/server/core/response"
	"lifetime/server/modules/notifications/model"
	"lifetime/server/modules/notifications/service"
)

// Handler exposes HTTP endpoints for notification channels.
type Handler struct {
	svc      *service.Service
	validate *validator.Validate
}

// New creates a new notifications handler.
func New(svc *service.Service) *Handler {
	return &Handler{
		svc:      svc,
		validate: validator.New(),
	}
}

// List handles GET /api/v1/notifications.
func (h *Handler) List(c *fiber.Ctx) error {
	list, err := h.svc.List(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "list_failed")
	}
	return response.Success(c, list)
}

// Create handles POST /api/v1/notifications.
func (h *Handler) Create(c *fiber.Ctx) error {
	var req model.UpsertChannelRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "validation_error")
	}
	created, err := h.svc.Create(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "create_failed")
	}
	return response.Created(c, created)
}

// Update handles PUT /api/v1/notifications/:id.
func (h *Handler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid channel ID", "invalid_id")
	}
	var req model.UpsertChannelRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "validation_error")
	}
	updated, err := h.svc.Update(c.UserContext(), uint(id), req)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "Channel not found", "not_found")
	}
	return response.Success(c, updated, "Channel updated")
}

// Toggle handles PATCH /api/v1/notifications/:id/toggle.
func (h *Handler) Toggle(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid channel ID", "invalid_id")
	}
	updated, err := h.svc.Toggle(c.UserContext(), uint(id))
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "Channel not found", "not_found")
	}
	return response.Success(c, updated, "Channel toggled")
}

// Delete handles DELETE /api/v1/notifications/:id.
func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid channel ID", "invalid_id")
	}
	if err := h.svc.Delete(c.UserContext(), uint(id)); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "delete_failed")
	}
	return response.Success(c, nil, "Channel deleted")
}

// Test handles POST /api/v1/notifications/:id/test.
func (h *Handler) Test(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid channel ID", "invalid_id")
	}
	if err := h.svc.Test(c.UserContext(), uint(id)); err != nil {
		return response.Error(c, fiber.StatusBadGateway, err.Error(), "test_failed")
	}
	return response.Success(c, nil, "Test notification sent")
}
