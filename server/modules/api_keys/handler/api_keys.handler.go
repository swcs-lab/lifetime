package handler

import (
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"lifetime/server/core/response"
	"lifetime/server/modules/api_keys/model"
	"lifetime/server/modules/api_keys/service"
)

// Handler exposes API key management endpoints.
type Handler struct {
	svc      *service.Service
	validate *validator.Validate
}

// New creates a new API key handler.
func New(svc *service.Service) *Handler {
	return &Handler{
		svc:      svc,
		validate: validator.New(),
	}
}

// List handles GET /api/v1/api-keys.
func (h *Handler) List(c *fiber.Ctx) error {
	list, err := h.svc.List(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "api_key_list_failed")
	}
	return response.Success(c, list)
}

// Create handles POST /api/v1/api-keys.
func (h *Handler) Create(c *fiber.Ctx) error {
	var req model.CreateAPIKeyRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "validation_error")
	}
	rec, plain, err := h.svc.Create(c.UserContext(), req.Name)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "api_key_create_failed")
	}
	return response.Created(c, fiber.Map{
		"api_key":   rec,
		"plain_key": plain,
	}, "API key created")
}

// Regenerate handles POST /api/v1/api-keys/:id/regenerate.
func (h *Handler) Regenerate(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return response.Error(c, fiber.StatusBadRequest, "Invalid API key ID", "invalid_id")
	}
	rec, plain, err := h.svc.Regenerate(c.UserContext(), id)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error(), "not_found")
	}
	return response.Success(c, fiber.Map{
		"api_key":   rec,
		"plain_key": plain,
	}, "API key regenerated")
}

// Delete handles DELETE /api/v1/api-keys/:id.
func (h *Handler) Delete(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return response.Error(c, fiber.StatusBadRequest, "Invalid API key ID", "invalid_id")
	}
	if err := h.svc.Delete(c.UserContext(), id); err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error(), "not_found")
	}
	return response.Success(c, nil, "API key deleted")
}
