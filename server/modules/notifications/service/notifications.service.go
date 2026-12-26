package service

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"

	"lifetime/server/core/notifier"
	"lifetime/server/modules/notifications/model"
)

// Service manages Discord, Telegram, and Webhook notification channels.
type Service struct {
	db *gorm.DB
}

// New creates a new notifications service.
func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

// List returns all configured notification channels.
func (s *Service) List(ctx context.Context) ([]model.NotificationChannel, error) {
	var list []model.NotificationChannel
	if err := s.db.WithContext(ctx).Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// Create creates a new notification channel.
func (s *Service) Create(ctx context.Context, req model.UpsertChannelRequest) (*model.NotificationChannel, error) {
	raw, err := json.Marshal(req.Config)
	if err != nil {
		return nil, err
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	ch := &model.NotificationChannel{
		Name:       req.Name,
		Type:       req.Type,
		ConfigJSON: string(raw),
		IsActive:   active,
	}
	if err := s.db.WithContext(ctx).Create(ch).Error; err != nil {
		return nil, err
	}
	return ch, nil
}

// Update updates an existing notification channel.
func (s *Service) Update(ctx context.Context, id uint, req model.UpsertChannelRequest) (*model.NotificationChannel, error) {
	var ch model.NotificationChannel
	if err := s.db.WithContext(ctx).First(&ch, id).Error; err != nil {
		return nil, err
	}
	raw, err := json.Marshal(req.Config)
	if err != nil {
		return nil, err
	}
	ch.Name = req.Name
	ch.Type = req.Type
	ch.ConfigJSON = string(raw)
	if req.IsActive != nil {
		ch.IsActive = *req.IsActive
	}
	if err := s.db.WithContext(ctx).Save(&ch).Error; err != nil {
		return nil, err
	}
	return &ch, nil
}

// Toggle enables or disables a notification channel.
func (s *Service) Toggle(ctx context.Context, id uint) (*model.NotificationChannel, error) {
	var ch model.NotificationChannel
	if err := s.db.WithContext(ctx).First(&ch, id).Error; err != nil {
		return nil, err
	}
	ch.IsActive = !ch.IsActive
	if err := s.db.WithContext(ctx).Save(&ch).Error; err != nil {
		return nil, err
	}
	return &ch, nil
}

// Delete removes a notification channel.
func (s *Service) Delete(ctx context.Context, id uint) error {
	return s.db.WithContext(ctx).Delete(&model.NotificationChannel{}, id).Error
}

// Test sends a test alert to the selected notification channel.
func (s *Service) Test(ctx context.Context, id uint) error {
	var ch model.NotificationChannel
	if err := s.db.WithContext(ctx).First(&ch, id).Error; err != nil {
		return err
	}
	return notifier.Dispatch(ctx, ch.Type, ch.ConfigJSON, notifier.EventPayload{
		MonitorName: "Lifetime Test Alert",
		Target:      "https://lifetime.local/api/v1/health",
		Status:      "up",
		ReasonCode:  "200",
		ReasonShort: "Test Notification",
		ReasonFull:  "This is a test alert from Lifetime (SWCS Foundation).",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	})
}
