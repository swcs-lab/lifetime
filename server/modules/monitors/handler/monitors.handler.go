package handler

import (
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"lifetime/server/core/response"
	"lifetime/server/modules/monitors/model"
	"lifetime/server/modules/monitors/service"
)

// Handler exposes HTTP endpoints for monitors, groups, and public status pages.
type Handler struct {
	svc      *service.Service
	validate *validator.Validate
}

// New creates a new monitor handler.
func New(svc *service.Service) *Handler {
	return &Handler{
		svc:      svc,
		validate: validator.New(),
	}
}

// PublicYears handles GET /api/v1/public/years.
func (h *Handler) PublicYears(c *fiber.Ctx) error {
	current, years := h.svc.GetAvailableYears()
	return response.Success(c, fiber.Map{
		"current_year": current,
		"years":        years,
	})
}

// PublicList handles GET /api/v1/public/monitors.
func (h *Handler) PublicList(c *fiber.Ctx) error {
	year, _ := strconv.Atoi(c.Query("year", "0"))
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	res, err := h.svc.GetPublicMonitorList(c.UserContext(), year, page, limit)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "monitor_list_failed")
	}
	return response.Success(c, res)
}

// PublicDetail handles GET /api/v1/public/monitors/:id.
func (h *Handler) PublicDetail(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid monitor ID", "invalid_id")
	}
	year, _ := strconv.Atoi(c.Query("year", "0"))
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	res, err := h.svc.GetPublicMonitorDetail(c.UserContext(), year, uint(id), page, limit)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "Monitor not found", "not_found")
	}
	return response.Success(c, res)
}

// PublicCalendar handles GET /api/v1/public/monitors/:id/calendar.
func (h *Handler) PublicCalendar(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid monitor ID", "invalid_id")
	}
	year, _ := strconv.Atoi(c.Query("year", "0"))
	days, _ := strconv.Atoi(c.Query("days", "365"))
	res, err := h.svc.GetPublicMonitorCalendar(c.UserContext(), year, uint(id), days)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "Monitor not found", "not_found")
	}
	return response.Success(c, res)
}

// PublicEventFeed handles GET /api/v1/public/events.
func (h *Handler) PublicEventFeed(c *fiber.Ctx) error {
	year, _ := strconv.Atoi(c.Query("year", "0"))
	to := time.Now().UTC()
	if year > 0 && year < to.Year() {
		to = time.Date(year, time.December, 31, 23, 59, 59, 0, time.UTC)
	}
	from := to.AddDate(0, 0, -30)
	if qFrom := c.Query("from"); qFrom != "" {
		if parsed, err := time.Parse(time.RFC3339, qFrom); err == nil {
			from = parsed
		}
	}
	if qTo := c.Query("to"); qTo != "" {
		if parsed, err := time.Parse(time.RFC3339, qTo); err == nil {
			to = parsed
		}
	}
	res, err := h.svc.GetPublicEventFeed(c.UserContext(), year, from, to)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "event_feed_failed")
	}
	return response.Success(c, res)
}

// Create handles POST /api/v1/monitors.
func (h *Handler) Create(c *fiber.Ctx) error {
	var req model.CreateMonitorRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "validation_error")
	}
	created, err := h.svc.CreateMonitor(c.UserContext(), req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "create_failed")
	}
	return response.Created(c, created)
}

// List handles GET /api/v1/monitors.
func (h *Handler) List(c *fiber.Ctx) error {
	list, err := h.svc.ListMonitors(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "list_failed")
	}
	return response.Success(c, list)
}

// Update handles PUT /api/v1/monitors/:id.
func (h *Handler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid monitor ID", "invalid_id")
	}
	var req model.CreateMonitorRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "validation_error")
	}
	updated, err := h.svc.UpdateMonitor(c.UserContext(), uint(id), req)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "Monitor not found", "not_found")
	}
	return response.Success(c, updated, "Monitor updated")
}

// TogglePause handles PATCH /api/v1/monitors/:id/toggle.
func (h *Handler) TogglePause(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid monitor ID", "invalid_id")
	}
	updated, err := h.svc.TogglePause(c.UserContext(), uint(id))
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "Monitor not found", "not_found")
	}
	return response.Success(c, updated, "Monitor status toggled")
}

// Delete handles DELETE /api/v1/monitors/:id.
func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid monitor ID", "invalid_id")
	}
	if err := h.svc.DeleteMonitor(c.UserContext(), uint(id)); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "delete_failed")
	}
	return response.Success(c, nil, "Monitor deleted")
}

// ListGroups handles GET /api/v1/groups.
func (h *Handler) ListGroups(c *fiber.Ctx) error {
	groups, err := h.svc.ListGroups(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "group_list_failed")
	}
	return response.Success(c, groups)
}

// CreateGroup handles POST /api/v1/groups.
func (h *Handler) CreateGroup(c *fiber.Ctx) error {
	var req model.GroupRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "validation_error")
	}
	grp, err := h.svc.CreateGroup(c.UserContext(), req.Name)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "group_create_failed")
	}
	return response.Created(c, grp)
}

// UpdateGroup handles PUT /api/v1/groups/:id.
func (h *Handler) UpdateGroup(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid group ID", "invalid_id")
	}
	var req model.GroupRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), "validation_error")
	}
	grp, err := h.svc.UpdateGroup(c.UserContext(), uint(id), req.Name)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "Group not found", "not_found")
	}
	return response.Success(c, grp, "Group updated")
}

// DeleteGroup handles DELETE /api/v1/groups/:id.
func (h *Handler) DeleteGroup(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Invalid group ID", "invalid_id")
	}
	if err := h.svc.DeleteGroup(c.UserContext(), uint(id)); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error(), "group_delete_failed")
	}
	return response.Success(c, nil, "Group deleted")
}
