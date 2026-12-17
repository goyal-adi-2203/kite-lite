package repository

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

type PortfolioRepository interface {
	FindByAccountID(ctx context.Context, accountID uint64) (*domain.Portfolio, error)
}
