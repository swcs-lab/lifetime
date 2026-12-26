package monitors

import (
	"gorm.io/gorm"

	"lifetime/server/modules/monitors/model"
)

// Migrate runs GORM auto-migration for `groups`, `servers`, and `announcements` in database.db.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.ServerGroup{},
		&model.Monitor{},
		&model.Announcement{},
	); err != nil {
		return err
	}

	// Clean up legacy table names if present from earlier releases.
	if db.Migrator().HasTable("monitors") {
		_ = db.Migrator().DropTable("monitors")
	}
	if db.Migrator().HasTable("server_groups") {
		_ = db.Migrator().DropTable("server_groups")
	}
	return nil
}
