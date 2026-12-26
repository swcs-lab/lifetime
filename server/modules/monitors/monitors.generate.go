package monitors

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"lifetime/server/modules/monitors/model"
)

// Migrate runs GORM auto-migration for master tables in database.db (records live in <year>.db).
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.ServerGroup{},
		&model.Monitor{},
		&model.Announcement{},
	); err != nil {
		return err
	}

	var missing []model.Monitor
	if err := db.Where("uuid = '' OR uuid IS NULL").Find(&missing).Error; err == nil {
		for i := range missing {
			if u, err := uuid.NewV7(); err == nil {
				_ = db.Model(&missing[i]).Update("uuid", u.String()).Error
			}
		}
	}
	return nil
}
