package monitors

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"lifetime/server/core/archive"
	"lifetime/server/core/monitor"
	"lifetime/server/core/realtime"
	"lifetime/server/core/response"
	apiKeyService "lifetime/server/modules/api_keys/service"
	"lifetime/server/modules/monitors/model"
)

type clientTargetDTO struct {
	ID      string `json:"id"`
	GroupID string `json:"group_id"`
	Name    string `json:"name"`
	Target  string `json:"target"`
}

type integrationMonitorDTO struct {
	ID                  string     `json:"id"`
	Name                string     `json:"name"`
	Target              string     `json:"target"`
	Source              string     `json:"source"`
	Status              string     `json:"status"`
	ConsecutiveFailures int        `json:"consecutive_failures"`
	IsActive            bool       `json:"is_active"`
	LastCheckedAt       *time.Time `json:"last_checked_at,omitempty"`
	LastResponseTimeMs  int64      `json:"last_response_time_ms"`
}

type integrationGroupDTO struct {
	ID       string                  `json:"id"`
	Name     string                  `json:"name"`
	Monitors []integrationMonitorDTO `json:"monitors,omitempty"`
}

type clientReportRequest struct {
	ServerID       string `json:"server_id"`
	OK             bool   `json:"ok"`
	StatusCode     int    `json:"status_code"`
	ResponseTimeMs int64  `json:"response_time_ms"`
	ReasonShort    string `json:"reason_short"`
	ReasonFull     string `json:"reason_full"`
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

		var grp model.ServerGroup
		if err := db.WithContext(ctx).Where("id = ?", groupID).First(&grp).Error; err != nil {
			continue
		}

		var existing model.Monitor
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

		srv := model.Monitor{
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
	var servers []model.Monitor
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

// ClientRoutes registers SSE stream, client probe report, and API-key integration endpoints.
func ClientRoutes(v1 fiber.Router, db *gorm.DB, records *archive.RecordStore) {
	keySvc := apiKeyService.New(db)
	authMW := requireAPIKey(keySvc)

	clientGroup := v1.Group("/client", authMW)

	clientGroup.Get("/stream", func(c *fiber.Ctx) error {
		apiKeyID, _ := c.Locals("api_key_id").(string)
		formatParam := c.Query("format")
		if formatParam == "" {
			formatParam = c.Get("X-Lifetime-Format")
		}
		_ = syncClientFormat(c.UserContext(), db, apiKeyID, formatParam)

		c.Set("Content-Type", "text/event-stream")
		c.Set("Cache-Control", "no-cache")
		c.Set("Connection", "keep-alive")
		c.Set("X-Accel-Buffering", "no")

		c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
			ch := realtime.DefaultClientHub.Subscribe(apiKeyID)
			defer realtime.DefaultClientHub.Unsubscribe(apiKeyID, ch)

			writeTargets := func() bool {
				targets := listClientTargets(context.Background(), db, apiKeyID)
				payload, err := json.Marshal(targets)
				if err != nil {
					return false
				}
				if _, err := fmt.Fprintf(w, "event: targets\ndata: %s\n\n", payload); err != nil {
					return false
				}
				return w.Flush() == nil
			}

			if !writeTargets() {
				return
			}

			ticker := time.NewTicker(15 * time.Second)
			defer ticker.Stop()

			for {
				select {
				case _, ok := <-ch:
					if !ok {
						return
					}
					if !writeTargets() {
						return
					}
				case <-ticker.C:
					if _, err := fmt.Fprintf(w, ": keepalive\n\n"); err != nil {
						return
					}
					if w.Flush() != nil {
						return
					}
				}
			}
		})
		return nil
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

		var srv model.Monitor
		if err := db.WithContext(c.UserContext()).
			Where("id = ? AND api_key_id = ? AND source = ?", req.ServerID, apiKeyID, "client").
			First(&srv).Error; err != nil {
			return response.Error(c, fiber.StatusNotFound, "Client server not found", "not_found")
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
			c.UserContext(),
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
		return response.Success(c, fiber.Map{"recorded": true})
	})

	integrationGroup := v1.Group("/integration", authMW)
	integrationGroup.Get("/monitors", func(c *fiber.Ctx) error {
		var groups []model.ServerGroup
		if err := db.WithContext(c.UserContext()).Preload("Monitors", func(tx *gorm.DB) *gorm.DB {
			return tx.Order("created_at ASC")
		}).Order("created_at ASC").Find(&groups).Error; err != nil {
			return response.Error(c, fiber.StatusInternalServerError, err.Error(), "integration_failed")
		}

		upCount, downCount, pausedCount, totalCount := 0, 0, 0, 0
		dtoGroups := make([]integrationGroupDTO, 0, len(groups))
		for i := range groups {
			gDTO := integrationGroupDTO{
				ID:   groups[i].ID,
				Name: groups[i].Name,
			}
			if len(groups[i].Monitors) > 0 {
				gDTO.Monitors = make([]integrationMonitorDTO, 0, len(groups[i].Monitors))
				for j := range groups[i].Monitors {
					m := groups[i].Monitors[j]
					totalCount++
					switch m.Status {
					case "down":
						downCount++
					case "paused":
						pausedCount++
					default:
						upCount++
					}
					gDTO.Monitors = append(gDTO.Monitors, integrationMonitorDTO{
						ID:                  m.ID,
						Name:                m.Name,
						Target:              m.Target,
						Source:              m.Source,
						Status:              m.Status,
						ConsecutiveFailures: m.ConsecutiveFailures,
						IsActive:            m.IsActive,
						LastCheckedAt:       m.LastCheckedAt,
						LastResponseTimeMs:  m.LastResponseTimeMs,
					})
				}
			}
			dtoGroups = append(dtoGroups, gDTO)
		}

		overall := "operational"
		if downCount > 0 && upCount > 0 {
			overall = "degraded"
		} else if downCount > 0 && upCount == 0 {
			overall = "down"
		} else if totalCount > 0 && pausedCount == totalCount {
			overall = "paused"
		}

		return response.Success(c, fiber.Map{
			"overall_status": overall,
			"total_count":    totalCount,
			"up_count":       upCount,
			"down_count":     downCount,
			"paused_count":   pausedCount,
			"groups":         dtoGroups,
			"updated_at":     time.Now().UTC().Format(time.RFC3339),
		})
	})
}
