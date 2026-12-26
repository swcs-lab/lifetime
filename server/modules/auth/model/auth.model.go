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

// LoginResponse returns the JWT and whether first-time password change is required.
type LoginResponse struct {
	Token              string `json:"token"`
	MustChangePassword bool   `json:"must_change_password"`
}
