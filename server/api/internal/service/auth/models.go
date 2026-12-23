package auth

import "github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"

type SignupInput struct {
	Email    string
	Password string
}

type SignupResult struct {
	User              *domain.User
	AccountExternalID string
}

type SigninInput struct {
	Email    string
	Password string
}

type SigninResult struct {
	User            *domain.User
	AccessToken     string
	RefreshToken    string
	AccessExpiresIn int64
}
