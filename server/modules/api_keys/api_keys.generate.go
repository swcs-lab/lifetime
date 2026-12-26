package api_keys

import (
	"gorm.io/gorm"

	"lifetime/server/modules/api_keys/model"
)

// Migrate creates the `api_keys` table in database.db.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.APIKey{})
}
