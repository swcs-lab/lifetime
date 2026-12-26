package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Group groups related servers together in the `groups` table.
type Group struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Monitors  []Server  `gorm:"foreignKey:GroupID" json:"monitors,omitempty"`
}

// TableName overrides the table name to `groups`.
func (Group) TableName() string {
	return "groups"
}

// BeforeCreate assigns a UUIDv7 primary key if unset.
func (g *Group) BeforeCreate(_ *gorm.DB) error {
	if g.ID == "" {
		u, err := uuid.NewV7()
		if err != nil {
			return err
		}
		g.ID = u.String()
	}
	return nil
}

// Server represents a monitored server in the `servers` table.
type Server struct {
	ID                  string     `gorm:"primaryKey;size:36" json:"id"`
	GroupID             string     `gorm:"index;size:36;not null" json:"group_id"`
	Name                string     `gorm:"size:120;not null" json:"name"`
	Target              string     `gorm:"size:500;not null" json:"target"`
	Source              string     `gorm:"size:20;not null;default:ping" json:"source"` // ping | client
	APIKeyID            string     `gorm:"index;size:36" json:"api_key_id,omitempty"`
	Status              string     `gorm:"size:20;not null;default:up" json:"status"` // up, down, paused
	ConsecutiveFailures int        `gorm:"not null;default:0" json:"consecutive_failures"`
	IsActive            bool       `gorm:"not null;default:true" json:"is_active"`
	LastCheckedAt       *time.Time `json:"last_checked_at,omitempty"`
	LastResponseTimeMs  int64      `gorm:"not null;default:0" json:"last_response_time_ms"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
	GroupName           string     `gorm:"-" json:"group_name"`
}

// TableName overrides the table name to `servers`.
func (Server) TableName() string {
	return "servers"
}

// BeforeCreate assigns a UUIDv7 primary key if unset.
func (m *Server) BeforeCreate(_ *gorm.DB) error {
	if m.ID == "" {
		u, err := uuid.NewV7()
		if err != nil {
			return err
		}
		m.ID = u.String()
	}
	return nil
}

// MonitorCheck stores individual probe execution results in `<YYYY>.db`.
type MonitorCheck struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	ServerID       string    `gorm:"column:server_id;index:idx_server_checked,priority:1;size:36;not null" json:"server_id"`
	Status         string    `gorm:"size:10;not null" json:"status"` // up, down
	StatusCode     int       `gorm:"not null;default:0" json:"status_code"`
	ResponseTimeMs int64     `gorm:"not null;default:0" json:"response_time_ms"`
	ErrorMessage   string    `gorm:"size:255" json:"error_message,omitempty"`
	CheckedAt      time.Time `gorm:"index:idx_server_checked,priority:2;not null" json:"checked_at"`
}

// MonitorEvent stores state transition events (up / down / paused) in `<YYYY>.db`.
type MonitorEvent struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	ServerID        string     `gorm:"column:server_id;index;size:36;not null" json:"server_id"`
	MonitorName     string     `gorm:"column:monitor_name;size:120" json:"monitor_name"`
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
	Label        string `json:"label"` // excellent, good, warning, degraded, danger, none
	Color        string `json:"color"` // green, lime, orange, deep-orange, red, grey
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
	ID                 string       `json:"id"`
	GroupID            string       `json:"group_id"`
	Name               string       `json:"name"`
	Source             string       `json:"source"`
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

// PublicEventItem is a row in the Recent Events table on `/server/:id` and `/history`.
type PublicEventItem struct {
	ID          uint   `json:"id"`
	MonitorID   string `json:"monitor_id"`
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

// PublicMonitorDetail is the payload for `/server/:id` (GET /api/v1/public/monitors/:id).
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
	GroupID string `json:"group_id" validate:"required,min=1,max=36"`
	Name    string `json:"name" validate:"required,min=2,max=120"`
	Target  string `json:"target" validate:"required,url,max=500"`
}

// IntegrationServerDTO represents one server inside /api/v1/integration/:year.
type IntegrationServerDTO struct {
	ID                  string       `json:"id"`
	Name                string       `json:"name"`
	Target              string       `json:"target"`
	Source              string       `json:"source"`
	Status              string       `json:"status"`
	StatusClass         string       `json:"status_class"`
	ConsecutiveFailures int          `json:"consecutive_failures"`
	IsActive            bool         `json:"is_active"`
	Uptime90Days        string       `json:"uptime_90_days"`
	CheckIntervalLabel  string       `json:"check_interval_label"`
	LastCheckedAt       *time.Time   `json:"last_checked_at,omitempty"`
	LastResponseTimeMs  int64        `json:"last_response_time_ms"`
	DailyRatios         []DailyRatio `json:"daily_ratios"`
}

// IntegrationGroupDTO groups servers for /api/v1/integration/:year.
type IntegrationGroupDTO struct {
	ID      string                 `json:"id"`
	Name    string                 `json:"name"`
	Servers []IntegrationServerDTO `json:"servers,omitempty"`
}

// IntegrationOverview is the response payload for GET /api/v1/integration/:year.
type IntegrationOverview struct {
	Year           int                   `json:"year"`
	OverallStatus  string                `json:"overall_status"`
	DownCount      int                   `json:"down_count"`
	UpCount        int                   `json:"up_count"`
	PausedCount    int                   `json:"paused_count"`
	TotalCount     int                   `json:"total_count"`
	LatestDowntime *LatestDowntime       `json:"latest_downtime,omitempty"`
	OverallUptime  OverallUptime         `json:"overall_uptime"`
	OverallLatency OverallLatency        `json:"overall_latency"`
	Groups         []IntegrationGroupDTO `json:"groups"`
	UpdatedAt      string                `json:"updated_at"`
}
