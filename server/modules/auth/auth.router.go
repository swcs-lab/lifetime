package auth

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"lifetime/server/middlewares"
	"lifetime/server/modules/auth/handler"
	"lifetime/server/modules/auth/service"
)

// Routes registers auth endpoints under /api/v1/auth.
func Routes(v1 fiber.Router, db *gorm.DB, jwtSecret string) {
	svc := service.New(db, jwtSecret)
	h := handler.New(svc)

	group := v1.Group("/auth")
	group.Post("/login", h.Login)
	group.Post("/change-password", middlewares.RequireAuth(jwtSecret), h.ChangePassword)
	group.Get("/me", middlewares.RequireAuth(jwtSecret), h.Me)
}
