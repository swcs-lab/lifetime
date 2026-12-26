package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"

	"lifetime/server/core/archive"
	"lifetime/server/modules/monitors/model"
)

// Service handles monitor CRUD (database.db) and year-partitioned record aggregations (<year>.db).
type Service struct {
	db      *gorm.DB
	records *archive.RecordStore
}

// New creates a new monitor service backed by master DB and yearly RecordStore.
func New(db *gorm.DB, records *archive.RecordStore) *Service {
	return &Service{db: db, records: records}
}

// GetAvailableYears returns the current year and all available <year>.db archive years.
func (s *Service) GetAvailableYears() (int, []int) {
	return time.Now().UTC().Year(), s.records.ListAvailableYears()
}

func (s *Service) resolveRecordDB(year int) (*gorm.DB, int, error) {
	current := time.Now().UTC().Year()
	if year <= 0 {
		year = current
	}
	if !s.records.YearExists(year) {
		return nil, year, fmt.Errorf("no records for year %d", year)
	}
	recDB, err := s.records.ForYear(year)
	return recDB, year, err
}

func referenceTimeForYear(year int) time.Time {
	now := time.Now().UTC()
	if year == now.Year() {
		return now
	}
	return time.Date(year, time.December, 31, 23, 59, 59, 0, time.UTC)
}

// GetPublicMonitorList returns the `/` status overview for the requested year.
func (s *Service) GetPublicMonitorList(ctx context.Context, year, page, limit int) (*model.PublicStatusOverview, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	recDB, resolvedYear, err := s.resolveRecordDB(year)
	if err != nil {
		return nil, err
	}

	var allMonitors []model.Server
	if err := s.db.WithContext(ctx).Order("id ASC").Find(&allMonitors).Error; err != nil {
		return nil, err
	}

	upCount, downCount, pausedCount := 0, 0, 0
	for i := range allMonitors {
		switch allMonitors[i].Status {
		case "down":
			downCount++
		case "paused":
			pausedCount++
		default:
			upCount++
		}
	}

	overallStatus := "operational"
	if downCount > 0 && upCount > 0 {
		overallStatus = "degraded"
	} else if downCount > 0 && upCount == 0 {
		overallStatus = "down"
	} else if len(allMonitors) > 0 && pausedCount == len(allMonitors) {
		overallStatus = "paused"
	}

	totalCount := len(allMonitors)
	totalPages := max(1, int(math.Ceil(float64(totalCount)/float64(limit))))
	startIdx := min((page-1)*limit, totalCount)
	endIdx := min(startIdx+limit, totalCount)
	paged := allMonitors[startIdx:endIdx]

	refNow := referenceTimeForYear(resolvedYear)
	groupNames := s.groupNameMap(ctx)
	summaries := make([]model.PublicMonitorSummary, 0, len(paged))
	for i := range paged {
		paged[i].GroupName = groupNames[paged[i].GroupID]
		summaries = append(summaries, s.buildMonitorSummary(ctx, recDB, paged[i], refNow, 90))
	}

	return &model.PublicStatusOverview{
		Title:          s.getSiteTitle(ctx),
		OverallStatus:  overallStatus,
		DownCount:      downCount,
		UpCount:        upCount,
		PausedCount:    pausedCount,
		TotalCount:     totalCount,
		LatestDowntime: s.findLatestDowntime(ctx, recDB, ""),
		OverallUptime:  s.computeOverallUptime(ctx, recDB, "", refNow),
		OverallLatency: s.computeOverallLatency(ctx, recDB, "", refNow),
		Monitors:       summaries,
		Page:           page,
		Limit:          limit,
		TotalPages:     totalPages,
		UpdatedAt:      time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (s *Service) groupNameMap(ctx context.Context) map[string]string {
	var groups []model.Group
	_ = s.db.WithContext(ctx).Select("id", "name").Find(&groups).Error
	out := make(map[string]string, len(groups))
	for i := range groups {
		out[groups[i].ID] = groups[i].Name
	}
	return out
}

// IntegrationOverview returns grouped servers with full 90-day uptime and daily ratios for the given year.
func (s *Service) IntegrationOverview(ctx context.Context, year int) (*model.IntegrationOverview, error) {
	recDB, resolvedYear, err := s.resolveRecordDB(year)
	if err != nil {
		return nil, err
	}

	var groups []model.Group
	if err := s.db.WithContext(ctx).Preload("Monitors", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("created_at ASC")
	}).Order("created_at ASC").Find(&groups).Error; err != nil {
		return nil, err
	}

	refNow := referenceTimeForYear(resolvedYear)
	upCount, downCount, pausedCount, totalCount := 0, 0, 0, 0
	dtoGroups := make([]model.IntegrationGroupDTO, 0, len(groups))

	for i := range groups {
		gDTO := model.IntegrationGroupDTO{
			ID:   groups[i].ID,
			Name: groups[i].Name,
		}
		if len(groups[i].Monitors) > 0 {
			gDTO.Servers = make([]model.IntegrationServerDTO, 0, len(groups[i].Monitors))
			for j := range groups[i].Monitors {
				m := groups[i].Monitors[j]
				m.GroupName = groups[i].Name
				totalCount++
				switch m.Status {
				case "down":
					downCount++
				case "paused":
					pausedCount++
				default:
					upCount++
				}
				summary := s.buildMonitorSummary(ctx, recDB, m, refNow, 90)
				gDTO.Servers = append(gDTO.Servers, model.IntegrationServerDTO{
					ID:                  m.ID,
					Name:                m.Name,
					Target:              m.Target,
					Source:              m.Source,
					Status:              m.Status,
					StatusClass:         summary.StatusClass,
					ConsecutiveFailures: m.ConsecutiveFailures,
					IsActive:            m.IsActive,
					Uptime90Days:        summary.Uptime90Days,
					CheckIntervalLabel:  summary.CheckIntervalLabel,
					LastCheckedAt:       m.LastCheckedAt,
					LastResponseTimeMs:  m.LastResponseTimeMs,
					DailyRatios:         summary.DailyRatios,
				})
			}
		}
		dtoGroups = append(dtoGroups, gDTO)
	}

	overallStatus := "operational"
	if downCount > 0 && upCount > 0 {
		overallStatus = "degraded"
	} else if downCount > 0 && upCount == 0 {
		overallStatus = "down"
	} else if totalCount > 0 && pausedCount == totalCount {
		overallStatus = "paused"
	}

	return &model.IntegrationOverview{
		Year:           resolvedYear,
		OverallStatus:  overallStatus,
		DownCount:      downCount,
		UpCount:        upCount,
		PausedCount:    pausedCount,
		TotalCount:     totalCount,
		LatestDowntime: s.findLatestDowntime(ctx, recDB, ""),
		OverallUptime:  s.computeOverallUptime(ctx, recDB, "", refNow),
		OverallLatency: s.computeOverallLatency(ctx, recDB, "", refNow),
		Groups:         dtoGroups,
		UpdatedAt:      time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (s *Service) findMonitorByIdentifier(ctx context.Context, identifier string) (model.Server, error) {
	var m model.Server
	trimmed := strings.TrimSpace(identifier)
	if trimmed == "" {
		return m, gorm.ErrRecordNotFound
	}
	err := s.db.WithContext(ctx).Where("id = ?", trimmed).First(&m).Error
	return m, err
}

// GetPublicMonitorDetail returns `/server/:id` data for the requested year.
func (s *Service) GetPublicMonitorDetail(ctx context.Context, year int, identifier string, eventPage, eventLimit int) (*model.PublicMonitorDetail, error) {
	m, err := s.findMonitorByIdentifier(ctx, identifier)
	if err != nil {
		return nil, err
	}

	recDB, resolvedYear, err := s.resolveRecordDB(year)
	if err != nil {
		return nil, err
	}

	if eventPage < 1 {
		eventPage = 1
	}
	if eventLimit < 1 || eventLimit > 50 {
		eventLimit = 10
	}

	refNow := referenceTimeForYear(resolvedYear)
	groupNames := s.groupNameMap(ctx)
	m.GroupName = groupNames[m.GroupID]
	summary := s.buildMonitorSummary(ctx, recDB, m, refNow, 90)
	rtSummary := s.buildResponseTimeSummary(ctx, recDB, m.ID, refNow)

	var events []model.MonitorEvent
	offset := (eventPage - 1) * eventLimit
	if err := recDB.WithContext(ctx).
		Where("server_id = ?", m.ID).
		Order("started_at DESC").
		Offset(offset).
		Limit(eventLimit + 1).
		Find(&events).Error; err != nil {
		return nil, err
	}

	hasMore := len(events) > eventLimit
	if hasMore {
		events = events[:eventLimit]
	}

	items := make([]model.PublicEventItem, 0, len(events))
	for i := range events {
		items = append(items, toPublicEventItem(events[i]))
	}

	return &model.PublicMonitorDetail{
		Title:          s.getSiteTitle(ctx),
		Monitor:        summary,
		OverallUptime:  s.computeOverallUptime(ctx, recDB, m.ID, refNow),
		ResponseTime:   rtSummary,
		Events:         items,
		HasMoreEvents:  hasMore,
		LatestDowntime: s.findLatestDowntime(ctx, recDB, m.ID),
		UpdatedAt:      time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// GetPublicMonitorCalendar returns daily ratios across the requested number of days for the selected year.
func (s *Service) GetPublicMonitorCalendar(ctx context.Context, year int, identifier string, days int) (map[string]any, error) {
	if days <= 0 || days > 366 {
		days = 365
	}

	m, err := s.findMonitorByIdentifier(ctx, identifier)
	if err != nil {
		return nil, err
	}

	recDB, resolvedYear, err := s.resolveRecordDB(year)
	if err != nil {
		return nil, err
	}

	var all []model.Server
	_ = s.db.WithContext(ctx).Select("id", "name", "status").Order("created_at ASC").Find(&all).Error

	refNow := referenceTimeForYear(resolvedYear)
	ratios := s.computeDailyRatios(ctx, recDB, m.ID, refNow, days)

	return map[string]any{
		"year": resolvedYear,
		"monitor": map[string]any{
			"id":     m.ID,
			"name":   m.Name,
			"status": m.Status,
		},
		"monitors":     all,
		"daily_ratios": ratios,
	}, nil
}

// GetPublicEventFeed returns announcements (database.db) and incident events (<year>.db) within [from, to].
func (s *Service) GetPublicEventFeed(ctx context.Context, year int, from, to time.Time) (map[string]any, error) {
	recDB, resolvedYear, err := s.resolveRecordDB(year)
	if err != nil {
		return nil, err
	}

	var announcements []model.Announcement
	if err := s.db.WithContext(ctx).
		Where("created_at BETWEEN ? AND ?", from, to).
		Order("created_at DESC").
		Find(&announcements).Error; err != nil {
		return nil, err
	}

	var events []model.MonitorEvent
	if err := recDB.WithContext(ctx).
		Where("started_at BETWEEN ? AND ?", from, to).
		Order("started_at DESC").
		Limit(100).
		Find(&events).Error; err != nil {
		return nil, err
	}

	items := make([]model.PublicEventItem, 0, len(events))
	for i := range events {
		items = append(items, toPublicEventItem(events[i]))
	}

	return map[string]any{
		"year":          resolvedYear,
		"announcements": announcements,
		"events":        items,
		"meta": map[string]any{
			"count": len(announcements) + len(items),
			"date_range": map[string]string{
				"from": from.Format(time.RFC3339),
				"to":   to.Format(time.RFC3339),
			},
		},
	}, nil
}

// CreateMonitor creates a new ping server under the given Group.
func (s *Service) CreateMonitor(ctx context.Context, req model.CreateMonitorRequest) (*model.Server, error) {
	var grp model.Group
	if err := s.db.WithContext(ctx).Where("id = ?", req.GroupID).First(&grp).Error; err != nil {
		return nil, fmt.Errorf("group not found")
	}

	m := &model.Server{
		GroupID:   grp.ID,
		Name:      req.Name,
		Target:    req.Target,
		Source:    "ping",
		Status:    "up",
		IsActive:  true,
		GroupName: grp.Name,
	}
	if err := s.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, err
	}
	return m, nil
}

// ListGroups returns all groups with their servers preloaded.
func (s *Service) ListGroups(ctx context.Context) ([]model.Group, error) {
	var groups []model.Group
	if err := s.db.WithContext(ctx).Preload("Monitors", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at ASC")
	}).Order("created_at ASC").Find(&groups).Error; err != nil {
		return nil, err
	}
	for i := range groups {
		for j := range groups[i].Monitors {
			groups[i].Monitors[j].GroupName = groups[i].Name
		}
	}
	return groups, nil
}

// CreateGroup creates a new server group.
func (s *Service) CreateGroup(ctx context.Context, name string) (*model.Group, error) {
	grp := &model.Group{Name: name}
	if err := s.db.WithContext(ctx).Create(grp).Error; err != nil {
		return nil, err
	}
	return grp, nil
}

// UpdateGroup renames a server group.
func (s *Service) UpdateGroup(ctx context.Context, id string, name string) (*model.Group, error) {
	var grp model.Group
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&grp).Error; err != nil {
		return nil, err
	}
	grp.Name = name
	if err := s.db.WithContext(ctx).Save(&grp).Error; err != nil {
		return nil, err
	}
	return &grp, nil
}

// DeleteGroup removes a server group and all servers/checks/events inside it.
func (s *Service) DeleteGroup(ctx context.Context, id string) error {
	var monitors []model.Server
	_ = s.db.WithContext(ctx).Where("group_id = ?", id).Find(&monitors).Error
	for i := range monitors {
		_ = s.DeleteMonitor(ctx, monitors[i].ID)
	}
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Group{}).Error
}

// ListMonitors returns all servers for the admin `/app/servers` table.
func (s *Service) ListMonitors(ctx context.Context) ([]model.Server, error) {
	var list []model.Server
	if err := s.db.WithContext(ctx).Order("group_id ASC, created_at ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	groupNames := s.groupNameMap(ctx)
	for i := range list {
		list[i].GroupName = groupNames[list[i].GroupID]
	}
	return list, nil
}

// UpdateMonitor updates an existing server configuration.
func (s *Service) UpdateMonitor(ctx context.Context, id string, req model.CreateMonitorRequest) (*model.Server, error) {
	var m model.Server
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	var grp model.Group
	if err := s.db.WithContext(ctx).Where("id = ?", req.GroupID).First(&grp).Error; err != nil {
		return nil, fmt.Errorf("group not found")
	}
	m.GroupID = grp.ID
	m.Name = req.Name
	m.Target = req.Target
	if err := s.db.WithContext(ctx).Save(&m).Error; err != nil {
		return nil, err
	}
	m.GroupName = grp.Name
	return &m, nil
}

// TogglePause pauses or resumes a server.
func (s *Service) TogglePause(ctx context.Context, id string) (*model.Server, error) {
	var m model.Server
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	if m.Status == "paused" {
		m.Status = "up"
		m.IsActive = true
	} else {
		m.Status = "paused"
		m.IsActive = false
	}
	if err := s.db.WithContext(ctx).Save(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// DeleteMonitor removes a server and its checks/events across all yearly record DBs.
func (s *Service) DeleteMonitor(ctx context.Context, id string) error {
	for _, y := range s.records.ListAvailableYears() {
		if recDB, err := s.records.ForYear(y); err == nil {
			_ = recDB.WithContext(ctx).Where("server_id = ?", id).Delete(&model.MonitorCheck{}).Error
			_ = recDB.WithContext(ctx).Where("server_id = ?", id).Delete(&model.MonitorEvent{}).Error
		}
	}
	return s.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Server{}).Error
}

func (s *Service) getSiteTitle(ctx context.Context) string {
	var title string
	_ = s.db.WithContext(ctx).Table("settings").Select("value").Where("key = ?", "site_title").Scan(&title).Error
	if title == "" {
		return "Lifetime"
	}
	return title
}

func (s *Service) buildMonitorSummary(ctx context.Context, recDB *gorm.DB, m model.Server, now time.Time, days int) model.PublicMonitorSummary {
	ratios := s.computeDailyRatios(ctx, recDB, m.ID, now, days)
	uptime := s.computeUptimeWindow(ctx, recDB, m.ID, now.AddDate(0, 0, -days), now)

	statusClass := "success"
	switch m.Status {
	case "down":
		statusClass = "danger"
	case "paused":
		statusClass = "paused"
	}

	intervalLabel := "Checked every 10 seconds"
	if m.Source == "client" {
		intervalLabel = "Reported by client every 10 seconds"
	}

	return model.PublicMonitorSummary{
		ID:                 m.ID,
		GroupID:            m.GroupID,
		Name:               m.Name,
		Source:             m.Source,
		Status:             m.Status,
		StatusClass:        statusClass,
		Uptime90Days:       uptime,
		CheckIntervalLabel: intervalLabel,
		GroupName:          m.GroupName,
		LastResponseTimeMs: m.LastResponseTimeMs,
		DailyRatios:        ratios,
	}
}

func (s *Service) computeDailyRatios(ctx context.Context, recDB *gorm.DB, serverID string, now time.Time, days int) []model.DailyRatio {
	since := now.AddDate(0, 0, -(days - 1)).Truncate(24 * time.Hour)
	var checks []model.MonitorCheck
	_ = recDB.WithContext(ctx).
		Select("status, response_time_ms, checked_at").
		Where("server_id = ? AND checked_at >= ?", serverID, since).
		Find(&checks).Error

	type dayAgg struct {
		total      int
		up         int
		latencySum int64
	}
	byDate := make(map[string]*dayAgg, days)
	for i := range checks {
		d := checks[i].CheckedAt.UTC().Format("2006-01-02")
		agg := byDate[d]
		if agg == nil {
			agg = &dayAgg{}
			byDate[d] = agg
		}
		agg.total++
		if checks[i].Status == "up" {
			agg.up++
			agg.latencySum += checks[i].ResponseTimeMs
		}
	}

	out := make([]model.DailyRatio, 0, days)
	for i := days - 1; i >= 0; i-- {
		d := now.AddDate(0, 0, -i).UTC().Format("2006-01-02")
		agg := byDate[d]
		if agg == nil || agg.total == 0 {
			out = append(out, model.DailyRatio{
				Date:         d,
				Ratio:        "0.000",
				AvgLatencyMs: 0,
				Label:        "none",
				Color:        "grey",
			})
			continue
		}
		pct := (float64(agg.up) / float64(agg.total)) * 100.0
		var avgLat int64
		if agg.up > 0 {
			avgLat = agg.latencySum / int64(agg.up)
		}
		label, color := "excellent", "green"
		if pct < 80.0 {
			label, color = "danger", "red"
		} else if pct < 95.0 {
			label, color = "degraded", "deep-orange"
		} else if pct < 99.0 {
			label, color = "warning", "orange"
		} else if pct < 100.0 {
			label, color = "good", "lime"
		}
		out = append(out, model.DailyRatio{
			Date:         d,
			Ratio:        fmt.Sprintf("%.3f", pct),
			AvgLatencyMs: avgLat,
			Label:        label,
			Color:        color,
		})
	}
	return out
}

func (s *Service) computeOverallLatency(ctx context.Context, recDB *gorm.DB, serverID string, now time.Time) model.OverallLatency {
	return model.OverallLatency{
		Last24HoursMs: s.computeLatencyWindow(ctx, recDB, serverID, now.Add(-24*time.Hour), now),
		Last7DaysMs:   s.computeLatencyWindow(ctx, recDB, serverID, now.AddDate(0, 0, -7), now),
		Last30DaysMs:  s.computeLatencyWindow(ctx, recDB, serverID, now.AddDate(0, 0, -30), now),
		Last90DaysMs:  s.computeLatencyWindow(ctx, recDB, serverID, now.AddDate(0, 0, -90), now),
	}
}

func (s *Service) computeLatencyWindow(ctx context.Context, recDB *gorm.DB, serverID string, from, to time.Time) int64 {
	var avg float64
	q := recDB.WithContext(ctx).Model(&model.MonitorCheck{}).
		Select("COALESCE(AVG(response_time_ms), 0)").
		Where("checked_at BETWEEN ? AND ? AND status = ?", from, to, "up")
	if serverID != "" {
		q = q.Where("server_id = ?", serverID)
	}
	_ = q.Scan(&avg).Error
	return int64(math.Round(avg))
}

func (s *Service) computeOverallUptime(ctx context.Context, recDB *gorm.DB, serverID string, now time.Time) model.OverallUptime {
	return model.OverallUptime{
		Last24Hours: s.computeUptimeWindow(ctx, recDB, serverID, now.Add(-24*time.Hour), now),
		Last7Days:   s.computeUptimeWindow(ctx, recDB, serverID, now.AddDate(0, 0, -7), now),
		Last30Days:  s.computeUptimeWindow(ctx, recDB, serverID, now.AddDate(0, 0, -30), now),
		Last90Days:  s.computeUptimeWindow(ctx, recDB, serverID, now.AddDate(0, 0, -90), now),
	}
}

func (s *Service) computeUptimeWindow(ctx context.Context, recDB *gorm.DB, serverID string, from, to time.Time) string {
	var total int64
	var up int64
	q := recDB.WithContext(ctx).Model(&model.MonitorCheck{}).Where("checked_at BETWEEN ? AND ?", from, to)
	if serverID != "" {
		q = q.Where("server_id = ?", serverID)
	}
	_ = q.Count(&total).Error
	if total == 0 {
		return "0.000%"
	}
	qUp := recDB.WithContext(ctx).Model(&model.MonitorCheck{}).Where("checked_at BETWEEN ? AND ? AND status = ?", from, to, "up")
	if serverID != "" {
		qUp = qUp.Where("server_id = ?", serverID)
	}
	_ = qUp.Count(&up).Error
	return fmt.Sprintf("%.3f%%", (float64(up)/float64(total))*100.0)
}

func (s *Service) buildResponseTimeSummary(ctx context.Context, recDB *gorm.DB, serverID string, now time.Time) model.ResponseTimeSummary {
	since := now.AddDate(0, 0, -90)
	var checks []model.MonitorCheck
	_ = recDB.WithContext(ctx).
		Select("status, response_time_ms, checked_at").
		Where("server_id = ? AND checked_at >= ?", serverID, since).
		Order("checked_at ASC").
		Limit(240).
		Find(&checks).Error

	if len(checks) == 0 {
		return model.ResponseTimeSummary{Points: []model.ResponseTimePoint{}}
	}

	var sum, minVal, maxVal int64
	var upCount int64
	points := make([]model.ResponseTimePoint, 0, len(checks))
	for i := range checks {
		v := checks[i].ResponseTimeMs
		if checks[i].Status == "down" {
			v = 0
		} else {
			if upCount == 0 || v < minVal {
				minVal = v
			}
			if v > maxVal {
				maxVal = v
			}
			sum += v
			upCount++
		}
		points = append(points, model.ResponseTimePoint{
			Timestamp: checks[i].CheckedAt.Local().Format("2006-01-02 15:04:05"),
			ValueMs:   v,
			Status:    checks[i].Status,
		})
	}

	avgMs := int64(0)
	if upCount > 0 {
		avgMs = sum / upCount
	}

	return model.ResponseTimeSummary{
		AvgMs:  avgMs,
		MaxMs:  maxVal,
		MinMs:  minVal,
		Points: points,
	}
}

func (s *Service) findLatestDowntime(ctx context.Context, recDB *gorm.DB, serverID string) *model.LatestDowntime {
	var ev model.MonitorEvent
	q := recDB.WithContext(ctx).Where("status = ?", "down")
	if serverID != "" {
		q = q.Where("server_id = ?", serverID)
	}
	if err := q.Order("started_at DESC").First(&ev).Error; err != nil {
		return nil
	}
	return &model.LatestDowntime{
		MonitorName: ev.MonitorName,
		RecordedAt:  ev.StartedAt.Local().Format("January 02, 2006, 15:04"),
		Duration:    formatDuration(ev.DurationSeconds),
	}
}

func toPublicEventItem(ev model.MonitorEvent) model.PublicEventItem {
	cls := "success"
	switch ev.Status {
	case "down":
		cls = "danger"
	case "paused":
		cls = "paused"
	}
	reasonCode := strings.TrimSpace(ev.ReasonCode)
	if reasonCode == "333333" || reasonCode == "0" {
		reasonCode = ""
	}
	reasonFull := ev.ReasonFull
	if strings.Contains(reasonFull, `Get "`) || strings.Contains(reasonFull, "dial tcp") || strings.Contains(reasonFull, "localhost") {
		reasonFull = "Connection timed out or service unreachable."
	}
	return model.PublicEventItem{
		ID:          ev.ID,
		MonitorID:   ev.ServerID,
		MonitorName: ev.MonitorName,
		Class:       cls,
		Label:       ev.Status,
		Date:        ev.StartedAt.Local().Format("January 02, 2006, 15:04"),
		DateISO:     ev.StartedAt.UTC().Format(time.RFC3339),
		Duration:    formatDuration(ev.DurationSeconds),
		ReasonCode:  reasonCode,
		ReasonShort: ev.ReasonShort,
		ReasonFull:  reasonFull,
	}
}

func formatDuration(seconds int64) string {
	if seconds <= 0 {
		return "0 seconds"
	}
	days := seconds / 86400
	hours := (seconds % 86400) / 3600
	mins := (seconds % 3600) / 60
	secs := seconds % 60

	if days > 0 {
		return fmt.Sprintf("%d days, %d hours", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%d h, %d min", hours, mins)
	}
	if mins > 0 {
		if mins == 1 {
			return "1 minute"
		}
		return fmt.Sprintf("%d minutes", mins)
	}
	return fmt.Sprintf("%d seconds", secs)
}
