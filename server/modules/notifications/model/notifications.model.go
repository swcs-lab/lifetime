package model

import "time"

// NotificationChannel stores Discord, Telegram, or Webhook alert configurations.
type NotificationChannel struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Name       string    `gorm:"size:120;not null" json:"name"`
	Type       string    `gorm:"size:20;not null" json:"type"` // discord, telegram, webhook
	ConfigJSON string    `gorm:"type:text;not null" json:"config_json"`
	IsActive   bool      `gorm:"not null;default:true" json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// UpsertChannelRequest is the DTO for creating or updating a notification channel.
type UpsertChannelRequest struct {
	Name       string            `json:"name" validate:"required,min=2,max=120"`
	Type       string            `json:"type" validate:"required,oneof=discord telegram webhook"`
	Config     map[string]string `json:"config" validate:"required"`
	IsActive   *bool             `json:"is_active"`
}
