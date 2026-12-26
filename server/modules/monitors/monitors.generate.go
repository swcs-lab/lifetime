package monitors

import (
	"gorm.io/gorm"

	"lifetime/server/modules/monitors/model"
)

// Migrate runs GORM auto-migration for server groups, monitors, checks, events, and announcements.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.ServerGroup{},
		&model.Monitor{},
		&model.MonitorCheck{},
		&model.MonitorEvent{},
		&model.Announcement{},
	)
}
