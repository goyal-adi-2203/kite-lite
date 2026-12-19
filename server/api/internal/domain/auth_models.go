package domain

import "time"

type Session struct {
	ID               uint64
	UserID           uint64
	AccessTokenHash  string
	RefreshTokenHash string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
	RevokedAt        *time.Time
	LastUsedAt       *time.Time
	CreatedAt        time.Time
}

type VerificationCode struct {
    ID        uint64
    UserID    uint64
    Purpose   string
    CodeHash  string
    Attempts  uint8
    ExpiresAt time.Time
    UsedAt    *time.Time
    CreatedAt time.Time
}