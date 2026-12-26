package service

import (
	"context"

	"gorm.io/gorm"

	"lifetime/server/modules/settings/model"
)

// Service manages key-value settings in SQLite.
type Service struct {
	db *gorm.DB
}

// New creates a new settings service.
func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

// Get retrieves a setting value by key, returning fallback if not found.
func (s *Service) Get(ctx context.Context, key, fallback string) string {
	var st model.Setting
	if err := s.db.WithContext(ctx).Where("key = ?", key).First(&st).Error; err != nil {
		return fallback
	}
	return st.Value
}

// Set upserts a setting key/value pair.
func (s *Service) Set(ctx context.Context, key, value string) error {
	st := model.Setting{Key: key, Value: value}
	return s.db.WithContext(ctx).Save(&st).Error
}
