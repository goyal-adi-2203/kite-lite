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
		{"matching_orders", `SELECT COUNT(*) FROM orders WHERE client_order_id = 'verify-buy-001'`, nil},
		{"matching_executions", `SELECT COUNT(*) FROM executions WHERE order_id = (SELECT id FROM orders WHERE client_order_id = 'verify-buy-001')`, nil},
		{"matching_buy_ledgers", `
			SELECT COUNT(*)
			FROM cash_ledger_entries cle
			JOIN orders o ON o.id = cle.order_id
			WHERE o.client_order_id = 'verify-buy-001' AND cle.entry_type = 'BUY'
		`, nil},
		{"cash_balance", `SELECT COALESCE(SUM(amount), 0) FROM cash_ledger_entries WHERE account_id = 1 AND currency = 'INR'`, nil},
		{"available_balance", `SELECT available_balance FROM accounts WHERE id = 1`, nil},
		{"position", `SELECT CONCAT(quantity, '|', COALESCE(average_cost, '')) FROM positions WHERE account_id = 1 AND instrument_id = 1`, nil},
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
