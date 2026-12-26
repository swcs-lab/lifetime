// Package main is the lightweight client agent entrypoint (no embedded frontend, no SQLite).
package main

import (
	"bufio"
	"bytes"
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
	probeClient := &http.Client{
		Timeout: 8 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        50,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     60 * time.Second,
		},
	}

	go runSSELoop(ctx, serverURL, apiKey, formatStr, store)
	runProbeLoop(ctx, serverURL, apiKey, probeClient, store)
	log.Println("Lifetime Client stopped cleanly.")
}

func runSSELoop(ctx context.Context, serverURL, apiKey, formatStr string, store *targetStore) {
	streamClient := &http.Client{Timeout: 0}
	streamURL := serverURL + "/api/v1/client/stream"
	if formatStr != "" {
		streamURL += "?format=" + url.QueryEscape(formatStr)
	}

	for {
		if ctx.Err() != nil {
			return
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, streamURL, nil)
		if err != nil {
			log.Printf("SSE request error: %v", err)
			return
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Accept", "text/event-stream")

		resp, err := streamClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("SSE connect error: %v (retrying in 5s)", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
				continue
			}
		}

		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			log.Printf("SSE unexpected status %d (retrying in 10s)", resp.StatusCode)
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Second):
				continue
			}
		}

		log.Println("Connected to Lifetime server via SSE.")
		readSSEStream(resp.Body, store)
		_ = resp.Body.Close()

		if ctx.Err() != nil {
			return
		}
		log.Println("SSE stream closed; reconnecting in 3s...")
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

func readSSEStream(r io.Reader, store *targetStore) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var eventName string
	var dataBuf strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if eventName == "targets" && dataBuf.Len() > 0 {
				var list []clientTarget
				if err := json.Unmarshal([]byte(dataBuf.String()), &list); err == nil {
					store.Set(list)
					log.Printf("Synced %d client target(s) via SSE.", len(list))
				}
			}
			eventName = ""
			dataBuf.Reset()
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "event:") {
			eventName = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			if dataBuf.Len() > 0 {
				dataBuf.WriteByte('\n')
			}
			dataBuf.WriteString(strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
}

func runProbeLoop(ctx context.Context, serverURL, apiKey string, client *http.Client, store *targetStore) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			targets := store.List()
			if len(targets) == 0 {
				continue
			}
			var wg sync.WaitGroup
			for i := range targets {
				t := targets[i]
				wg.Add(1)
				go func(target clientTarget) {
					defer wg.Done()
					probeAndReport(ctx, serverURL, apiKey, client, target)
				}(t)
			}
			wg.Wait()
		}
	}
}

func probeAndReport(ctx context.Context, serverURL, apiKey string, client *http.Client, t clientTarget) {
	probeCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	start := time.Now()
	req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, t.Target, nil)
	report := reportPayload{ServerID: t.ID}

	if err != nil {
		report.OK = false
		report.ReasonShort = "Invalid URL"
		report.ReasonFull = "Invalid client target URL."
	} else {
		req.Header.Set("User-Agent", "Lifetime-Client/1.0")
		resp, err := client.Do(req)
		elapsed := time.Since(start).Milliseconds()
		if err != nil {
			report.OK = false
			report.ResponseTimeMs = 0
			report.ReasonShort = "Connection Timeout"
			report.ReasonFull = "Connection timed out or service unreachable."
		} else {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			report.StatusCode = resp.StatusCode
			if resp.StatusCode >= 200 && resp.StatusCode < 400 {
				report.OK = true
				report.ResponseTimeMs = elapsed
				report.ReasonShort = "OK"
				report.ReasonFull = "Client local probe succeeded."
			} else {
				report.OK = false
				report.ResponseTimeMs = 0
				report.ReasonShort = http.StatusText(resp.StatusCode)
				report.ReasonFull = fmt.Sprintf("Unexpected HTTP status %d", resp.StatusCode)
			}
		}
	}

	body, err := json.Marshal(report)
	if err != nil {
		return
	}
	repReq, err := http.NewRequestWithContext(ctx, http.MethodPost, serverURL+"/api/v1/client/report", bytes.NewReader(body))
	if err != nil {
		return
	}
	repReq.Header.Set("Authorization", "Bearer "+apiKey)
	repReq.Header.Set("Content-Type", "application/json")
	repResp, err := client.Do(repReq)
	if err == nil {
		_, _ = io.Copy(io.Discard, repResp.Body)
		_ = repResp.Body.Close()
	}
}
