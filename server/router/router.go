package router

import (
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"gorm.io/gorm"

	"lifetime/server/core/realtime"
	"lifetime/server/core/response"
	"lifetime/server/modules/auth"
	"lifetime/server/modules/monitors"
	"lifetime/server/modules/notifications"
	"lifetime/server/modules/settings"
)

// NewApp configures Fiber v2 routes, /ws/hot-reload, /api/v1 endpoints, and embedded Vue SPA serving.
func NewApp(db *gorm.DB, webFS fs.FS, jwtSecret, version string, hotReload bool) *fiber.App {

	app := fiber.New(fiber.Config{
		AppName:               "Lifetime",
		DisableStartupMessage: true,
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
		Next: func(c *fiber.Ctx) bool {
			return strings.HasPrefix(c.Path(), "/ws")
		},
	}))
	app.Use(logger.New(logger.Config{
		Format:     "${time} | ${status} | ${latency} | ${ip} | ${method} | ${path}\n",
		TimeFormat: "2006-01-02 15:04:05",
		Next: func(c *fiber.Ctx) bool {
			p := c.Path()
			return !strings.HasPrefix(p, "/api") && !strings.HasPrefix(p, "/ws")
		},
	}))
	app.Use(cors.New())

	bootID := strconv.FormatInt(time.Now().UnixNano(), 36)
	app.Use("/ws", realtime.WebSocketUpgradeMiddleware())
	app.Get("/ws/hot-reload", func(c *fiber.Ctx) error {
		if !hotReload {
			return c.SendStatus(fiber.StatusForbidden)
		}
		return realtime.HotReloadWebSocketHandler(bootID)(c)
	})

	v1 := app.Group("/api/v1")
	v1.Get("/health", func(c *fiber.Ctx) error {
		sqlDB, err := db.DB()
		dbOK := err == nil && sqlDB.Ping() == nil
		return response.Success(c, fiber.Map{
			"status":   "ok",
			"version":  version,
			"database": dbOK,
		})
	})

	auth.Routes(v1, db, jwtSecret)
	settings.Routes(v1, db, jwtSecret)
	monitors.Routes(v1, db, jwtSecret)
	notifications.Routes(v1, db, jwtSecret)

	// Never fall back to SPA index.html for unknown API routes.
	app.Use("/api/*", func(c *fiber.Ctx) error {
		return response.Error(c, fiber.StatusNotFound, "API endpoint not found", "not_found")
	})

	// Embedded Vue 3 SPA + static assets.
	app.Use("/", filesystem.New(filesystem.Config{
		Root:         http.FS(webFS),
		Browse:       false,
		Index:        "index.html",
		NotFoundFile: "index.html",
	}))

	return app
}
