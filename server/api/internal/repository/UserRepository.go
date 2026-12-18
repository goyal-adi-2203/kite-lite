package repository

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User)(*domain.User, error)
	FindByID(ctx context.Context, id uint64) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}