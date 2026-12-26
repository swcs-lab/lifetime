package monitor

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"lifetime/server/core/notifier"
	"lifetime/server/modules/monitors/model"
	notifModel "lifetime/server/modules/notifications/model"
)

// Engine runs concurrent uptime probes on a 10-second scheduling tick.
type Engine struct {
	db     *gorm.DB
	client *http.Client
	wg     sync.WaitGroup
}

// NewEngine creates a new monitor engine backed by SQLite with a pooled HTTP transport for concurrent probes.
func NewEngine(db *gorm.DB) *Engine {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}
	return &Engine{
		db: db,
		client: &http.Client{
			Timeout:   15 * time.Second,
			Transport: transport,
		},
	}
}

// Start launches the scheduler loop and hourly retention pruner until ctx is canceled.
func (e *Engine) Start(ctx context.Context) {
	e.wg.Add(2)
	go e.runScheduler(ctx)
	go e.runPruner(ctx)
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

func (e *Engine) runPruner(ctx context.Context) {
	defer e.wg.Done()

	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cutoff := time.Now().UTC().AddDate(0, 0, -90)
			if err := e.db.WithContext(ctx).Where("checked_at < ?", cutoff).Delete(&model.MonitorCheck{}).Error; err != nil {
				log.Printf("monitor pruner error: %v", err)
			}
		}
	}
}

func (e *Engine) checkDueMonitors(ctx context.Context) {
	var monitors []model.Monitor
	if err := e.db.WithContext(ctx).Where("is_active = ? AND status != ?", true, "paused").Find(&monitors).Error; err != nil {
		log.Printf("monitor scheduler query error: %v", err)
		return
	}

	now := time.Now().UTC()
	for i := range monitors {
		m := monitors[i]
		if m.Type == "heartbeat" {
			continue
		}
		interval := time.Duration(max(m.IntervalSeconds, 10)) * time.Second
		if m.LastCheckedAt != nil && now.Sub(*m.LastCheckedAt) < interval {
			continue
		}

		e.wg.Add(1)
		go func(target model.Monitor) {
			defer e.wg.Done()
			e.executeProbe(ctx, target)
		}(m)
	}
}

func (e *Engine) executeProbe(ctx context.Context, m model.Monitor) {
	timeout := time.Duration(max(m.TimeoutMs, 1000)) * time.Millisecond
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	ok, code, shortReason, fullReason := e.runProbe(probeCtx, m)
	elapsedMs := time.Since(start).Milliseconds()

	now := time.Now().UTC()
	status := "up"
	if !ok {
		status = "down"
		elapsedMs = 0
	}

	check := model.MonitorCheck{
		MonitorID:      m.ID,
		Status:         status,
		StatusCode:     code,
		ResponseTimeMs: elapsedMs,
		ErrorMessage:   shortReason,
		CheckedAt:      now,
	}
	_ = e.db.WithContext(ctx).Create(&check).Error

	updates := map[string]any{
		"last_checked_at":       now,
		"last_response_time_ms": elapsedMs,
	}

	if ok {
		if m.Status == "down" {
			updates["status"] = "up"
			updates["consecutive_failures"] = 0
			e.resolveLatestDownEvent(ctx, m, now)
			_ = e.db.WithContext(ctx).Create(&model.MonitorEvent{
				MonitorID:   m.ID,
				MonitorName: m.Name,
				Status:      "up",
				ReasonCode:  fmt.Sprintf("%d", code),
				ReasonShort: shortReason,
				ReasonFull:  fullReason,
				StartedAt:   now,
			}).Error
			e.dispatchNotifications(ctx, m, "up", fmt.Sprintf("%d", code), shortReason, fullReason, now)
		} else if m.ConsecutiveFailures > 0 {
			updates["consecutive_failures"] = 0
		}
	} else {
		failures := m.ConsecutiveFailures + 1
		updates["consecutive_failures"] = failures
		if m.Status != "down" && failures >= max(m.Retries, 1) {
			updates["status"] = "down"
			_ = e.db.WithContext(ctx).Create(&model.MonitorEvent{
				MonitorID:   m.ID,
				MonitorName: m.Name,
				Status:      "down",
				ReasonCode:  fmt.Sprintf("%d", code),
				ReasonShort: shortReason,
				ReasonFull:  fullReason,
				StartedAt:   now,
			}).Error
			e.dispatchNotifications(ctx, m, "down", fmt.Sprintf("%d", code), shortReason, fullReason, now)
		}
	}

	_ = e.db.WithContext(ctx).Model(&model.Monitor{}).Where("id = ?", m.ID).Updates(updates).Error
}

func (e *Engine) dispatchNotifications(ctx context.Context, m model.Monitor, status, code, shortReason, fullReason string, now time.Time) {
	var channels []notifModel.NotificationChannel
	if err := e.db.WithContext(ctx).Where("is_active = ?", true).Find(&channels).Error; err != nil {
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

func (e *Engine) resolveLatestDownEvent(ctx context.Context, m model.Monitor, now time.Time) {
	var ev model.MonitorEvent
	if err := e.db.WithContext(ctx).
		Where("monitor_id = ? AND status = ? AND resolved_at IS NULL", m.ID, "down").
		Order("started_at DESC").
		First(&ev).Error; err == nil {
		dur := int64(now.Sub(ev.StartedAt).Seconds())
		if dur < 0 {
			dur = 0
		}
		_ = e.db.WithContext(ctx).Model(&ev).Updates(map[string]any{
			"resolved_at":      now,
			"duration_seconds": dur,
		}).Error
	}
}

func (e *Engine) runProbe(ctx context.Context, m model.Monitor) (bool, int, string, string) {
	switch m.Type {
	case "tcp":
		var d net.Dialer
		conn, err := d.DialContext(ctx, "tcp", m.Target)
		if err != nil {
			return false, 333333, "Connection Failed", err.Error()
		}
		_ = conn.Close()
		return true, 200, "OK", "TCP connection established."

	case "dns":
		addrs, err := net.DefaultResolver.LookupHost(ctx, m.Target)
		if err != nil || len(addrs) == 0 {
			msg := "DNS lookup failed"
			if err != nil {
				msg = err.Error()
			}
			return false, 53, "DNS Error", msg
		}
		return true, 200, "OK", fmt.Sprintf("Resolved %d record(s).", len(addrs))

	case "ping":
		host := m.Target
		if !strings.Contains(host, ":") {
			host += ":80"
		}
		var d net.Dialer
		conn, err := d.DialContext(ctx, "tcp", host)
		if err != nil {
			return false, 333333, "Ping Timeout", err.Error()
		}
		_ = conn.Close()
		return true, 200, "OK", "Host reachable."

	default: // http
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.Target, nil)
		if err != nil {
			return false, 0, "Invalid URL", err.Error()
		}
		req.Header.Set("User-Agent", "Lifetime-Uptime-Monitor/1.0")
		resp, err := e.client.Do(req)
		if err != nil {
			return false, 333333, "Connection Timeout", err.Error()
		}
		defer func() { _ = resp.Body.Close() }()

		expected := m.ExpectedStatus
		if expected == 0 {
			expected = 200
		}
		if resp.StatusCode != expected && (resp.StatusCode < 200 || resp.StatusCode >= 400) {
			return false, resp.StatusCode, http.StatusText(resp.StatusCode), fmt.Sprintf("Unexpected HTTP status %d", resp.StatusCode)
		}

		if m.Keyword != "" {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
			if !strings.Contains(string(body), m.Keyword) {
				return false, resp.StatusCode, "Keyword Missing", fmt.Sprintf("Expected keyword %q not found in response", m.Keyword)
			}
		}
		return true, resp.StatusCode, "OK", "Standard response for successful HTTP requests."
	}
}
