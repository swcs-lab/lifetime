package settings

import (
	"gorm.io/gorm"

	"lifetime/server/core/security"
	"lifetime/server/modules/settings/model"
)

// Migrate creates the settings table and seeds default admin password (12345678) if unset.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&model.Setting{}); err != nil {
		return err
	}

	var existing model.Setting
	if err := db.Where("key = ?", "admin_password_hash").First(&existing).Error; err != nil {
		hash, hashErr := security.HashPassword("12345678")
		if hashErr != nil {
			return hashErr
		}
		defaults := []model.Setting{
			{Key: "admin_password_hash", Value: hash},
			{Key: "must_change_password", Value: "true"},
			{Key: "site_title", Value: "Lifetime"},
		}
		for i := range defaults {
			if err := db.FirstOrCreate(&defaults[i], model.Setting{Key: defaults[i].Key}).Error; err != nil {
				return err
			}
		}
	}
	_ = db.Model(&model.Setting{}).
		Where("key = ? AND value = ?", "site_title", "Lifetime Status").
		Update("value", "Lifetime").Error
	return nil
}
