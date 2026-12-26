package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ServerGroup groups related servers/monitors together.
type ServerGroup struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Monitors  []Monitor `gorm:"foreignKey:GroupID" json:"monitors,omitempty"`
}

// Monitor represents a monitored endpoint or service.
type Monitor struct {
	ID                  uint       `gorm:"primaryKey" json:"id"`
	UUID                string     `gorm:"size:36;uniqueIndex" json:"uuid"`
	GroupID             uint       `gorm:"index;not null;default:0" json:"group_id"`
	Name                string     `gorm:"size:120;not null" json:"name"`
	Type                string     `gorm:"size:20;not null;default:http" json:"type"` // http, tcp, dns, ping, heartbeat
	Target              string     `gorm:"size:500;not null" json:"target"`
	IntervalSeconds     int        `gorm:"not null;default:60" json:"interval_seconds"`
	TimeoutMs           int        `gorm:"not null;default:10000" json:"timeout_ms"`
	Retries             int        `gorm:"not null;default:2" json:"retries"`
	ExpectedStatus      int        `gorm:"not null;default:200" json:"expected_status"`
	Keyword             string     `gorm:"size:255" json:"keyword,omitempty"`
	GroupName           string     `gorm:"size:100;default:Monitors" json:"group_name"`
	Status              string     `gorm:"size:20;not null;default:up" json:"status"` // up, down, paused
	ConsecutiveFailures int        `gorm:"not null;default:0" json:"consecutive_failures"`
	IsActive            bool       `gorm:"not null;default:true" json:"is_active"`
	LastCheckedAt       *time.Time `json:"last_checked_at,omitempty"`
	LastResponseTimeMs  int64      `gorm:"not null;default:0" json:"last_response_time_ms"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// BeforeCreate ensures every Monitor has a UUIDv7 public identifier.
func (m *Monitor) BeforeCreate(_ *gorm.DB) error {
	if m.UUID == "" {
		u, err := uuid.NewV7()
		if err != nil {
			return err
		}
		m.UUID = u.String()
	}
	return nil
}

// MonitorCheck stores individual probe execution results.
type MonitorCheck struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	MonitorID      uint      `gorm:"index:idx_monitor_checked,priority:1;not null" json:"monitor_id"`
	Status         string    `gorm:"size:10;not null" json:"status"` // up, down
	StatusCode     int       `gorm:"not null;default:0" json:"status_code"`
	ResponseTimeMs int64     `gorm:"not null;default:0" json:"response_time_ms"`
	ErrorMessage   string    `gorm:"size:255" json:"error_message,omitempty"`
	CheckedAt      time.Time `gorm:"index:idx_monitor_checked,priority:2;not null" json:"checked_at"`
}

// MonitorEvent stores state transition events (up / down / paused) for Recent Events and History.
type MonitorEvent struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	MonitorID       uint       `gorm:"index;not null" json:"monitor_id"`
	MonitorName     string     `gorm:"size:120" json:"monitor_name"`
	Status          string     `gorm:"size:20;not null" json:"status"` // up, down, paused
	ReasonCode      string     `gorm:"size:32" json:"reason_code"`
	ReasonShort     string     `gorm:"size:120" json:"reason_short"`
	ReasonFull      string     `gorm:"size:500" json:"reason_full"`
	DurationSeconds int64      `gorm:"not null;default:0" json:"duration_seconds"`
	StartedAt       time.Time  `gorm:"index;not null" json:"started_at"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
}

// Announcement stores manual or automated status update posts shown in Status Updates & History.
type Announcement struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:200;not null" json:"title"`
	Message   string    `gorm:"type:text;not null" json:"message"`
	Status    string    `gorm:"size:30;not null;default:resolved" json:"status"` // investigating, identified, monitoring, resolved
	CreatedAt time.Time `gorm:"index" json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DailyRatio represents one day's uptime bar in the 90-day strip or calendar view.
type DailyRatio struct {
	Date         string `json:"date"`
	Ratio        string `json:"ratio"`
	AvgLatencyMs int64  `json:"avg_latency_ms"`
	Label        string `json:"label"` // excellent, warning, danger, none
	Color        string `json:"color"` // green, orange, red, grey
}

// OverallUptime summarizes uptime percentages across standard windows.
type OverallUptime struct {
	Last24Hours string `json:"last_24_hours"`
	Last7Days   string `json:"last_7_days"`
	Last30Days  string `json:"last_30_days"`
	Last90Days  string `json:"last_90_days"`
}

// OverallLatency summarizes average response time (ms) across standard windows.
type OverallLatency struct {
	Last24HoursMs int64 `json:"last_24_hours_ms"`
	Last7DaysMs   int64 `json:"last_7_days_ms"`
	Last30DaysMs  int64 `json:"last_30_days_ms"`
	Last90DaysMs  int64 `json:"last_90_days_ms"`
}

// PublicMonitorSummary is one row on the `/` status page.
type PublicMonitorSummary struct {
	ID                 uint         `json:"id"`
	UUID               string       `json:"uuid"`
	GroupID            uint         `json:"group_id"`
	Name               string       `json:"name"`
	Type               string       `json:"type"`
	Status             string       `json:"status"`
	StatusClass        string       `json:"status_class"` // success, danger, paused
	Uptime90Days       string       `json:"uptime_90_days"`
	CheckIntervalLabel string       `json:"check_interval_label"`
	GroupName          string       `json:"group_name"`
	LastResponseTimeMs int64        `json:"last_response_time_ms"`
	DailyRatios        []DailyRatio `json:"daily_ratios"`
}

// LatestDowntime describes the most recent outage on the status banner.
type LatestDowntime struct {
	MonitorName string `json:"monitor_name"`
	RecordedAt  string `json:"recorded_at"`
	Duration    string `json:"duration"`
}

// PublicStatusOverview is the payload for `/` (GET /api/v1/public/monitors).
type PublicStatusOverview struct {
	Title          string                 `json:"title"`
	OverallStatus  string                 `json:"overall_status"` // operational, degraded, down, paused
	DownCount      int                    `json:"down_count"`
	UpCount        int                    `json:"up_count"`
	PausedCount    int                    `json:"paused_count"`
	TotalCount     int                    `json:"total_count"`
	LatestDowntime *LatestDowntime        `json:"latest_downtime,omitempty"`
	OverallUptime  OverallUptime          `json:"overall_uptime"`
	OverallLatency OverallLatency         `json:"overall_latency"`
	Monitors       []PublicMonitorSummary `json:"monitors"`
	Page           int                    `json:"page"`
	Limit          int                    `json:"limit"`
	TotalPages     int                    `json:"total_pages"`
	UpdatedAt      string                 `json:"updated_at"`
}

// ResponseTimePoint is a chart point on `/server/:id`.
type ResponseTimePoint struct {
	Timestamp string `json:"timestamp"`
	ValueMs   int64  `json:"value_ms"`
	Status    string `json:"status"`
}

// ResponseTimeSummary aggregates min/max/avg response times.
type ResponseTimeSummary struct {
	AvgMs  int64               `json:"avg_ms"`
	MaxMs  int64               `json:"max_ms"`
	MinMs  int64               `json:"min_ms"`
	Points []ResponseTimePoint `json:"points"`
}

// PublicEventItem is a row in the Recent Events table on `/:id` and `/history`.
type PublicEventItem struct {
	ID          uint   `json:"id"`
	MonitorID   uint   `json:"monitor_id"`
	MonitorName string `json:"monitor_name"`
	Class       string `json:"class"` // success, danger, paused
	Label       string `json:"label"` // up, down, paused
	Date        string `json:"date"`
	DateISO     string `json:"date_iso"`
	Duration    string `json:"duration"`
	ReasonCode  string `json:"reason_code"`
	ReasonShort string `json:"reason_short"`
	ReasonFull  string `json:"reason_full"`
}

// PublicMonitorDetail is the payload for `/:id` (GET /api/v1/public/monitors/:id).
type PublicMonitorDetail struct {
	Title          string               `json:"title"`
	Monitor        PublicMonitorSummary `json:"monitor"`
	OverallUptime  OverallUptime        `json:"overall_uptime"`
	ResponseTime   ResponseTimeSummary  `json:"response_time"`
	Events         []PublicEventItem    `json:"events"`
	HasMoreEvents  bool                 `json:"has_more_events"`
	LatestDowntime *LatestDowntime      `json:"latest_downtime,omitempty"`
	UpdatedAt      string               `json:"updated_at"`
}

// GroupRequest is the DTO for creating or updating a server group.
type GroupRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
}

// CreateMonitorRequest is the simplified DTO for creating or updating a server monitor.
type CreateMonitorRequest struct {
	GroupID uint   `json:"group_id" validate:"required,gt=0"`
	Name    string `json:"name" validate:"required,min=2,max=120"`
	Target  string `json:"target" validate:"required,url,max=500"`
}
