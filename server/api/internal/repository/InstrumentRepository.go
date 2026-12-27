package repository

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

type InstrumentRepository interface {
	Create(ctx context.Context, instrument *domain.Instrument) (*domain.Instrument, error)
	FindByID(ctx context.Context, id uint64) (*domain.Instrument, error)
	FindByExchangeSymbol(ctx context.Context, exchange, symbol string) (*domain.Instrument, error)
	SearchActive(ctx context.Context, element string, limit int)([]*domain.Instrument, error)
}
