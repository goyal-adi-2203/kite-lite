package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
	"github.com/shopspring/decimal"
)

type OrderRepository struct {
	db *sql.DB
}

var _ repository.OrderRepository = (*OrderRepository)(nil)

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// CreateWithExecution creates a new order along with its associated execution in a single transaction.
func (o *OrderRepository) CreateWithExecution(ctx context.Context, tx *sql.Tx, order *domain.Order, execution *domain.Execution) (*domain.Order, error) {
	const orderQuery = `
		INSERT INTO orders (
			account_id, instrument_id, client_order_id, broker_order_id,
			side, order_type, quantity, limit_price, status,
			execution_venue, submitted_at, terminal_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now().UTC()
	if order.SubmittedAt == nil {
		order.SubmittedAt = &now
	}
	if order.Status == "FILLED" {
		if order.TerminalAt == nil {
			order.TerminalAt = &now
		}
	}

	result, err := tx.ExecContext(
		ctx,
		orderQuery,
		order.AccountId,
		order.InstrumentId,
		order.ClientOrderId,
		order.BrokerOrderId,
		order.Side,
		order.OrderType,
		order.Quantity,
		order.LimitPrice,
		order.Status,
		order.ExecutionVenue,
		order.SubmittedAt,
		order.TerminalAt,
	)
	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			existing, findErr := o.findByClientOrderIDTx(ctx, tx, order.AccountId, order.ClientOrderId)
			if findErr == nil {
				var sourceExecutionID sql.NullString
				executionErr := tx.QueryRowContext(ctx, `
					SELECT id, order_id, quantity, price, executed_at, source, source_execution_id, created_at
					FROM executions
					WHERE order_id = ?
					ORDER BY id
					LIMIT 1
				`, existing.Id).Scan(
					&execution.Id,
					&execution.OrderId,
					&execution.Quantity,
					&execution.Price,
					&execution.ExecutedAt,
					&execution.Source,
					&sourceExecutionID,
					&execution.CreatedAt,
				)
				if executionErr != nil {
					return nil, fmt.Errorf("find execution for existing order: %w", executionErr)
				}
				if sourceExecutionID.Valid {
					execution.SourceExecutionId = &sourceExecutionID.String
				}
				return existing, nil
			}
		}
		return nil, fmt.Errorf("create order: %w", err)
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get created order ID: %w", err)
	}
	order.Id = uint64(orderID)

	const executionQuery = `
		INSERT INTO executions (
			order_id, quantity, price, executed_at, source, source_execution_id
		)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	executionResult, err := tx.ExecContext(
		ctx,
		executionQuery,
		order.Id,
		execution.Quantity,
		execution.Price,
		execution.ExecutedAt,
		execution.Source,
		execution.SourceExecutionId,
	)
	if err != nil {
		return nil, fmt.Errorf("create execution: %w", err)
	}

	executionID, err := executionResult.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get created execution ID: %w", err)
	}
	execution.Id = uint64(executionID)
	execution.OrderId = order.Id

	return o.findByIDTx(ctx, tx, order.Id)
}

func (o *OrderRepository) FindPageByAccountID(
	ctx context.Context,
	accountID uint64,
	limit int64,
	offset int64,
) ([]*domain.Order, error) {
	const query = `
		SELECT id, account_id, instrument_id, client_order_id, broker_order_id,
		       side, order_type, quantity, limit_price, status,
		       execution_venue, submitted_at, terminal_at, created_at, updated_at
		FROM orders
		WHERE account_id = ?
		ORDER BY created_at DESC, id DESC
		LIMIT ? OFFSET ?
	`

	rows, err := o.db.QueryContext(ctx, query, accountID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("find order page for account %d: %w", accountID, err)
	}
	defer rows.Close()

	orders := make([]*domain.Order, 0)
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("scan order for account %d: %w", accountID, err)
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate account %d orders: %w", accountID, err)
	}

	return orders, nil
}

func (o *OrderRepository) FindByID(ctx context.Context, id uint64) (*domain.Order, error) {
	const query = `
		SELECT id, account_id, instrument_id, client_order_id, broker_order_id,
		       side, order_type, quantity, limit_price, status,
		       execution_venue, submitted_at, terminal_at, created_at, updated_at
		FROM orders
		WHERE id = ?
	`

	order := &domain.Order{}
	err := scanOrderRow(o.db.QueryRowContext(ctx, query, id), order)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("order with id %d not found: %w", id, err)
	}
	if err != nil {
		return nil, fmt.Errorf("find order with id %d: %w", id, err)
	}
	return order, nil
}

func (o *OrderRepository) FindByClientOrderID(ctx context.Context, accountId uint64, clientOrderID string) (*domain.Order, error) {
	const query = `
		SELECT id, account_id, instrument_id, client_order_id, broker_order_id,
		       side, order_type, quantity, limit_price, status,
		       execution_venue, submitted_at, terminal_at, created_at, updated_at
		FROM orders
		WHERE account_id = ? AND client_order_id = ?
	`
	order := &domain.Order{}
	err := scanOrderRow(o.db.QueryRowContext(ctx, query, accountId, clientOrderID), order)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("order with client order ID %s not found: %w", clientOrderID, err)
	}
	if err != nil {
		return nil, fmt.Errorf("find order with client order ID %s: %w", clientOrderID, err)
	}
	return order, nil
}

func (o *OrderRepository) findByIDTx(ctx context.Context, tx *sql.Tx, id uint64) (*domain.Order, error) {
	const query = `
		SELECT id, account_id, instrument_id, client_order_id, broker_order_id,
		       side, order_type, quantity, limit_price, status,
		       execution_venue, submitted_at, terminal_at, created_at, updated_at
		FROM orders
		WHERE id = ?
	`
	order := &domain.Order{}
	if err := scanOrderRow(tx.QueryRowContext(ctx, query, id), order); err != nil {
		return nil, fmt.Errorf("find created order %d: %w", id, err)
	}
	return order, nil
}

func (o *OrderRepository) findByClientOrderIDTx(ctx context.Context, tx *sql.Tx, accountID uint64, clientOrderID string) (*domain.Order, error) {
	const query = `
		SELECT id, account_id, instrument_id, client_order_id, broker_order_id,
		       side, order_type, quantity, limit_price, status,
		       execution_venue, submitted_at, terminal_at, created_at, updated_at
		FROM orders
		WHERE account_id = ? AND client_order_id = ?
	`
	order := &domain.Order{}
	if err := scanOrderRow(tx.QueryRowContext(ctx, query, accountID, clientOrderID), order); err != nil {
		return nil, fmt.Errorf("find existing order %s: %w", clientOrderID, err)
	}
	return order, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanOrder(rows rowScanner) (*domain.Order, error) {
	order := &domain.Order{}
	if err := scanOrderRow(rows, order); err != nil {
		return nil, fmt.Errorf("scan order: %w", err)
	}
	return order, nil
}

func scanOrderRow(rows rowScanner, order *domain.Order) error {
	var brokerOrderID sql.NullString
	var limitPrice sql.NullString
	var submittedAt sql.NullTime
	var terminalAt sql.NullTime

	err := rows.Scan(
		&order.Id,
		&order.AccountId,
		&order.InstrumentId,
		&order.ClientOrderId,
		&brokerOrderID,
		&order.Side,
		&order.OrderType,
		&order.Quantity,
		&limitPrice,
		&order.Status,
		&order.ExecutionVenue,
		&submittedAt,
		&terminalAt,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		return err
	}

	if brokerOrderID.Valid {
		order.BrokerOrderId = &brokerOrderID.String
	}
	if limitPrice.Valid {
		value, parseErr := decimal.NewFromString(strings.TrimSpace(limitPrice.String))
		if parseErr != nil {
			return fmt.Errorf("parse limit price %q: %w", limitPrice.String, parseErr)
		}
		order.LimitPrice = &value
	}
	if submittedAt.Valid {
		order.SubmittedAt = &submittedAt.Time
	}
	if terminalAt.Valid {
		order.TerminalAt = &terminalAt.Time
	}

	return nil
}
