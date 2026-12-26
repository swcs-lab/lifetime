package monitor

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"gorm.io/gorm"

	"lifetime/server/core/archive"
	"lifetime/server/core/notifier"
	"lifetime/server/core/realtime"
	"lifetime/server/modules/monitors/model"
	notifModel "lifetime/server/modules/notifications/model"
)

// Engine runs concurrent uptime probes on a 10-second scheduling tick, writing records to <YYYY>.db.
type Engine struct {
	db      *gorm.DB
	records *archive.RecordStore
	client  *http.Client
	wg      sync.WaitGroup
}

// NewEngine creates a new monitor engine backed by database.db and yearly RecordStore.
func NewEngine(db *gorm.DB, records *archive.RecordStore) *Engine {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}
	return &Engine{
		db:      db,
		records: records,
		client: &http.Client{
			Timeout:   15 * time.Second,
			Transport: transport,
		},
	}
}

// Start launches the 10-second scheduler loop until ctx is canceled.
func (e *Engine) Start(ctx context.Context) {
	e.wg.Add(1)
	go e.runScheduler(ctx)
}

// Wait blocks until all active probe goroutines finish during graceful shutdown.
func (e *Engine) Wait() {
	e.wg.Wait()
}

func (e *Engine) runScheduler(ctx context.Context) {
	defer e.wg.Done()

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	e.checkDueMonitors(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.checkDueMonitors(ctx)
		}
	}
}

func (e *Engine) checkDueMonitors(ctx context.Context) {
	var monitors []model.Server
	if err := e.db.WithContext(ctx).Where("is_active = ? AND status != ?", true, "paused").Find(&monitors).Error; err != nil {
		log.Printf("monitor scheduler query error: %v", err)
		return
	}

	now := time.Now().UTC()
	for i := range monitors {
		m := monitors[i]
		if m.Source == "client" {
			continue
		}
		const interval = 10 * time.Second
		if m.LastCheckedAt != nil && now.Sub(*m.LastCheckedAt) < interval-time.Second {
			continue
		}

		e.wg.Add(1)
		go func(target model.Server) {
			defer e.wg.Done()
			e.executeProbe(ctx, target)
		}(m)
	}
}

func (e *Engine) executeProbe(ctx context.Context, m model.Server) {
	probeCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	start := time.Now()
	ok, code, shortReason, fullReason := e.runProbe(probeCtx, m)
	elapsedMs := time.Since(start).Milliseconds()

	now := time.Now().UTC()
	if !ok {
		elapsedMs = 0
	}
	RecordProbeResult(ctx, e.db, e.records, m, ok, code, elapsedMs, shortReason, fullReason, now)
}

// RecordProbeResult persists one probe check, handles UP/DOWN transitions, and triggers notifications.
func RecordProbeResult(
	ctx context.Context,
	db *gorm.DB,
	records *archive.RecordStore,
	m model.Server,
	ok bool,
	code int,
	elapsedMs int64,
	shortReason string,
	fullReason string,
	now time.Time,
) {
	status := "up"
	if !ok {
		status = "down"
		elapsedMs = 0
	}

	recordDB, recErr := records.ForTime(now)
	if recErr != nil {
		log.Printf("open yearly record db error: %v", recErr)
		return
	}

	check := model.MonitorCheck{
		ServerID:       m.ID,
		Status:         status,
		StatusCode:     code,
		ResponseTimeMs: elapsedMs,
		ErrorMessage:   shortReason,
		CheckedAt:      now,
	}
	_ = recordDB.WithContext(ctx).Create(&check).Error

	updates := map[string]any{
		"last_checked_at":       now,
		"last_response_time_ms": elapsedMs,
	}

	if ok {
		if m.Status == "down" {
			updates["status"] = "up"
			updates["consecutive_failures"] = 0
			resolveLatestDownEvent(ctx, recordDB, m, now)
			_ = recordDB.WithContext(ctx).Create(&model.MonitorEvent{
				ServerID:    m.ID,
				MonitorName: m.Name,
				Status:      "up",
				ReasonCode:  fmt.Sprintf("%d", code),
				ReasonShort: shortReason,
				ReasonFull:  fullReason,
				StartedAt:   now,
			}).Error
			dispatchNotifications(ctx, db, m, "up", fmt.Sprintf("%d", code), shortReason, fullReason, now)
		} else if m.ConsecutiveFailures > 0 {
			updates["consecutive_failures"] = 0
		}
	} else {
		failures := m.ConsecutiveFailures + 1
		updates["consecutive_failures"] = failures
		if m.Status != "down" && failures >= 1 {
			updates["status"] = "down"
			_ = recordDB.WithContext(ctx).Create(&model.MonitorEvent{
				ServerID:    m.ID,
				MonitorName: m.Name,
				Status:      "down",
				ReasonCode:  fmt.Sprintf("%d", code),
				ReasonShort: shortReason,
				ReasonFull:  fullReason,
				StartedAt:   now,
			}).Error
			dispatchNotifications(ctx, db, m, "down", fmt.Sprintf("%d", code), shortReason, fullReason, now)
		}
	}

	_ = db.WithContext(ctx).Model(&model.Server{}).Where("id = ?", m.ID).Updates(updates).Error
	realtime.DefaultStatusHub.Broadcast(m.ID, status)
}

func dispatchNotifications(ctx context.Context, db *gorm.DB, m model.Server, status, code, shortReason, fullReason string, now time.Time) {
	var channels []notifModel.NotificationChannel
	if err := db.WithContext(ctx).Where("is_active = ?", true).Find(&channels).Error; err != nil {
		return
	}
	payload := notifier.EventPayload{
		MonitorName: m.Name,
		Target:      m.Target,
		Status:      status,
		ReasonCode:  code,
		ReasonShort: shortReason,
		ReasonFull:  fullReason,
		Timestamp:   now.Format(time.RFC3339),
	}
	for i := range channels {
		ch := channels[i]
		go func() {
			if err := notifier.Dispatch(context.Background(), ch.Type, ch.ConfigJSON, payload); err != nil {
				log.Printf("notify %s (%s) failed: %v", ch.Name, ch.Type, err)
			}
		}()
	}
}

func resolveLatestDownEvent(ctx context.Context, recordDB *gorm.DB, m model.Server, now time.Time) {
	var ev model.MonitorEvent
	if err := recordDB.WithContext(ctx).
		Where("server_id = ? AND status = ? AND resolved_at IS NULL", m.ID, "down").
		Order("started_at DESC").
		First(&ev).Error; err == nil {
		dur := int64(now.Sub(ev.StartedAt).Seconds())
		if dur < 0 {
			dur = 0
		}
		_ = recordDB.WithContext(ctx).Model(&ev).Updates(map[string]any{
			"resolved_at":      now,
			"duration_seconds": dur,
		}).Error
	}
}

func (e *Engine) runProbe(ctx context.Context, m model.Server) (bool, int, string, string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.Target, nil)
	if err != nil {
		return false, 0, "Invalid URL", "Invalid monitor URL configuration."
	}
	req.Header.Set("User-Agent", "Lifetime-Uptime-Monitor/1.0")
	resp, err := e.client.Do(req)
	if err != nil {
		return false, 0, "Connection Timeout", "Connection timed out or service unreachable."
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return false, resp.StatusCode, http.StatusText(resp.StatusCode), fmt.Sprintf("Unexpected HTTP status %d", resp.StatusCode)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return true, resp.StatusCode, "OK", "Standard response for successful HTTP requests."
}
