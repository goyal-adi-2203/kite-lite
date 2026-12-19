package repository

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

type SessionRepository interface {
	Create(ctx context.Context, session *domain.Session) (*domain.Session, error)
	FindByAccessTokenHash(ctx context.Context, hash string) (*domain.Session, error)
	FindByRefreshTokenHash(ctx context.Context, hash string) (*domain.Session, error)
	Replace(ctx context.Context, oldRefreshHash string, session *domain.Session) (bool, error)
	Revoke(ctx context.Context, id uint64) error
	RevokeForUser(ctx context.Context, userID uint64) error
	UpdateLastUsed(ctx context.Context, id uint64) error
}
