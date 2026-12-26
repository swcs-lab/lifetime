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
		"totp_enabled":         h.svc.IsTOTPEnabled(c.UserContext()),
	})
}

// VerifyTOTP handles POST /api/v1/auth/verify-totp.
func (h *Handler) VerifyTOTP(c *fiber.Ctx) error {
	var req model.VerifyTOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Valid 6-digit TOTP code is required", "validation_error")
	}

	res, err := h.svc.VerifyTOTP(c.UserContext(), req.TOTPToken, req.Code)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, err.Error(), "invalid_totp")
	}
	return response.Success(c, res, "TOTP verified")
}

// TOTPStatus handles GET /api/v1/auth/totp.
func (h *Handler) TOTPStatus(c *fiber.Ctx) error {
	return response.Success(c, model.TOTPStatusResponse{
		Enabled: h.svc.IsTOTPEnabled(c.UserContext()),
	})
}

// SetupTOTP handles POST /api/v1/auth/totp/setup.
func (h *Handler) SetupTOTP(c *fiber.Ctx) error {
	res, err := h.svc.SetupTOTP()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "totp_setup_failed")
	}
	return response.Success(c, res, "TOTP setup generated")
}

// EnableTOTP handles POST /api/v1/auth/totp/enable.
func (h *Handler) EnableTOTP(c *fiber.Ctx) error {
	var req model.EnableTOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Valid secret and 6-digit code are required", "validation_error")
	}

	if err := h.svc.EnableTOTP(c.UserContext(), req.Secret, req.Code); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "totp_enable_failed")
	}
	return response.Success(c, model.TOTPStatusResponse{Enabled: true}, "Two-factor authentication enabled")
}

// DisableTOTP handles POST /api/v1/auth/totp/disable.
func (h *Handler) DisableTOTP(c *fiber.Ctx) error {
	if err := h.svc.DisableTOTP(c.UserContext()); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "totp_disable_failed")
	}
	return response.Success(c, model.TOTPStatusResponse{Enabled: false}, "Two-factor authentication disabled")
}
