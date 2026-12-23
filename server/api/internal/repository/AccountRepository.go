package repository

import (
	"context"

	domain "github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

type AccountRepository interface {
	FindByID(ctx context.Context, id uint64) (*domain.Account, error)
	FindByIDAndUserID(
		ctx context.Context,
		accountID uint64,
		userID uint64,
	) (*domain.Account, error)
	FindByExternalIDAndUserID(
		ctx context.Context,
		externalID string,
		userID uint64,
	) (*domain.Account, error)
	FindByUserID(ctx context.Context, userID uint64) ([]*domain.Account, error)
}
