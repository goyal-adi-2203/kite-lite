package repository

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

type WatchlistRepository interface {
	ListByAccountID(
		ctx context.Context,
		accountID uint64,
	) ([]*domain.WatchlistItem, error)
	Add(
		ctx context.Context,
		accountID uint64,
		intrumentID uint64,
	) (*domain.WatchlistItem, error)
	Remove(
		ctx context.Context,
		accountID uint64,
		intrumentID uint64,
	) (error)
}