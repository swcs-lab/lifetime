package handler

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"lifetime/server/core/response"
	"lifetime/server/modules/auth/model"
	"lifetime/server/modules/auth/service"
)

// Handler exposes auth HTTP endpoints.
type Handler struct {
	svc      *service.Service
	validate *validator.Validate
}

// New creates a new auth handler.
func New(svc *service.Service) *Handler {
	return &Handler{
		svc:      svc,
		validate: validator.New(),
	}
}

// Login handles POST /api/v1/auth/login.
func (h *Handler) Login(c *fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Password is required", "validation_error")
	}

	res, err := h.svc.Login(c.UserContext(), req.Password)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "Incorrect password", "invalid_credentials")
	}
	return response.Success(c, res, "Login successful")
}

// ChangePassword handles POST /api/v1/auth/change-password.
func (h *Handler) ChangePassword(c *fiber.Ctx) error {
	var req model.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Passwords must match and be at least 8 characters", "validation_error")
	}

	if err := h.svc.ChangePassword(c.UserContext(), req.NewPassword); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "change_password_failed")
	}
	return response.Success(c, fiber.Map{
		"must_change_password": false,
	}, "Password updated")
}

// Me handles GET /api/v1/auth/me.
func (h *Handler) Me(c *fiber.Ctx) error {
	return response.Success(c, fiber.Map{
		"authenticated":        true,
		"must_change_password": h.svc.MustChangePassword(c.UserContext()),
	})
}
