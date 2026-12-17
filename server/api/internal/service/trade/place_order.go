package trade

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/shopspring/decimal"
)

func (s *TradingService) PlaceMarketOrder(
	ctx context.Context,
	input PlaceMarketOrderInput,
) (*domain.Order, *domain.Execution, error) {
	input.Side = strings.ToUpper(strings.TrimSpace(input.Side))
	if input.Side != "BUY" && input.Side != "SELL" {
		return nil, nil, fmt.Errorf("side must be BUY or SELL")
	}
	if strings.TrimSpace(input.ClientOrderID) == "" {
		return nil, nil, fmt.Errorf("client order ID is required")
	}
	if input.Quantity.LessThanOrEqual(decimal.Zero) {
		return nil, nil, fmt.Errorf("quantity must be greater than zero")
	}
	if input.ExecutionPrice.LessThanOrEqual(decimal.Zero) {
		return nil, nil, fmt.Errorf("execution price must be greater than zero")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	existing, err := s.orderRepo.FindByClientOrderID(ctx, input.AccountID, input.ClientOrderID)
	if err == nil {
		execution, err := s.findExecution(ctx, tx, existing.Id)
		if err != nil {
			return nil, nil, err
		}
		return existing, execution, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, fmt.Errorf("check existing order: %w", err)
	}

	account, err := s.accountRepo.FindByID(ctx, input.AccountID)
	if err != nil {
		return nil, nil, err
	}
	if account.Status != "ACTIVE" {
		return nil, nil, fmt.Errorf("account %d is not active", input.AccountID)
	}

	instrument, err := s.instrumentRepo.FindByID(ctx, input.InstrumentID)
	if err != nil {
		return nil, nil, err
	}
	if instrument.Status != "ACTIVE" {
		return nil, nil, fmt.Errorf("instrument %d is not active", input.InstrumentID)
	}

	notional := input.Quantity.Mul(input.ExecutionPrice)
	now := time.Now().UTC()

	var availableBalance decimal.Decimal
	var availableBalanceValue string
	if err := tx.QueryRowContext(ctx, `
		SELECT available_balance
		FROM accounts
		WHERE id = ?
		FOR UPDATE
	`, input.AccountID).Scan(&availableBalanceValue); err != nil {
		return nil, nil, fmt.Errorf("lock account: %w", err)
	}
	availableBalance, err = decimal.NewFromString(strings.TrimSpace(availableBalanceValue))
	if err != nil {
		return nil, nil, fmt.Errorf("parse available balance: %w", err)
	}

	var positionQuantity decimal.Decimal
	var averageCost *decimal.Decimal
	var positionFound bool

	var quantityValue sql.NullString
	var costValue sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT quantity, average_cost
		FROM positions
		WHERE account_id = ? AND instrument_id = ?
		FOR UPDATE
	`, input.AccountID, input.InstrumentID).Scan(&quantityValue, &costValue)
	if err == nil {
		positionFound = true
		if !quantityValue.Valid {
			return nil, nil, fmt.Errorf("position quantity is missing")
		}
		positionQuantity, err = decimal.NewFromString(quantityValue.String)
		if err != nil {
			return nil, nil, fmt.Errorf("parse position quantity: %w", err)
		}
		if costValue.Valid {
			cost, parseErr := decimal.NewFromString(costValue.String)
			if parseErr != nil {
				return nil, nil, fmt.Errorf("parse average cost: %w", parseErr)
			}
			averageCost = &cost
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, fmt.Errorf("find position: %w", err)
	}

	if input.Side == "BUY" {
		if availableBalance.LessThan(notional) {
			return nil, nil, fmt.Errorf("insufficient cash")
		}
	} else if !positionFound || positionQuantity.LessThan(input.Quantity) {
		return nil, nil, fmt.Errorf("insufficient position")
	}

	order := &domain.Order{
		AccountId:      input.AccountID,
		InstrumentId:   input.InstrumentID,
		ClientOrderId:  input.ClientOrderID,
		Side:           input.Side,
		OrderType:      "MARKET",
		Quantity:       input.Quantity,
		Status:         "FILLED",
		ExecutionVenue: "SIMULATED",
		SubmittedAt:    &now,
		TerminalAt:     &now,
	}
	execution := &domain.Execution{
		Quantity:   input.Quantity,
		Price:      input.ExecutionPrice,
		ExecutedAt: now,
		Source:     "SIMULATED",
	}

	createdOrder, err := s.orderRepo.CreateWithExecution(ctx, tx, order, execution)
	if err != nil {
		return nil, nil, err
	}

	if input.Side == "BUY" {
		if err := s.applyBuy(
			ctx, tx, input, account.Currency, createdOrder,
			execution, notional, availableBalance,
			positionFound, positionQuantity, averageCost,
		); err != nil {
			return nil, nil, err
		}
	} else {
		if err := s.applySell(
			ctx, tx, input, account.Currency, createdOrder,
			execution, notional, availableBalance, positionQuantity,
		); err != nil {
			return nil, nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf("commit transaction: %w", err)
	}

	return createdOrder, execution, nil
}

func (s *TradingService) findExecution(
	ctx context.Context,
	tx *sql.Tx,
	orderID uint64,
) (*domain.Execution, error) {
	var execution domain.Execution
	var sourceExecutionID sql.NullString

	err := tx.QueryRowContext(ctx, `
		SELECT id, order_id, quantity, price, executed_at, source, source_execution_id, created_at
		FROM executions
		WHERE order_id = ?
		ORDER BY id
		LIMIT 1
	`, orderID).Scan(
		&execution.Id,
		&execution.OrderId,
		&execution.Quantity,
		&execution.Price,
		&execution.ExecutedAt,
		&execution.Source,
		&sourceExecutionID,
		&execution.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("find execution for existing order: %w", err)
	}
	if sourceExecutionID.Valid {
		execution.SourceExecutionId = &sourceExecutionID.String
	}
	return &execution, nil
}

func (s *TradingService) applyBuy(
	ctx context.Context,
	tx *sql.Tx,
	input PlaceMarketOrderInput,
	currency string,
	order *domain.Order,
	execution *domain.Execution,
	notional decimal.Decimal,
	availableBalance decimal.Decimal,
	positionFound bool,
	positionQuantity decimal.Decimal,
	averageCost *decimal.Decimal,
) error {
	reference := fmt.Sprintf("BUY_EXECUTION_%d", execution.Id)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO cash_ledger_entries (
			account_id, order_id, execution_id, entry_type,
			amount, currency, reference_id
		)
		VALUES (?, ?, ?, 'BUY', ?, ?, ?)
	`, input.AccountID, order.Id, execution.Id,
		notional.Neg(), currency, reference); err != nil {
		return fmt.Errorf("debit virtual cash: %w", err)
	}

	remainingBalance := availableBalance.Sub(notional)
	if _, err := tx.ExecContext(ctx, `
		UPDATE accounts
		SET available_balance = ?, updated_at = UTC_TIMESTAMP(6)
		WHERE id = ?
	`, remainingBalance, input.AccountID); err != nil {
		return fmt.Errorf("update available balance: %w", err)
	}

	if !positionFound {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO positions (account_id, instrument_id, quantity, average_cost)
			VALUES (?, ?, ?, ?)
		`, input.AccountID, input.InstrumentID, input.Quantity, input.ExecutionPrice); err != nil {
			return fmt.Errorf("create position: %w", err)
		}
		return nil
	}

	newQuantity := positionQuantity.Add(input.Quantity)
	newAverageCost := input.ExecutionPrice
	if averageCost != nil && !positionQuantity.IsZero() {
		newAverageCost = averageCost.Mul(positionQuantity).
			Add(input.Quantity.Mul(input.ExecutionPrice)).
			Div(newQuantity)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE positions
		SET quantity = ?, average_cost = ?, updated_at = UTC_TIMESTAMP(6)
		WHERE account_id = ? AND instrument_id = ?
	`, newQuantity, newAverageCost, input.AccountID, input.InstrumentID); err != nil {
		return fmt.Errorf("update position: %w", err)
	}
	return nil
}

func (s *TradingService) applySell(
	ctx context.Context,
	tx *sql.Tx,
	input PlaceMarketOrderInput,
	currency string,
	order *domain.Order,
	execution *domain.Execution,
	notional decimal.Decimal,
	availableBalance decimal.Decimal,
	positionQuantity decimal.Decimal,
) error {
	reference := fmt.Sprintf("SELL_EXECUTION_%d", execution.Id)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO cash_ledger_entries (
			account_id, order_id, execution_id, entry_type,
			amount, currency, reference_id
		)
		VALUES (?, ?, ?, 'SELL', ?, ?, ?)
	`, input.AccountID, order.Id, execution.Id,
		notional, currency, reference); err != nil {
		return fmt.Errorf("credit virtual cash: %w", err)
	}

	remainingBalance := availableBalance.Add(notional)
	if _, err := tx.ExecContext(ctx, `
		UPDATE accounts
		SET available_balance = ?, updated_at = UTC_TIMESTAMP(6)
		WHERE id = ?
	`, remainingBalance, input.AccountID); err != nil {
		return fmt.Errorf("update available balance: %w", err)
	}

	remainingQuantity := positionQuantity.Sub(input.Quantity)
	if remainingQuantity.IsZero() {
		if _, err := tx.ExecContext(ctx, `
			UPDATE positions
			SET quantity = 0, average_cost = NULL, updated_at = UTC_TIMESTAMP(6)
			WHERE account_id = ? AND instrument_id = ?
		`, input.AccountID, input.InstrumentID); err != nil {
			return fmt.Errorf("close position: %w", err)
		}
		return nil
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE positions
		SET quantity = ?, updated_at = UTC_TIMESTAMP(6)
		WHERE account_id = ? AND instrument_id = ?
	`, remainingQuantity, input.AccountID, input.InstrumentID); err != nil {
		return fmt.Errorf("update position: %w", err)
	}
	return nil
}
