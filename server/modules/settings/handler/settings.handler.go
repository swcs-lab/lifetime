package handler

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"lifetime/server/core/response"
	"lifetime/server/modules/settings/model"
	"lifetime/server/modules/settings/service"
	"lifetime/server/version"
)

// Handler exposes settings HTTP endpoints.
type Handler struct {
	svc      *service.Service
	validate *validator.Validate
}

// New creates a new settings handler.
func New(svc *service.Service) *Handler {
	return &Handler{
		svc:      svc,
		validate: validator.New(),
	}
}

// GetPublic returns non-sensitive site settings.
func (h *Handler) GetPublic(c *fiber.Ctx) error {
	return response.Success(c, fiber.Map{
		"site_title": h.svc.Get(c.UserContext(), "site_title", "Lifetime Status"),
		"version":    version.AppVersion,
	})
}

// Update updates site settings (JWT protected).
func (h *Handler) Update(c *fiber.Ctx) error {
	var req model.UpdateSettingsRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "validation_error")
	}
	if err := h.svc.Set(c.UserContext(), "site_title", req.SiteTitle); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "save_failed")
	}
	return response.Success(c, fiber.Map{
		"site_title": req.SiteTitle,
	}, "Settings updated")
}
