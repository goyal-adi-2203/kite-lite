package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*SigninResult, error) {
	if refreshToken == "" {
		return nil, fmt.Errorf("refresh token is required")
	}

	refreshHash := HashToken(refreshToken)

	session, err := s.sessionRepo.FindByRefreshTokenHash(ctx, refreshHash)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	now := time.Now().UTC()

	// revoked
	if session.RevokedAt != nil {
		return nil, domain.ErrInvalidCredentials
	}

	// refresh expired
	if !session.RefreshExpiresAt.After(now) {
		return nil, domain.ErrInvalidCredentials
	}

	user, err := s.userRepo.FindByID(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	// inactive user
	if user.Status != domain.UserStatusActive {
		return nil, domain.ErrInvalidCredentials
	}

	accessToken, err := GenerateToken()
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := GenerateToken()
	if err != nil {
		return nil, err
	}

	replacement := &domain.Session{
		UserID:           session.UserID,
		AccessTokenHash:  HashToken(accessToken),
		RefreshTokenHash: HashToken(newRefreshToken),
		AccessExpiresAt:  now.Add(15 * time.Minute),
		RefreshExpiresAt: now.Add(30 * 24 * time.Hour),
	}

	replaced, err := s.sessionRepo.Replace(ctx, refreshHash, replacement)
	if err != nil {
		return nil, err
	}
	if !replaced {
		return nil, domain.ErrInvalidCredentials
	}

	user.PasswordHash = ""
	return &SigninResult{
		User:            user,
		AccessToken:     accessToken,
		RefreshToken:    newRefreshToken,
		AccessExpiresIn: int64(time.Until(replacement.AccessExpiresAt).Seconds()),
	}, nil
}
