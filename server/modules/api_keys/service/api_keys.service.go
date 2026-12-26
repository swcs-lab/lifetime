package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"lifetime/server/modules/api_keys/model"
)

// Service handles API key creation, listing, deletion, and verification.
type Service struct {
	db *gorm.DB
}

// New creates a new API keys service.
func New(db *gorm.DB) *Service {
	return &Service{db: db}
}

func hashAPIKey(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

// List returns all API keys ordered newest-first.
func (s *Service) List(ctx context.Context) ([]model.APIKey, error) {
	var list []model.APIKey
	if err := s.db.WithContext(ctx).Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func generatePlainAPIKey() (plain string, prefix string, err error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	plain = "lt_live_" + hex.EncodeToString(buf)
	return plain, plain[:16], nil
}

// Create generates a new API key and returns the saved record plus its plaintext token once.
func (s *Service) Create(ctx context.Context, name string) (*model.APIKey, string, error) {
	plain, prefix, err := generatePlainAPIKey()
	if err != nil {
		return nil, "", err
	}

	rec := &model.APIKey{
		Name:      strings.TrimSpace(name),
		KeyPrefix: prefix,
		KeyValue:  plain,
		KeyHash:   hashAPIKey(plain),
	}
	if err := s.db.WithContext(ctx).Create(rec).Error; err != nil {
		return nil, "", err
	}
	return rec, plain, nil
}

// Regenerate rotates an existing API key's token and persists its key_value.
func (s *Service) Regenerate(ctx context.Context, id string) (*model.APIKey, string, error) {
	var rec model.APIKey
	if err := s.db.WithContext(ctx).Where("id = ?", strings.TrimSpace(id)).First(&rec).Error; err != nil {
		return nil, "", errors.New("API key not found")
	}
	plain, prefix, err := generatePlainAPIKey()
	if err != nil {
		return nil, "", err
	}
	rec.KeyPrefix = prefix
	rec.KeyValue = plain
	rec.KeyHash = hashAPIKey(plain)
	if err := s.db.WithContext(ctx).Save(&rec).Error; err != nil {
		return nil, "", err
	}
	return &rec, plain, nil
}

// Delete removes an API key by UUIDv7 ID.
func (s *Service) Delete(ctx context.Context, id string) error {
	res := s.db.WithContext(ctx).Where("id = ?", strings.TrimSpace(id)).Delete(&model.APIKey{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("API key not found")
	}
	return nil
}

// ValidateKey verifies a plaintext API key and updates last_used_at.
func (s *Service) ValidateKey(ctx context.Context, plain string) (*model.APIKey, error) {
	trimmed := strings.TrimSpace(plain)
	if trimmed == "" {
		return nil, errors.New("missing API key")
	}
	var key model.APIKey
	if err := s.db.WithContext(ctx).Where("key_hash = ?", hashAPIKey(trimmed)).First(&key).Error; err != nil {
		return nil, errors.New("invalid API key")
	}
	now := time.Now().UTC()
	_ = s.db.WithContext(ctx).Model(&key).Update("last_used_at", now).Error
	return &key, nil
}
