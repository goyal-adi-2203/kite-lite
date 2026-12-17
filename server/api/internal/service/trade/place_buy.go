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

func (s *TradingService) PlaceMarketBuy(
	ctx context.Context,
	input PlaceMarketBuyInput,
) (*domain.Order, *domain.Execution, error) {
	// Input validation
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

	// Check for existing order with the same client order ID
	existing, err := s.orderRepo.FindByClientOrderID(
		ctx,
		input.AccountID,
		input.ClientOrderID,
	)
	if err == nil {
		var execution domain.Execution
		var sourceExecutionID sql.NullString
		err = tx.QueryRowContext(ctx, `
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
		if err != nil {
			return nil, nil, fmt.Errorf("find execution for existing order: %w", err)
		}
		if sourceExecutionID.Valid {
			execution.SourceExecutionId = &sourceExecutionID.String
		}
		return existing, &execution, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, fmt.Errorf("check existing order: %w", err)
	}

	// Validate account and instrument status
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

	now := time.Now().UTC()
	notional := input.Quantity.Mul(input.ExecutionPrice)

	// Lock and read the account's available balance
	var accountID uint64
	var availableBalanceValue string
	if err := tx.QueryRowContext(
		ctx,
		`SELECT id, available_balance FROM accounts WHERE id = ? FOR UPDATE`,
		input.AccountID,
	).Scan(&accountID, &availableBalanceValue); err != nil {
		return nil, nil, fmt.Errorf("lock account: %w", err)
	}
	availableBalance, err := decimal.NewFromString(strings.TrimSpace(availableBalanceValue))
	if err != nil {
		return nil, nil, fmt.Errorf("parse available balance: %w", err)
	}
	if availableBalance.LessThan(notional) {
		return nil, nil, fmt.Errorf("insufficient cash")
	}

	order := &domain.Order{
		AccountId:      input.AccountID,
		InstrumentId:   input.InstrumentID,
		ClientOrderId:  input.ClientOrderID,
		Side:           "BUY",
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

	// Create the order and execution in the database
	createdOrder, err := s.orderRepo.CreateWithExecution(
		ctx,
		tx,
		order,
		execution,
	)
	if err != nil {
		return nil, nil, err
	}

	reference := fmt.Sprintf("BUY_EXECUTION_%d", execution.Id)

	// Debit the account's cash balance by creating a cash ledger entry
	_, err = tx.ExecContext(ctx, `
		INSERT INTO cash_ledger_entries (
			account_id,
			order_id,
			execution_id,
			entry_type,
			amount,
			currency,
			reference_id
		)
		VALUES (?, ?, ?, 'BUY', ?, ?, ?)
	`, input.AccountID, createdOrder.Id, execution.Id,
		notional.Neg(), account.Currency, reference)
	if err != nil {
		return nil, nil, fmt.Errorf("debit virtual cash: %w", err)
	}

	remainingBalance := availableBalance.Sub(notional)
	_, err = tx.ExecContext(ctx, `
		UPDATE accounts
		SET available_balance = ?, updated_at = UTC_TIMESTAMP(6)
		WHERE id = ?
	`, remainingBalance, input.AccountID)
	if err != nil {
		return nil, nil, fmt.Errorf("update available balance: %w", err)
	}

	var (
		quantityString sql.NullString
		costString     sql.NullString
	)

	// Update the account's position for the instrument
	err = tx.QueryRowContext(ctx, `
		SELECT quantity, average_cost
		FROM positions
		WHERE account_id = ? AND instrument_id = ?
		FOR UPDATE
	`, input.AccountID, input.InstrumentID).Scan(
		&quantityString,
		&costString,
	)

	if errors.Is(err, sql.ErrNoRows) {
		// If no existing position, create a new position entry
		_, err = tx.ExecContext(ctx, `
			INSERT INTO positions (
				account_id,
				instrument_id,
				quantity,
				average_cost
			)
			VALUES (?, ?, ?, ?)
		`, input.AccountID, input.InstrumentID,
			input.Quantity, input.ExecutionPrice)
	} else if err != nil {
		return nil, nil, fmt.Errorf("find position: %w", err)
	} else {
		// If an existing position is found, update the quantity and average cost
		if !quantityString.Valid {
			return nil, nil, fmt.Errorf("position quantity is missing")
		}

		q, parseErr := decimal.NewFromString(quantityString.String)
		if parseErr != nil {
			return nil, nil, fmt.Errorf("parse position quantity: %w", parseErr)
		}

		var newAverageCost decimal.Decimal
		if !costString.Valid || q.IsZero() {
			newAverageCost = input.ExecutionPrice
		} else {
			c, parseErr := decimal.NewFromString(costString.String)
			if parseErr != nil {
				return nil, nil, fmt.Errorf("parse average cost: %w", parseErr)
			}

			newQuantity := input.Quantity.Add(q)
			newAverageCost = c.Mul(q).Add(input.Quantity.Mul(input.ExecutionPrice)).Div(newQuantity)
		}

		// Update the position with the new quantity and average cost
		newQuantity := input.Quantity.Add(q)
		_, err = tx.ExecContext(ctx, `
			UPDATE positions
			SET quantity = ?, average_cost = ?, updated_at = UTC_TIMESTAMP(6)
			WHERE account_id = ? AND instrument_id = ?
		`, newQuantity, newAverageCost, input.AccountID, input.InstrumentID)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("update position: %w", err)
	}

	// Commit the transaction to finalize the changes
	if err := tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf("commit transaction: %w", err)
	}

	return createdOrder, execution, nil
}
