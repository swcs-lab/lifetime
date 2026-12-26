package monitors

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"lifetime/server/core/archive"
	"lifetime/server/middlewares"
	"lifetime/server/modules/monitors/handler"
	"lifetime/server/modules/monitors/service"
)

// Routes registers monitor, group, and year-aware public status endpoints under /api/v1.
func Routes(v1 fiber.Router, db *gorm.DB, records *archive.RecordStore, jwtSecret string) {
	svc := service.New(db, records)
	h := handler.New(svc)

	pub := v1.Group("/public")
	pub.Get("/years", h.PublicYears)
	pub.Get("/monitors", h.PublicList)
	pub.Get("/monitors/:id", h.PublicDetail)
	pub.Get("/monitors/:id/calendar", h.PublicCalendar)
	pub.Get("/events", h.PublicEventFeed)

	protected := v1.Group("/monitors", middlewares.RequireAuth(jwtSecret))
	protected.Get("/", h.List)
	protected.Post("/", h.Create)
	protected.Put("/:id", h.Update)
	protected.Patch("/:id/toggle", h.TogglePause)
	protected.Delete("/:id", h.Delete)

	groups := v1.Group("/groups", middlewares.RequireAuth(jwtSecret))
	groups.Get("/", h.ListGroups)
	groups.Post("/", h.CreateGroup)
	groups.Put("/:id", h.UpdateGroup)
	groups.Delete("/:id", h.DeleteGroup)
}
