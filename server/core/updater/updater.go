// Package updater polls GitHub releases in the background and performs atomic self-updates.
package updater

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	repoSlug       = "swcs-lab/lifetime"
	latestAPIURL   = "https://api.github.com/repos/" + repoSlug + "/releases/latest"
	pollInterval   = 30 * time.Second
	requestTimeout = 20 * time.Second
)

// StatusResponse represents the cached version state read by the frontend.
type StatusResponse struct {
	CurrentVersion string     `json:"current_version"`
	LatestVersion  string     `json:"latest_version"`
	HasUpdate      bool       `json:"has_update"`
	ReleaseURL     string     `json:"release_url"`
	Updating       bool       `json:"updating"`
	LastCheckedAt  *time.Time `json:"last_checked_at,omitempty"`
	LastError      string     `json:"last_error,omitempty"`
}

// Manager holds the cached GitHub release status and coordinates self-updates.
type Manager struct {
	mu             sync.RWMutex
	currentVersion string
	latestVersion  string
	releaseURL     string
	etag           string
	lastCheckedAt  *time.Time
	updating       bool
	lastError      string
	httpClient     *http.Client
}

// New creates a new updater Manager for the given running application version.
func New(currentVersion string) *Manager {
	return &Manager{
		currentVersion: strings.TrimSpace(currentVersion),
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
	}
}

// Start launches the background goroutine that periodically fetches the latest GitHub release.
func (m *Manager) Start(ctx context.Context) {
	go func() {
		m.checkOnce(ctx)
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.checkOnce(ctx)
			}
		}
	}()
}

// Status returns a thread-safe snapshot of the cached version status.
func (m *Manager) Status() StatusResponse {
	m.mu.RLock()
	defer m.mu.RUnlock()

	hasUpdate := m.latestVersion != "" && m.latestVersion != m.currentVersion
	return StatusResponse{
		CurrentVersion: m.currentVersion,
		LatestVersion:  m.latestVersion,
		HasUpdate:      hasUpdate,
		ReleaseURL:     m.releaseURL,
		Updating:       m.updating,
		LastCheckedAt:  m.lastCheckedAt,
		LastError:      m.lastError,
	}
}

type githubRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
}

func (m *Manager) checkOnce(ctx context.Context) {
	reqCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, latestAPIURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "lifetime-updater")

	m.mu.RLock()
	etag := m.etag
	m.mu.RUnlock()
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}

	resp, err := m.httpClient.Do(req)
	if err != nil {
		log.Printf("updater: failed to check GitHub release: %v", err)
		return
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotModified {
		now := time.Now().UTC()
		m.mu.Lock()
		m.lastCheckedAt = &now
		m.mu.Unlock()
		return
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("updater: GitHub release check returned HTTP %d", resp.StatusCode)
		return
	}

	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		log.Printf("updater: failed to decode GitHub release response: %v", err)
		return
	}

	tag := strings.TrimSpace(rel.TagName)
	if tag == "" {
		return
	}
	now := time.Now().UTC()
	newETag := strings.TrimSpace(resp.Header.Get("ETag"))

	m.mu.Lock()
	m.latestVersion = tag
	m.releaseURL = strings.TrimSpace(rel.HTMLURL)
	if newETag != "" {
		m.etag = newETag
	}
	m.lastCheckedAt = &now
	m.mu.Unlock()
}

// TriggerUpdate downloads the latest release binary, verifies its checksum if available,
// replaces the running executable atomically, and invokes onRestart.
func (m *Manager) TriggerUpdate(onRestart func()) (string, error) {
	m.mu.Lock()
	if m.updating {
		m.mu.Unlock()
		return "", errors.New("an update is already in progress")
	}
	target := m.latestVersion
	if target == "" || target == m.currentVersion {
		m.mu.Unlock()
		return "", errors.New("no newer version is available")
	}
	m.updating = true
	m.lastError = ""
	m.mu.Unlock()

	go func() {
		if err := m.performUpdate(target); err != nil {
			log.Printf("updater: self-update to %s failed: %v", target, err)
			m.mu.Lock()
			m.updating = false
			m.lastError = err.Error()
			m.mu.Unlock()
			return
		}
		log.Printf("updater: successfully installed %s; restarting service...", target)
		time.Sleep(350 * time.Millisecond)
		if onRestart != nil {
			onRestart()
		}
	}()

	return target, nil
}

func (m *Manager) performUpdate(targetVersion string) error {
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable: %w", err)
	}
	execPath, err = filepath.EvalSymlinks(execPath)
	if err != nil {
		return fmt.Errorf("resolve executable symlink: %w", err)
	}

	assetName := fmt.Sprintf("lifetime-%s-%s", runtime.GOOS, runtime.GOARCH)
	baseURL := fmt.Sprintf("https://github.com/%s/releases/download/%s", repoSlug, targetVersion)
	binURL := baseURL + "/" + assetName
	sumsURL := baseURL + "/SHA256SUMS"

	dlClient := &http.Client{Timeout: 5 * time.Minute}
	expectedHash, _ := m.fetchExpectedSHA256(dlClient, sumsURL, assetName)

	tmpFile, err := os.CreateTemp(filepath.Dir(execPath), ".lifetime-update-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		_ = tmpFile.Close()
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	req, err := http.NewRequest(http.MethodGet, binURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "lifetime-updater")

	resp, err := dlClient.Do(req)
	if err != nil {
		return fmt.Errorf("download binary: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download binary returned HTTP %d", resp.StatusCode)
	}

	hasher := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmpFile, hasher), resp.Body); err != nil {
		return fmt.Errorf("write binary: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp binary: %w", err)
	}

	if expectedHash != "" {
		actualHash := hex.EncodeToString(hasher.Sum(nil))
		if !strings.EqualFold(actualHash, expectedHash) {
			return fmt.Errorf("checksum mismatch: expected %s, got %s", expectedHash, actualHash)
		}
	}

	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return fmt.Errorf("chmod temp binary: %w", err)
	}
	if err := os.Rename(tmpPath, execPath); err != nil {
		return fmt.Errorf("replace binary: %w", err)
	}
	cleanupTmp = false
	return nil
}

func (m *Manager) fetchExpectedSHA256(client *http.Client, sumsURL, assetName string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, sumsURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "lifetime-updater")

	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			_ = resp.Body.Close()
		}
		return "", errors.New("checksums unavailable")
	}
	defer func() { _ = resp.Body.Close() }()

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && strings.TrimPrefix(fields[1], "*") == assetName {
			return fields[0], nil
		}
	}
	return "", nil
}
