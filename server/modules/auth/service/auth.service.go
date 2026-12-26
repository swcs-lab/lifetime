package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"lifetime/server/core/security"
	"lifetime/server/modules/auth/model"
	settingsService "lifetime/server/modules/settings/service"
)

// Service handles password-only login and password updates backed by the settings table.
type Service struct {
	settings  *settingsService.Service
	jwtSecret string
}

// New creates a new auth service.
func New(db *gorm.DB, jwtSecret string) *Service {
	return &Service{
		settings:  settingsService.New(db),
		jwtSecret: jwtSecret,
	}
}

// Login verifies the admin password against settings.admin_password_hash (defaulting to 12345678 if unset) and issues a JWT.
func (s *Service) Login(ctx context.Context, password string) (*model.LoginResponse, error) {
	hash := s.settings.Get(ctx, "admin_password_hash", "")
	if hash == "" {
		defaultHash, err := security.HashPassword("12345678")
		if err != nil {
			return nil, err
		}
		_ = s.settings.Set(ctx, "admin_password_hash", defaultHash)
		_ = s.settings.Set(ctx, "must_change_password", "true")
		hash = defaultHash
	}

	if !security.VerifyPassword(hash, password) {
		return nil, errors.New("invalid password")
	}

	token, err := security.GenerateJWT(s.jwtSecret)
	if err != nil {
		return nil, err
	}

	mustChange := s.settings.Get(ctx, "must_change_password", "true") == "true"
	return &model.LoginResponse{
		Token:              token,
		MustChangePassword: mustChange,
	}, nil
}

// ChangePassword updates admin_password_hash and clears must_change_password.
func (s *Service) ChangePassword(ctx context.Context, newPassword string) error {
	hash, err := security.HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.settings.Set(ctx, "admin_password_hash", hash); err != nil {
		return err
	}
	return s.settings.Set(ctx, "must_change_password", "false")
}

// MustChangePassword returns whether the admin must still replace the default password.
func (s *Service) MustChangePassword(ctx context.Context) bool {
	return s.settings.Get(ctx, "must_change_password", "true") == "true"
}
