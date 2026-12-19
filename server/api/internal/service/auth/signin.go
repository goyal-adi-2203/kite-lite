package auth

import (
	"context"
	"strings"
	"time"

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

	accessToken, err := GenerateToken()
	if err != nil {
		return nil, err
	}

	refreshToken, err := GenerateToken()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	session := &domain.Session{
		UserID:           user.ID,
		AccessTokenHash:  HashToken(accessToken),
		RefreshTokenHash: HashToken(refreshToken),
		AccessExpiresAt:  now.Add(15 * time.Minute),
		RefreshExpiresAt: now.Add(30 * 24 * time.Hour),
	}

	session, err = s.sessionRepo.Create(ctx, session)
	if err != nil {
		return nil, err
	}

	user.PasswordHash = ""
	return &SigninResult{
		User:            user,
		AccessToken:     accessToken,
		RefreshToken:    refreshToken,
		AccessExpiresIn: int64(time.Until(session.AccessExpiresAt).Seconds()),
	}, nil
}
