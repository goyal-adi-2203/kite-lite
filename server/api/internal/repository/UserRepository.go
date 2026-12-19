package repository

import (
	"context"
	"database/sql"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, tx *sql.Tx, user *domain.User) (*domain.User, error)
	FindByID(ctx context.Context, id uint64) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	SetEmailVerified(ctx context.Context, tx *sql.Tx, id uint64) error
	SetPasswordHash(ctx context.Context, tx *sql.Tx, id uint64, passwordHash string) error
}
