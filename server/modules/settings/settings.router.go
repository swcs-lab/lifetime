package settings

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"lifetime/server/middlewares"
	"lifetime/server/modules/settings/handler"
	"lifetime/server/modules/settings/service"
)

// Routes registers public and protected settings endpoints.
func Routes(v1 fiber.Router, db *gorm.DB, jwtSecret string) {
	svc := service.New(db)
	h := handler.New(svc)

	v1.Get("/public/settings", h.GetPublic)
	v1.Put("/settings", middlewares.RequireAuth(jwtSecret), h.Update)
}
