package router

import (
	"bytes"
	"html/template"
	"io/fs"
	"net"
	"net/http"
	"path"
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

	"lifetime/server/core/archive"
	"lifetime/server/core/realtime"
	"lifetime/server/core/response"
	"lifetime/server/core/updater"
	"lifetime/server/middlewares"
	"lifetime/server/modules/api_keys"
	"lifetime/server/modules/auth"
	"lifetime/server/modules/backups"
	"lifetime/server/modules/monitors"
	"lifetime/server/modules/notifications"
	"lifetime/server/modules/settings"
	settingsService "lifetime/server/modules/settings/service"
)

type htmlTemplateData struct {
	Lang         string
	Dir          string
	Title        string
	Description  string
	SiteName     string
	ThemeColor   string
	Robots       string
	CanonicalURL string
	FaviconIco   string
}

// NewApp configures Fiber v2 routes, /ws/hot-reload, /api/v1 endpoints, and dynamic embedded Vue SPA serving.
func NewApp(db *gorm.DB, records *archive.RecordStore, webFS fs.FS, jwtSecret, version string, hotReload bool, upd *updater.Manager, onRestart func()) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "Lifetime",
		DisableStartupMessage: true,
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
		Next: func(c *fiber.Ctx) bool {
			p := c.Path()
			return strings.HasPrefix(p, "/ws") || strings.HasPrefix(p, "/api/v1/client/ws")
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
		if !hotReload || !isLocalhostRequest(c) {
			return c.SendStatus(fiber.StatusForbidden)
		}
		return realtime.HotReloadWebSocketHandler(bootID)(c)
	})
	app.Get("/ws/status", realtime.StatusWebSocketHandler())

	v1 := app.Group("/api/v1")
	v1.Get("/health", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		sqlDB, err := db.DB()
		dbOK := err == nil && sqlDB.Ping() == nil
		return response.Success(c, fiber.Map{
			"status":   "ok",
			"version":  version,
			"database": dbOK,
		})
	})

	v1.Get("/version", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		if upd == nil {
			return response.Success(c, updater.StatusResponse{CurrentVersion: version})
		}
		return response.Success(c, upd.Status())
	})

	v1.Post("/system/update", middlewares.RequireAuth(jwtSecret), func(c *fiber.Ctx) error {
		if upd == nil {
			return response.Error(c, fiber.StatusServiceUnavailable, "Updater not initialized", "updater_unavailable")
		}
		target, err := upd.TriggerUpdate(onRestart)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), "update_rejected")
		}
		return response.Success(c, fiber.Map{
			"target_version": target,
			"status":         "updating",
		}, "Update started")
	})

	auth.Routes(v1, db, jwtSecret)
	api_keys.Routes(v1, db, jwtSecret)
	settings.Routes(v1, db, jwtSecret)
	monitors.Routes(v1, db, records, jwtSecret)
	monitors.ClientRoutes(v1, db, records)
	notifications.Routes(v1, db, jwtSecret)
	backups.Routes(v1, db, records, jwtSecret)

	// Never fall back to SPA index.html for unknown API routes.
	app.Use("/api/*", func(c *fiber.Ctx) error {
		return response.Error(c, fiber.StatusNotFound, "API endpoint not found", "not_found")
	})

	indexTmpl := loadIndexTemplate(webFS)
	settingsSvc := settingsService.New(db)

	renderSPA := func(c *fiber.Ctx) error {
		siteTitle := settingsSvc.Get(c.UserContext(), "site_title", "Lifetime")
		data := htmlTemplateData{
			Lang:         "en",
			Dir:          "ltr",
			Title:        siteTitle,
			Description:  "Real-time server uptime monitoring and service status powered by Lifetime (SWCS Foundation).",
			SiteName:     siteTitle,
			ThemeColor:   "#10b981",
			Robots:       "index,follow",
			CanonicalURL: c.BaseURL() + c.OriginalURL(),
			FaviconIco:   "/favicon.ico",
		}
		if indexTmpl == nil {
			return c.Status(fiber.StatusInternalServerError).SendString("index.html template missing")
		}
		var buf bytes.Buffer
		if err := indexTmpl.Execute(&buf, data); err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
		c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
		return c.Send(buf.Bytes())
	}

	app.Get("/", renderSPA)

	staticHandler := filesystem.New(filesystem.Config{
		Root:   http.FS(webFS),
		Browse: false,
	})

	app.Use("/", func(c *fiber.Ctx) error {
		reqPath := strings.TrimPrefix(path.Clean(c.Path()), "/")
		if reqPath != "" && reqPath != "." && reqPath != "index.html" {
			if f, err := webFS.Open(reqPath); err == nil {
				_ = f.Close()
				return staticHandler(c)
			}
		}
		return renderSPA(c)
	})

	return app
}

func isLocalhostRequest(c *fiber.Ctx) bool {
	host := strings.TrimSpace(c.Hostname())
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func loadIndexTemplate(webFS fs.FS) *template.Template {
	raw, err := fs.ReadFile(webFS, "index.html")
	if err != nil {
		return nil
	}
	tmpl, err := template.New("index.html").Parse(string(raw))
	if err != nil {
		return nil
	}
	return tmpl
}
