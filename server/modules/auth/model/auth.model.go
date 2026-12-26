package model

// LoginRequest requires only the admin password.
type LoginRequest struct {
	Password string `json:"password" validate:"required,min=1"`
}

// ChangePasswordRequest requires New Password and Confirm Password.
type ChangePasswordRequest struct {
	NewPassword     string `json:"new_password" validate:"required,min=8,max=128"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
}

// LoginResponse returns the JWT (or a TOTP challenge token) and whether first-time password change is required.
type LoginResponse struct {
	Token              string `json:"token,omitempty"`
	MustChangePassword bool   `json:"must_change_password"`
	RequiresTOTP       bool   `json:"requires_totp"`
	TOTPToken          string `json:"totp_token,omitempty"`
}

// VerifyTOTPRequest completes login when TOTP 2FA is enabled.
type VerifyTOTPRequest struct {
	TOTPToken string `json:"totp_token" validate:"required,min=1"`
	Code      string `json:"code" validate:"required,len=6"`
}

// EnableTOTPRequest verifies a 6-digit code before enabling TOTP 2FA.
type EnableTOTPRequest struct {
	Secret string `json:"secret" validate:"required,min=16"`
	Code   string `json:"code" validate:"required,len=6"`
}

// TOTPSetupResponse returns a newly generated TOTP secret and otpauth:// URI.
type TOTPSetupResponse struct {
	Secret     string `json:"secret"`
	OTPAuthURL string `json:"otpauth_url"`
}

// TOTPStatusResponse returns whether TOTP 2FA is currently enabled.
type TOTPStatusResponse struct {
	Enabled bool `json:"enabled"`
}
