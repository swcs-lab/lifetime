package monitors

import (
	"gorm.io/gorm"

	"lifetime/server/modules/monitors/model"
)

// Migrate runs GORM auto-migration for master tables in database.db (records live in <year>.db).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.ServerGroup{},
		&model.Monitor{},
		&model.Announcement{},
	)
}
