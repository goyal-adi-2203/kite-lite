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
	developmentCurrency = "INR"
	openingBalance      = "1000000.00000000"
)

type seedAccount struct {
	externalID string
}

type seedInstrument struct {
	exchange string
	symbol   string
	name     string
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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

	if _, err := database.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 0"); err != nil {
		return fmt.Errorf("disable foreign key checks: %w", err)
	}
	defer database.ExecContext(context.Background(), "SET FOREIGN_KEY_CHECKS = 1")

	wipeTables := []string{
		"watchlist",
		"positions",
		"cash_ledger_entries",
		"executions",
		"orders",
		"instruments",
		"accounts",
	}
	for _, table := range wipeTables {
		if _, err := database.ExecContext(ctx, "TRUNCATE TABLE "+table); err != nil {
			return fmt.Errorf("wipe table %s: %w", table, err)
		}
	}

	accounts := []seedAccount{
		{externalID: "dev-account-001"},
		{externalID: "dev-account-002"},
		{externalID: "dev-account-003"},
		{externalID: "dev-account-004"},
		{externalID: "dev-account-005"},
	}

	instruments := []seedInstrument{
		{exchange: "NSE", symbol: "RELIANCE", name: "Reliance Industries Limited"},
		{exchange: "NSE", symbol: "TCS", name: "Tata Consultancy Services"},
		{exchange: "NSE", symbol: "INFY", name: "Infosys Limited"},
		{exchange: "NSE", symbol: "HDFCBANK", name: "HDFC Bank Limited"},
		{exchange: "NSE", symbol: "ICICIBANK", name: "ICICI Bank Limited"},
	}

	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}
	defer transaction.Rollback()

	accountIDs := make([]uint64, 0, len(accounts))
	for _, account := range accounts {
		result, err := transaction.ExecContext(ctx, `
			INSERT INTO accounts (external_id, currency, available_balance, status)
			VALUES (?, ?, ?, 'ACTIVE')
		`, account.externalID, developmentCurrency, openingBalance)
		if err != nil {
			return fmt.Errorf("seed account %s: %w", account.externalID, err)
		}

		accountID, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("get account ID for %s: %w", account.externalID, err)
		}
		accountIDs = append(accountIDs, uint64(accountID))
	}

	for _, instrument := range instruments {
		if _, err := transaction.ExecContext(ctx, `
			INSERT INTO instruments (exchange, symbol, name, currency, status)
			VALUES (?, ?, ?, ?, 'ACTIVE')
		`, instrument.exchange, instrument.symbol, instrument.name, developmentCurrency); err != nil {
			return fmt.Errorf("seed instrument %s/%s: %w", instrument.exchange, instrument.symbol, err)
		}
	}

	for index, accountID := range accountIDs {
		reference := fmt.Sprintf("DEV_OPENING_BALANCE_%03d", index+1)
		if _, err := transaction.ExecContext(ctx, `
			INSERT INTO cash_ledger_entries (
				account_id, order_id, execution_id, entry_type,
				amount, currency, reference_id
			)
			VALUES (?, NULL, NULL, 'OPENING_BALANCE', ?, ?, ?)
		`, accountID, openingBalance, developmentCurrency, reference); err != nil {
			return fmt.Errorf("seed opening balance for account %d: %w", accountID, err)
		}
	}

	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}

	slog.Info("development reset and seed applied",
		"accounts", len(accounts),
		"instruments", len(instruments),
	)
	return nil
}
