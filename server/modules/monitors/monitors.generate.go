package monitors

import (
	"math/rand"
	"time"

	"gorm.io/gorm"

	"lifetime/server/modules/monitors/model"
)

// Migrate runs GORM auto-migration for monitors, checks, events, and announcements.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.Monitor{},
		&model.MonitorCheck{},
		&model.MonitorEvent{},
		&model.Announcement{},
	); err != nil {
		return err
	}
	return SeedIfEmpty(db)
}

// SeedIfEmpty populates initial sample monitors and 90-day history on first boot so the status page is immediately usable.
func SeedIfEmpty(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.Monitor{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	now := time.Now().UTC()
	seedMonitors := []model.Monitor{
		{
			Name:               "Core API Gateway",
			Type:               "http",
			Target:             "https://example.com",
			IntervalSeconds:    60,
			TimeoutMs:          10000,
			Retries:            2,
			ExpectedStatus:     200,
			GroupName:          "Core Services",
			Status:             "up",
			IsActive:           true,
			LastCheckedAt:      &now,
			LastResponseTimeMs: 142,
		},
		{
			Name:               "Web Dashboard",
			Type:               "http",
			Target:             "https://example.org",
			IntervalSeconds:    60,
			TimeoutMs:          10000,
			Retries:            2,
			ExpectedStatus:     200,
			GroupName:          "Core Services",
			Status:             "up",
			IsActive:           true,
			LastCheckedAt:      &now,
			LastResponseTimeMs: 98,
		},
		{
			Name:               "Auth & SSO Service",
			Type:               "http",
			Target:             "https://httpbin.org/status/200",
			IntervalSeconds:    60,
			TimeoutMs:          10000,
			Retries:            2,
			ExpectedStatus:     200,
			GroupName:          "Core Services",
			Status:             "up",
			IsActive:           true,
			LastCheckedAt:      &now,
			LastResponseTimeMs: 185,
		},
		{
			Name:               "Primary DNS Resolver",
			Type:               "dns",
			Target:             "example.com",
			IntervalSeconds:    120,
			TimeoutMs:          5000,
			Retries:            2,
			ExpectedStatus:     200,
			GroupName:          "Infrastructure",
			Status:             "up",
			IsActive:           true,
			LastCheckedAt:      &now,
			LastResponseTimeMs: 24,
		},
		{
			Name:               "Webhook Worker",
			Type:               "tcp",
			Target:             "example.com:443",
			IntervalSeconds:    60,
			TimeoutMs:          5000,
			Retries:            2,
			ExpectedStatus:     200,
			GroupName:          "Infrastructure",
			Status:             "up",
			IsActive:           true,
			LastCheckedAt:      &now,
			LastResponseTimeMs: 41,
		},
	}

	if err := db.Create(&seedMonitors).Error; err != nil {
		return err
	}

	// Seed 90 days of daily check samples (lightweight: 2 checks/day per monitor) and initial up events.
	rng := rand.New(rand.NewSource(42)) //nolint:gosec // deterministic seed for initial sample history
	checks := make([]model.MonitorCheck, 0, len(seedMonitors)*180)
	events := make([]model.MonitorEvent, 0, len(seedMonitors)*2)

	for idx, m := range seedMonitors {
		for day := 89; day >= 0; day-- {
			dayTime := now.AddDate(0, 0, -day).Truncate(24 * time.Hour).Add(12 * time.Hour)
			status := "up"
			code := 200
			errMsg := ""
			// Inject one brief synthetic incident on monitor 2 (14 days ago) so UI showcases partial/amber bars & event history
			if idx == 1 && day == 14 {
				checks = append(checks, model.MonitorCheck{
					MonitorID:      m.ID,
					Status:         "down",
					StatusCode:     503,
					ResponseTimeMs: 0,
					ErrorMessage:   "Service Unavailable",
					CheckedAt:      dayTime.Add(-30 * time.Minute),
				})
				downAt := dayTime.Add(-30 * time.Minute)
				upAt := dayTime.Add(-26 * time.Minute)
				events = append(events,
					model.MonitorEvent{
						MonitorID:       m.ID,
						MonitorName:     m.Name,
						Status:          "down",
						ReasonCode:      "503",
						ReasonShort:     "Service Unavailable",
						ReasonFull:      "The server is temporarily unable to service your request due to maintenance or capacity.",
						DurationSeconds: 240,
						StartedAt:       downAt,
						ResolvedAt:      &upAt,
					},
					model.MonitorEvent{
						MonitorID:       m.ID,
						MonitorName:     m.Name,
						Status:          "up",
						ReasonCode:      "200",
						ReasonShort:     "OK",
						ReasonFull:      "Standard response for successful HTTP requests.",
						DurationSeconds: 0,
						StartedAt:       upAt,
					},
				)
			}
			lat := m.LastResponseTimeMs + int64(rng.Intn(40)-20)
			if lat < 10 {
				lat = 10
			}
			checks = append(checks, model.MonitorCheck{
				MonitorID:      m.ID,
				Status:         status,
				StatusCode:     code,
				ResponseTimeMs: lat,
				ErrorMessage:   errMsg,
				CheckedAt:      dayTime,
			})
		}

		events = append(events, model.MonitorEvent{
			MonitorID:       m.ID,
			MonitorName:     m.Name,
			Status:          "up",
			ReasonCode:      "200",
			ReasonShort:     "OK",
			ReasonFull:      "Monitoring started and target is operational.",
			DurationSeconds: 0,
			StartedAt:       now.AddDate(0, 0, -89),
		})
	}

	if err := db.CreateInBatches(&checks, 200).Error; err != nil {
		return err
	}
	return db.Create(&events).Error
}
