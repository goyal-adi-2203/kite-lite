package auth

import (
	"context"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

func (s *AuthService) Signin(ctx context.Context, input SigninInput) (*SigninResult, error) {
    email := strings.ToLower(strings.TrimSpace(input.Email))

    user, err := s.userRepo.FindByEmail(ctx, email)
    if err != nil {
        return nil, domain.ErrInvalidCredentials
    }

    if user.Status != domain.UserStatusActive {
        return nil, domain.ErrInvalidCredentials
    }

    valid, err := VerifyPassword(input.Password, user.PasswordHash)
    if err != nil {
        return nil, domain.ErrInvalidCredentials
    }
    if !valid {
        return nil, domain.ErrInvalidCredentials
    }

    user.PasswordHash = ""
    return &SigninResult{User: user}, nil
}