package api_keys

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"lifetime/server/middlewares"
	"lifetime/server/modules/api_keys/handler"
	"lifetime/server/modules/api_keys/service"
)

// Routes registers API key endpoints under /api/v1/api-keys.
func Routes(v1 fiber.Router, db *gorm.DB, jwtSecret string) {
	svc := service.New(db)
	h := handler.New(svc)

	group := v1.Group("/api-keys", middlewares.RequireAuth(jwtSecret))
	group.Get("/", h.List)
	group.Post("/", h.Create)
	group.Post("/:id/regenerate", h.Regenerate)
	group.Delete("/:id", h.Delete)
}
