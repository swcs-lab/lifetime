package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/pquerna/otp/totp"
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

	if s.IsTOTPEnabled(ctx) {
		totpToken, err := security.GenerateScopedJWT(s.jwtSecret, "totp_pending", 5*time.Minute)
		if err != nil {
			return nil, err
		}
		return &model.LoginResponse{
			RequiresTOTP: true,
			TOTPToken:    totpToken,
		}, nil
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

// VerifyTOTP validates the pending TOTP token and 6-digit code, returning a full admin JWT.
func (s *Service) VerifyTOTP(ctx context.Context, totpToken, code string) (*model.LoginResponse, error) {
	claims, err := security.ParseJWT(s.jwtSecret, totpToken)
	if err != nil || claims.Role != "totp_pending" {
		return nil, errors.New("invalid or expired TOTP session")
	}

	secret := strings.TrimSpace(s.settings.Get(ctx, "totp_secret", ""))
	if secret == "" || !s.IsTOTPEnabled(ctx) {
		return nil, errors.New("TOTP is not enabled")
	}

	if !totp.Validate(strings.TrimSpace(code), secret) {
		return nil, errors.New("invalid TOTP code")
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

// IsTOTPEnabled returns true when TOTP 2FA is active and has a stored secret.
func (s *Service) IsTOTPEnabled(ctx context.Context) bool {
	return s.settings.Get(ctx, "totp_enabled", "false") == "true" &&
		strings.TrimSpace(s.settings.Get(ctx, "totp_secret", "")) != ""
}

// SetupTOTP generates a fresh TOTP secret and otpauth:// URI for authenticator enrollment.
func (s *Service) SetupTOTP() (*model.TOTPSetupResponse, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Lifetime",
		AccountName: "admin",
	})
	if err != nil {
		return nil, err
	}
	return &model.TOTPSetupResponse{
		Secret:     key.Secret(),
		OTPAuthURL: key.URL(),
	}, nil
}

// EnableTOTP verifies the 6-digit code against the provided secret and enables TOTP 2FA.
func (s *Service) EnableTOTP(ctx context.Context, secret, code string) error {
	cleanSecret := strings.TrimSpace(secret)
	if !totp.Validate(strings.TrimSpace(code), cleanSecret) {
		return errors.New("invalid verification code")
	}
	if err := s.settings.Set(ctx, "totp_secret", cleanSecret); err != nil {
		return err
	}
	return s.settings.Set(ctx, "totp_enabled", "true")
}

// DisableTOTP turns off TOTP 2FA and clears the stored secret.
func (s *Service) DisableTOTP(ctx context.Context) error {
	if err := s.settings.Set(ctx, "totp_enabled", "false"); err != nil {
		return err
	}
	return s.settings.Set(ctx, "totp_secret", "")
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
