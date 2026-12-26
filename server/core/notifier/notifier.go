package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// EventPayload carries incident or recovery details sent to notification channels.
type EventPayload struct {
	MonitorName string `json:"monitor_name"`
	Target      string `json:"target"`
	Status      string `json:"status"` // up or down
	ReasonCode  string `json:"reason_code"`
	ReasonShort string `json:"reason_short"`
	ReasonFull  string `json:"reason_full"`
	Timestamp   string `json:"timestamp"`
}

var httpClient = &http.Client{Timeout: 10 * time.Second}

// Dispatch sends an alert payload to Discord, Telegram, or a custom Webhook.
func Dispatch(ctx context.Context, channelType, configJSON string, ev EventPayload) error {
	var cfg map[string]string
	if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
		return fmt.Errorf("invalid channel config: %w", err)
	}

	switch channelType {
	case "discord":
		return sendDiscord(ctx, cfg["webhook_url"], ev)
	case "telegram":
		return sendTelegram(ctx, cfg["bot_token"], cfg["chat_id"], ev)
	case "webhook":
		return sendWebhook(ctx, cfg["url"], cfg["secret"], ev)
	default:
		return fmt.Errorf("unsupported notification type: %s", channelType)
	}
}

func sendDiscord(ctx context.Context, webhookURL string, ev EventPayload) error {
	if webhookURL == "" {
		return fmt.Errorf("discord webhook_url is required")
	}
	color := 3921521 // #3bd671
	title := fmt.Sprintf("[UP] %s is back online", ev.MonitorName)
	if ev.Status == "down" {
		color = 14633034 // #df484a
		title = fmt.Sprintf("[DOWN] %s is unreachable", ev.MonitorName)
	}

	body := map[string]any{
		"embeds": []map[string]any{
			{
				"title":       title,
				"description": fmt.Sprintf("**Target:** %s\n**Reason:** %s (%s)\n**Time:** %s", ev.Target, ev.ReasonShort, ev.ReasonCode, ev.Timestamp),
				"color":       color,
			},
		},
	}
	return postJSON(ctx, webhookURL, "", body)
}

func sendTelegram(ctx context.Context, botToken, chatID string, ev EventPayload) error {
	if botToken == "" || chatID == "" {
		return fmt.Errorf("telegram bot_token and chat_id are required")
	}
	badge := "UP"
	if ev.Status == "down" {
		badge = "DOWN"
	}
	text := fmt.Sprintf("[%s] %s\nTarget: %s\nReason: %s (%s)\nTime: %s",
		badge, ev.MonitorName, ev.Target, ev.ReasonShort, ev.ReasonCode, ev.Timestamp)

	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	return postJSON(ctx, endpoint, "", map[string]any{
		"chat_id": chatID,
		"text":    text,
	})
}

func sendWebhook(ctx context.Context, url, secret string, ev EventPayload) error {
	if url == "" {
		return fmt.Errorf("webhook url is required")
	}
	return postJSON(ctx, url, secret, map[string]any{
		"event":        "monitor_status_changed",
		"monitor_name": ev.MonitorName,
		"target":       ev.Target,
		"status":       ev.Status,
		"reason_code":  ev.ReasonCode,
		"reason_short": ev.ReasonShort,
		"reason_full":  ev.ReasonFull,
		"timestamp":    ev.Timestamp,
	})
}

func postJSON(ctx context.Context, url, secret string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Lifetime-Notifier/1.0")
	if secret != "" {
		req.Header.Set("X-Lifetime-Secret", secret)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("remote returned status %d", resp.StatusCode)
	}
	return nil
}
