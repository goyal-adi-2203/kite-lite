package models

type SignupRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignupResponse struct {
	User              PublicUser `json:"user"`
	AccountExternalID string     `json:"account_external_id"`
}

type PublicUser struct {
	ID            uint64 `json:"id"`
	Email         string `json:"email"`
	Status        string `json:"status"`
	EmailVerified bool   `json:"email_verified"`
}

type SigninResponse struct {
	User      PublicUser `json:"user"`
	ExpiresIn int64      `json:"expires_in"`
}

type EmailVerificationConfirmRequest struct {
	OTP string `json:"otp"`
}

type PasswordResetRequest struct {
	Email string `json:"email"`
}

type PasswordResetConfirmRequest struct {
	Email       string `json:"email"`
	OTP         string `json:"otp"`
	NewPassword string `json:"new_password"`
}
