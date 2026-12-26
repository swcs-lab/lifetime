package model

import "time"

// Setting stores key-value configuration in SQLite (including admin password hash and site title).
type Setting struct {
	Key       string    `gorm:"primaryKey;size:100" json:"key"`
	Value     string    `gorm:"type:text;not null" json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UpdateSettingsRequest updates public site settings.
type UpdateSettingsRequest struct {
	SiteTitle string `json:"site_title" validate:"required,min=2,max=120"`
}
