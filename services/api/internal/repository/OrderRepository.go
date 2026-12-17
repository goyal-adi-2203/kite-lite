package repository

import (
	"context"
	"database/sql"

	domain "github.com/goyal-adi-2203/kite-lite/services/api/internal/domain"
)

type OrderRepository interface {
	Create(ctx context.Context, tx *sql.Tx, order *domain.Order) (*domain.Order, error)
	FindByID(ctx context.Context, id uint64) (*domain.Order, error)
	FindByAccountID(ctx context.Context, accountId uint64) ([]*domain.Order, error)
}