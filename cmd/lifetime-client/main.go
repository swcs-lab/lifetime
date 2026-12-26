// Package main is the lightweight client agent entrypoint (no embedded frontend, no SQLite).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fasthttp/websocket"

	"lifetime/server/version"
)

type clientTarget struct {
	ID      string `json:"id"`
	GroupID string `json:"group_id"`
	Name    string `json:"name"`
	Target  string `json:"target"`
}

type reportPayload struct {
	ServerID       string `json:"server_id"`
	OK             bool   `json:"ok"`
	StatusCode     int    `json:"status_code"`
	ResponseTimeMs int64  `json:"response_time_ms"`
	ReasonShort    string `json:"reason_short"`
	ReasonFull     string `json:"reason_full"`
}

type wsEnvelope struct {
	Type    string         `json:"type"`
	Targets []clientTarget `json:"targets,omitempty"`
	Report  *reportPayload `json:"report,omitempty"`
}

type targetStore struct {
	mu      sync.RWMutex
	targets []clientTarget
}

func (s *targetStore) Set(list []clientTarget) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.targets = list
}

func (s *targetStore) List() []clientTarget {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]clientTarget, len(s.targets))
	copy(out, s.targets)
	return out
}

type lastProbeState struct {
	hasSent    bool
	ok         bool
	lastSentAt time.Time
}

func main() {
	if len(os.Args) >= 2 && (os.Args[1] == "version" || os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println(version.AppVersion)
		return
	}

	serverFlag := flag.String("server", os.Getenv("LIFETIME_SERVER_URL"), "Main Lifetime server URL")
	keyFlag := flag.String("key", os.Getenv("LIFETIME_API_KEY"), "Lifetime API key")
	formatFlag := flag.String("format", os.Getenv("LIFETIME_CLIENT_FORMAT"), "Target format: group///url///name|||...")
	flag.Parse()

	serverURL := strings.TrimRight(strings.TrimSpace(*serverFlag), "/")
	apiKey := strings.TrimSpace(*keyFlag)
	formatStr := strings.TrimSpace(*formatFlag)

	if serverURL == "" || apiKey == "" {
		log.Fatal("both --server (LIFETIME_SERVER_URL) and --key (LIFETIME_API_KEY) are required")
	}

	log.Printf("Lifetime Client %s starting -> server: %s", version.AppVersion, serverURL)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	store := &targetStore{}
	reportCh := make(chan reportPayload, 128)
	probeClient := &http.Client{
		Timeout: 900 * time.Millisecond,
		Transport: &http.Transport{
			MaxIdleConns:        50,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     60 * time.Second,
		},
	}

	go runWebSocketLoop(ctx, serverURL, apiKey, formatStr, store, reportCh)
	runProbeLoop(ctx, probeClient, store, reportCh)
	log.Println("Lifetime Client stopped cleanly.")
}

func buildWSURL(serverURL, formatStr string) (string, error) {
	u, err := url.Parse(serverURL)
	if err != nil {
		return "", err
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		u.Scheme = "wss"
	case "http":
		u.Scheme = "ws"
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/api/v1/client/ws"
	if formatStr != "" {
		q := u.Query()
		q.Set("format", formatStr)
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

func runWebSocketLoop(
	ctx context.Context,
	serverURL, apiKey, formatStr string,
	store *targetStore,
	reportCh <-chan reportPayload,
) {
	wsURL, err := buildWSURL(serverURL, formatStr)
	if err != nil {
		log.Fatalf("invalid server URL: %v", err)
	}

	for {
		if ctx.Err() != nil {
			return
		}

		hdr := http.Header{}
		hdr.Set("Authorization", "Bearer "+apiKey)

		conn, resp, err := websocket.DefaultDialer.DialContext(ctx, wsURL, hdr)
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("WebSocket connect error: %v (retrying in 3s)", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
				continue
			}
		}

		log.Println("Connected to Lifetime server via WebSocket.")
		handleWebSocketConn(ctx, conn, store, reportCh)
		_ = conn.Close()

		if ctx.Err() != nil {
			return
		}
		log.Println("WebSocket disconnected; reconnecting in 3s...")
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

func handleWebSocketConn(
	ctx context.Context,
	conn *websocket.Conn,
	store *targetStore,
	reportCh <-chan reportPayload,
) {
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var msg wsEnvelope
			if err := json.Unmarshal(raw, &msg); err != nil {
				continue
			}
			if msg.Type == "targets" {
				store.Set(msg.Targets)
				log.Printf("Synced %d target(s) from server", len(msg.Targets))
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-readDone:
			return
		case rep := <-reportCh:
			payload, err := json.Marshal(wsEnvelope{
				Type:   "report",
				Report: &rep,
			})
			if err != nil {
				continue
			}
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		}
	}
}

func runProbeLoop(
	ctx context.Context,
	probeClient *http.Client,
	store *targetStore,
	reportCh chan<- reportPayload,
) {
	var stateMu sync.Mutex
	states := make(map[string]lastProbeState)

	probeAll := func() {
		targets := store.List()
		if len(targets) == 0 {
			return
		}

		var wg sync.WaitGroup
		for _, t := range targets {
			wg.Add(1)
			go func(target clientTarget) {
				defer wg.Done()
				ok, code, ms, shortR, fullR := probeHTTP(ctx, probeClient, target.Target)
				now := time.Now()

				stateMu.Lock()
				prev := states[target.ID]
				shouldSend := !prev.hasSent || prev.ok != ok || now.Sub(prev.lastSentAt) >= 10*time.Second
				if shouldSend {
					states[target.ID] = lastProbeState{
						hasSent:    true,
						ok:         ok,
						lastSentAt: now,
					}
				}
				stateMu.Unlock()

				if !shouldSend {
					return
				}

				if !prev.hasSent || prev.ok != ok {
					stateStr := "UP"
					if !ok {
						stateStr = "DOWN"
					}
					log.Printf("[%s] %s (%s) -> %s (%dms)", stateStr, target.Name, target.Target, shortR, ms)
				}

				rep := reportPayload{
					ServerID:       target.ID,
					OK:             ok,
					StatusCode:     code,
					ResponseTimeMs: ms,
					ReasonShort:    shortR,
					ReasonFull:     fullR,
				}
				select {
				case reportCh <- rep:
				default:
				}
			}(t)
		}
		wg.Wait()
	}

	probeAll()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			probeAll()
		}
	}
}

func probeHTTP(ctx context.Context, client *http.Client, targetURL string) (bool, int, int64, string, string) {
	reqCtx, cancel := context.WithTimeout(ctx, 900*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, targetURL, nil)
	if err != nil {
		return false, 0, 0, "Invalid Target URL", "Target URL could not be parsed."
	}
	req.Header.Set("User-Agent", "Lifetime-Client/1.0")

	start := time.Now()
	resp, err := client.Do(req)
	elapsed := time.Since(start).Milliseconds()

	if err != nil {
		return false, 0, 0, "Connection Timeout", "Connection timed out or local service unreachable."
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return true, resp.StatusCode, elapsed, "OK", fmt.Sprintf("HTTP %d OK in %dms.", resp.StatusCode, elapsed)
	}
	return false, resp.StatusCode, 0, fmt.Sprintf("HTTP %d", resp.StatusCode), fmt.Sprintf("Endpoint returned HTTP status %d.", resp.StatusCode)
}
