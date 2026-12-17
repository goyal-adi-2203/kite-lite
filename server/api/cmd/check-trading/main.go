package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/db"
)

func main() {
	database, err := db.Connect()
	if err != nil {
		slog.Error("connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	rows := []struct {
		label string
		query string
		args  []any
	}{
		{"accounts", `SELECT COUNT(*) FROM accounts`, nil},
		{"instruments", `SELECT COUNT(*) FROM instruments`, nil},
		{"opening_ledgers", `SELECT COUNT(*) FROM cash_ledger_entries WHERE entry_type = 'OPENING_BALANCE'`, nil},
		{"orders", `SELECT COUNT(*) FROM orders`, nil},
		{"executions", `SELECT COUNT(*) FROM executions`, nil},
		{"positions", `SELECT COUNT(*) FROM positions`, nil},
		{"account_1_available_balance", `SELECT available_balance FROM accounts WHERE id = 1`, nil},
		{"account_1_position", `SELECT CONCAT(quantity, '|', COALESCE(average_cost, '')) FROM positions WHERE account_id = 1 AND instrument_id = 1`, nil},
		{"buy_orders", `SELECT COUNT(*) FROM orders WHERE account_id = 1 AND side = 'BUY'`, nil},
		{"sell_orders", `SELECT COUNT(*) FROM orders WHERE account_id = 1 AND side = 'SELL'`, nil},
	}

	for _, row := range rows {
		var value string
		if err := database.QueryRow(row.query, row.args...).Scan(&value); err != nil {
			slog.Error("verify trading state", "label", row.label, "error", err)
			os.Exit(1)
		}
		fmt.Printf("%s=%v\n", row.label, value)
	}
}
