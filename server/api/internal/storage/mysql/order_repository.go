package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/goyal-adi-2203/kite-lite/services/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/services/api/internal/repository"
)

type OrderRepository struct {
	db *sql.DB
}

var _ repository.OrderRepository = (*OrderRepository)(nil)

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}



// Create implements [repository.OrderRepository].
func (o *OrderRepository) Create(ctx context.Context, tx *sql.Tx, order *domain.Order) (*domain.Order, error) {
	slog.Info("creating order", "account_id", order.AccountId, "instrument_id", order.InstrumentId, "order_type", order.OrderType, "quantity", order.Quantity, "limit_price", order.LimitPrice, "status", order.Status)
	var query = `
		INSERT INTO orders (account_id, instrument_id, order_type, quantity, price, status)
		VALUES (?, ?, ?, ?, ?, ?)
	`	

	_, err := tx.ExecContext(ctx, query, order.AccountId, order.InstrumentId, order.OrderType, order.Quantity, order.LimitPrice, order.Status)
	if err != nil {
		return nil, fmt.Errorf("order not created: %w", err)
	}

	var newOrder *domain.Order
	newOrder, err = o.FindByID(ctx, order.Id)
	if err != nil {
		return nil, fmt.Errorf("failed to find created order: %w", err)
	}

	slog.Info("order created", "order_id", newOrder.Id, "status", newOrder.Status)
	return newOrder, nil
}

// FindByAccountID implements [repository.OrderRepository].
func (o *OrderRepository) FindByAccountID(ctx context.Context, accountId uint64) ([]*domain.Order, error) {
	panic("unimplemented")
}

// FindByID implements [repository.OrderRepository].
func (o *OrderRepository) FindByID(ctx context.Context, id uint64) (*domain.Order, error) {
	slog.Info("finding order by id", "order_id", id)
	const query = `
		SELECT id, account_id, instrument_id, order_type, quantity, price, status, created_at, updated_at
		FROM orders
		WHERE id = ?
	`

	order := &domain.Order{}
	err := o.db.QueryRowContext(ctx, query, id).Scan(
		&order.Id,
		&order.AccountId,
		&order.InstrumentId,
		&order.OrderType,
		&order.Quantity,
		&order.LimitPrice,
		&order.Status,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order with id %d not found: %w", id, err)
		}
		return nil, fmt.Errorf("failed to find order with id %d: %w", id, err)
	}

	slog.Info("order found", "order_id", order.Id, "status", order.Status)
	return order, nil
}
