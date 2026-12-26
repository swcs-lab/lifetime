package notifications

import (
	"gorm.io/gorm"

	"lifetime/server/modules/notifications/model"
)

// Migrate runs GORM auto-migration for notification channels.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.NotificationChannel{})
}
