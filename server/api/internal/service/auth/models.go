package auth

import "github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"

type SignupInput struct {
	Email		string
	Password	string
}

type SignupResult struct {
	User      *domain.User
	AccountID string
}