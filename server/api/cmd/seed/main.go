package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/db"
)

const (
	developmentAccountID = "dev-account-001"
	developmentCurrency  = "INR"
	developmentExchange  = "NSE"
	developmentSymbol    = "RELIANCE"
	openingBalance       = "1000000.00000000"
	openingReference     = "DEV_OPENING_BALANCE_001"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := seed(ctx); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func seed(ctx context.Context) error {
	database, err := db.Connect()
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer database.Close()

	if err := database.PingContext(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}
	defer transaction.Rollback()

	if _, err := transaction.ExecContext(ctx, `
		INSERT INTO accounts (external_id, currency, available_balance, status)
		VALUES (?, ?, ?, 'ACTIVE')
		ON DUPLICATE KEY UPDATE
			currency = VALUES(currency),
			status = 'ACTIVE'
	`, developmentAccountID, developmentCurrency, openingBalance); err != nil {
		return fmt.Errorf("seed account: %w", err)
	}

	var accountID uint64
	if err := transaction.QueryRowContext(ctx, `
		SELECT id
		FROM accounts
		WHERE external_id = ?
	`, developmentAccountID).Scan(&accountID); err != nil {
		return fmt.Errorf("find seeded account: %w", err)
	}

	instrumentName := "Reliance Industries Limited"
	if _, err := transaction.ExecContext(ctx, `
		INSERT INTO instruments (exchange, symbol, name, currency, status)
		VALUES (?, ?, ?, ?, 'ACTIVE')
		ON DUPLICATE KEY UPDATE
			name = VALUES(name),
			currency = VALUES(currency),
			status = 'ACTIVE'
	`, developmentExchange, developmentSymbol, instrumentName, developmentCurrency); err != nil {
		return fmt.Errorf("seed instrument: %w", err)
	}

	var instrumentID uint64
	if err := transaction.QueryRowContext(ctx, `
		SELECT id
		FROM instruments
		WHERE exchange = ? AND symbol = ?
	`, developmentExchange, developmentSymbol).Scan(&instrumentID); err != nil {
		return fmt.Errorf("find seeded instrument: %w", err)
	}

	if _, err := transaction.ExecContext(ctx, `
		INSERT IGNORE INTO cash_ledger_entries (
			account_id,
			order_id,
			execution_id,
			entry_type,
			amount,
			currency,
			reference_id
		)
		VALUES (?, NULL, NULL, 'OPENING_BALANCE', ?, ?, ?)
	`, accountID, openingBalance, developmentCurrency, openingReference); err != nil {
		return fmt.Errorf("seed opening balance: %w", err)
	}

	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}

	slog.Info(
		"development seed applied",
		"account_id", accountID,
		"instrument_id", instrumentID,
		"instrument", developmentExchange+"/"+developmentSymbol,
	)
	return nil
}
