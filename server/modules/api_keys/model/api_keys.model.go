package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// APIKey represents an API key for authenticating `lifetime-client` SSE streams and `/integration` API calls.
type APIKey struct {
	ID         string     `gorm:"primaryKey;size:36" json:"id"`
	Name       string     `gorm:"size:120;not null" json:"name"`
	KeyPrefix  string     `gorm:"size:24;not null" json:"key_prefix"`
	KeyValue   string     `gorm:"size:128" json:"key_value,omitempty"`
	KeyHash    string     `gorm:"size:64;uniqueIndex;not null" json:"-"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// BeforeCreate assigns a UUIDv7 primary key if unset.
func (k *APIKey) BeforeCreate(_ *gorm.DB) error {
	if k.ID == "" {
		u, err := uuid.NewV7()
		if err != nil {
			return err
		}
		k.ID = u.String()
	}
	return nil
}

// CreateAPIKeyRequest is the payload for creating an API key.
type CreateAPIKeyRequest struct {
	Name string `json:"name" validate:"required,min=2,max=120"`
}
