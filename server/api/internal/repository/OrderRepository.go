package repository

import (
	"context"
	"database/sql"

	domain "github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

type OrderRepository interface {
	CreateWithExecution(
		ctx context.Context, 
		tx *sql.Tx, 
		order *domain.Order,
		execution *domain.Execution,
	) (*domain.Order, error)
	FindByID(ctx context.Context, id uint64) (*domain.Order, error)
	FindPageByAccountID(
		ctx context.Context,
		accountId uint64,
		limit int64,
		offset int64,
	) ([]*domain.Order, error)
	FindByClientOrderID(
		ctx context.Context,
		accountId uint64,
		clientOrderID string,
	) (*domain.Order, error)
}