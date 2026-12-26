package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"lifetime/server/core/response"
	"lifetime/server/core/security"
)

// RequireAuth validates the Bearer JWT token in the Authorization header.
func RequireAuth(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return response.Error(c, fiber.StatusUnauthorized, "Missing or invalid authorization token", "unauthorized")
		}
		tokenStr := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		claims, err := security.ParseJWT(jwtSecret, tokenStr)
		if err != nil || claims.Role != "admin" {
			return response.Error(c, fiber.StatusUnauthorized, "Invalid or expired token", "unauthorized")
		}
		c.Locals("role", claims.Role)
		return c.Next()
	}
}
