package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

func GenerateToken() (string, error) {
	byteArr := make([]byte, 32)

	if _, err := rand.Read(byteArr); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(byteArr), nil
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (s *AuthService) ValidateAccessToken(ctx context.Context, value string) (*domain.Session, error) {
	if value == "" {
		return nil, fmt.Errorf("session token required")
	}

	tokenHash := HashToken(value)
	session, err := s.sessionRepo.FindByAccessTokenHash(ctx, tokenHash)

	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if session.RevokedAt != nil || !now.Before(session.AccessExpiresAt) {
		return nil, domain.ErrInvalidCredentials
	}

	if err := s.sessionRepo.UpdateLastUsed(ctx, session.ID); err != nil {
		return nil, err
	}

	session.LastUsedAt = &now
	return session, nil
}
