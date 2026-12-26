package notifications

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"lifetime/server/middlewares"
	"lifetime/server/modules/notifications/handler"
	"lifetime/server/modules/notifications/service"
)

// Routes registers JWT-protected notification channel endpoints under /api/v1/notifications.
func Routes(v1 fiber.Router, db *gorm.DB, jwtSecret string) {
	svc := service.New(db)
	h := handler.New(svc)

	group := v1.Group("/notifications", middlewares.RequireAuth(jwtSecret))
	group.Get("/", h.List)
	group.Post("/", h.Create)
	group.Put("/:id", h.Update)
	group.Patch("/:id/toggle", h.Toggle)
	group.Delete("/:id", h.Delete)
	group.Post("/:id/test", h.Test)
}
