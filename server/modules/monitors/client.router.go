package monitors

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"gorm.io/gorm"

	"lifetime/server/core/archive"
	"lifetime/server/core/monitor"
	"lifetime/server/core/realtime"
	"lifetime/server/core/response"
	apiKeyService "lifetime/server/modules/api_keys/service"
	"lifetime/server/modules/monitors/model"
	monitorsService "lifetime/server/modules/monitors/service"
)

type clientTargetDTO struct {
	ID      string `json:"id"`
	GroupID string `json:"group_id"`
	Name    string `json:"name"`
	Target  string `json:"target"`
}

type clientReportRequest struct {
	ServerID       string `json:"server_id"`
	OK             bool   `json:"ok"`
	StatusCode     int    `json:"status_code"`
	ResponseTimeMs int64  `json:"response_time_ms"`
	ReasonShort    string `json:"reason_short"`
	ReasonFull     string `json:"reason_full"`
}

type wsClientEnvelope struct {
	Type    string              `json:"type"`
	Targets []clientTargetDTO   `json:"targets,omitempty"`
	Report  *clientReportRequest `json:"report,omitempty"`
}

var clientConnTracker = struct {
	mu     sync.Mutex
	counts map[string]int
}{
	counts: make(map[string]int),
}

func addClientConn(apiKeyID string) {
	clientConnTracker.mu.Lock()
	clientConnTracker.counts[apiKeyID]++
	clientConnTracker.mu.Unlock()
}

func removeClientConn(apiKeyID string) int {
	clientConnTracker.mu.Lock()
	defer clientConnTracker.mu.Unlock()
	if clientConnTracker.counts[apiKeyID] > 0 {
		clientConnTracker.counts[apiKeyID]--
	}
	remaining := clientConnTracker.counts[apiKeyID]
	if remaining <= 0 {
		delete(clientConnTracker.counts, apiKeyID)
		return 0
	}
	return remaining
}

func extractAPIKey(c *fiber.Ctx) string {
	auth := strings.TrimSpace(c.Get("Authorization"))
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	if xKey := strings.TrimSpace(c.Get("X-API-Key")); xKey != "" {
		return xKey
	}
	return strings.TrimSpace(c.Query("key"))
}

func requireAPIKey(svc *apiKeyService.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rawKey := extractAPIKey(c)
		keyRec, err := svc.ValidateKey(c.UserContext(), rawKey)
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "Invalid or missing API key", "unauthorized")
		}
		c.Locals("api_key_id", keyRec.ID)
		return c.Next()
	}
}

func syncClientFormat(ctx context.Context, db *gorm.DB, apiKeyID, formatStr string) error {
	trimmed := strings.TrimSpace(formatStr)
	if trimmed == "" {
		return nil
	}
	entries := strings.Split(trimmed, "|||")
	for _, entry := range entries {
		parts := strings.SplitN(strings.TrimSpace(entry), "///", 3)
		if len(parts) != 3 {
			continue
		}
		groupID := strings.TrimSpace(parts[0])
		target := strings.TrimSpace(parts[1])
		name := strings.TrimSpace(parts[2])
		if groupID == "" || target == "" || name == "" {
			continue
		}
		if _, err := url.ParseRequestURI(target); err != nil {
			continue
		}

		var grp model.Group
		if err := db.WithContext(ctx).Where("id = ?", groupID).First(&grp).Error; err != nil {
			continue
		}

		var existing model.Server
		err := db.WithContext(ctx).
			Where("api_key_id = ? AND group_id = ? AND target = ?", apiKeyID, groupID, target).
			First(&existing).Error
		if err == nil {
			if existing.Name != name || existing.Source != "client" {
				_ = db.WithContext(ctx).Model(&existing).Updates(map[string]any{
					"name":   name,
					"source": "client",
				}).Error
			}
			continue
		}

		srv := model.Server{
			GroupID:  groupID,
			Name:     name,
			Target:   target,
			Source:   "client",
			APIKeyID: apiKeyID,
			Status:   "up",
			IsActive: true,
		}
		_ = db.WithContext(ctx).Create(&srv).Error
	}
	return nil
}

func listClientTargets(ctx context.Context, db *gorm.DB, apiKeyID string) []clientTargetDTO {
	var servers []model.Server
	_ = db.WithContext(ctx).
		Where("source = ? AND api_key_id = ? AND is_active = ? AND status != ?", "client", apiKeyID, true, "paused").
		Order("created_at ASC").
		Find(&servers).Error

	out := make([]clientTargetDTO, 0, len(servers))
	for i := range servers {
		out = append(out, clientTargetDTO{
			ID:      servers[i].ID,
			GroupID: servers[i].GroupID,
			Name:    servers[i].Name,
			Target:  servers[i].Target,
		})
	}
	return out
}

func recordClientReport(
	ctx context.Context,
	db *gorm.DB,
	records *archive.RecordStore,
	apiKeyID string,
	req clientReportRequest,
) bool {
	if strings.TrimSpace(req.ServerID) == "" {
		return false
	}
	var srv model.Server
	if err := db.WithContext(ctx).
		Where("id = ? AND api_key_id = ? AND source = ?", req.ServerID, apiKeyID, "client").
		First(&srv).Error; err != nil {
		return false
	}

	shortReason := strings.TrimSpace(req.ReasonShort)
	if shortReason == "" {
		if req.OK {
			shortReason = "OK"
		} else {
			shortReason = "Connection Timeout"
		}
	}
	fullReason := strings.TrimSpace(req.ReasonFull)
	if fullReason == "" {
		if req.OK {
			fullReason = "Client local probe succeeded."
		} else {
			fullReason = "Connection timed out or service unreachable."
		}
	}

	monitor.RecordProbeResult(
		ctx,
		db,
		records,
		srv,
		req.OK,
		req.StatusCode,
		req.ResponseTimeMs,
		shortReason,
		fullReason,
		time.Now().UTC(),
	)
	return true
}

func markClientServersDisconnected(db *gorm.DB, records *archive.RecordStore, apiKeyID string) {
	var servers []model.Server
	if err := db.WithContext(context.Background()).
		Where("source = ? AND api_key_id = ? AND is_active = ? AND status != ?", "client", apiKeyID, true, "paused").
		Find(&servers).Error; err != nil {
		return
	}
	now := time.Now().UTC()
	for i := range servers {
		monitor.RecordProbeResult(
			context.Background(),
			db,
			records,
			servers[i],
			false,
			0,
			0,
			"Client Disconnected",
			"Client agent WebSocket connection closed.",
			now,
		)
	}
}

// ClientRoutes registers WebSocket client agent endpoints and API-key integration endpoints.
func ClientRoutes(v1 fiber.Router, db *gorm.DB, records *archive.RecordStore) {
	keySvc := apiKeyService.New(db)
	authMW := requireAPIKey(keySvc)
	monSvc := monitorsService.New(db, records)

	clientGroup := v1.Group("/client", authMW)
	clientGroup.Use("/ws", realtime.WebSocketUpgradeMiddleware())
	clientGroup.Get("/ws", func(c *fiber.Ctx) error {
		apiKeyID, _ := c.Locals("api_key_id").(string)
		formatParam := c.Query("format")
		if formatParam == "" {
			formatParam = c.Get("X-Lifetime-Format")
		}
		_ = syncClientFormat(c.UserContext(), db, apiKeyID, formatParam)
		realtime.DefaultStatusHub.Broadcast("", "sync")

		return websocket.New(func(conn *websocket.Conn) {
			addClientConn(apiKeyID)
			defer func() {
				if removeClientConn(apiKeyID) == 0 {
					markClientServersDisconnected(db, records, apiKeyID)
				}
			}()

			ch := realtime.DefaultClientHub.Subscribe(apiKeyID)
			defer realtime.DefaultClientHub.Unsubscribe(apiKeyID, ch)

			var writeMu sync.Mutex
			writeTargets := func() error {
				targets := listClientTargets(context.Background(), db, apiKeyID)
				payload, err := json.Marshal(wsClientEnvelope{
					Type:    "targets",
					Targets: targets,
				})
				if err != nil {
					return err
				}
				writeMu.Lock()
				defer writeMu.Unlock()
				return conn.WriteMessage(websocket.TextMessage, payload)
			}

			if err := writeTargets(); err != nil {
				return
			}

			done := make(chan struct{})
			go func() {
				defer close(done)
				for {
					_, raw, err := conn.ReadMessage()
					if err != nil {
						return
					}
					var msg wsClientEnvelope
					if err := json.Unmarshal(raw, &msg); err != nil {
						continue
					}
					if msg.Type == "report" && msg.Report != nil {
						recordClientReport(context.Background(), db, records, apiKeyID, *msg.Report)
					}
				}
			}()

			ticker := time.NewTicker(15 * time.Second)
			defer ticker.Stop()

			for {
				select {
				case <-done:
					return
				case _, ok := <-ch:
					if !ok {
						return
					}
					if err := writeTargets(); err != nil {
						return
					}
				case <-ticker.C:
					writeMu.Lock()
					err := conn.WriteMessage(websocket.PingMessage, []byte("keepalive"))
					writeMu.Unlock()
					if err != nil {
						return
					}
				}
			}
		})(c)
	})

	clientGroup.Post("/report", func(c *fiber.Ctx) error {
		apiKeyID, _ := c.Locals("api_key_id").(string)
		var req clientReportRequest
		if err := c.BodyParser(&req); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "Invalid JSON payload", "invalid_json")
		}
		if strings.TrimSpace(req.ServerID) == "" {
			return response.Error(c, fiber.StatusUnprocessableEntity, "server_id is required", "validation_error")
		}
		if !recordClientReport(c.UserContext(), db, records, apiKeyID, req) {
			return response.Error(c, fiber.StatusNotFound, "Client server not found", "not_found")
		}
		return response.Success(c, fiber.Map{"recorded": true})
	})

	handleIntegration := func(c *fiber.Ctx) error {
		year := time.Now().UTC().Year()
		if yearParam := strings.TrimSpace(c.Params("year")); yearParam != "" {
			parsed, err := strconv.Atoi(yearParam)
			if err != nil || parsed < 2000 || parsed > 2100 {
				return response.Error(c, fiber.StatusBadRequest, "Invalid year parameter", "invalid_year")
			}
			year = parsed
		}
		data, err := monSvc.IntegrationOverview(c.UserContext(), year)
		if err != nil {
			return response.Error(c, fiber.StatusInternalServerError, err.Error(), "integration_failed")
		}
		return response.Success(c, data)
	}

	integrationGroup := v1.Group("/integration", authMW)
	integrationGroup.Get("/", handleIntegration)
	integrationGroup.Get("/:year", handleIntegration)
}
