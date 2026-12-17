package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/goyal-adi-2203/kite-lite/services/api/internal/db"
)

func main() {
	database, err := db.Connect()
	if err != nil {
		slog.Error("connect to database", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	rows, err := database.Query(`
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = DATABASE()
		ORDER BY table_name
	`)
	if err != nil {
		slog.Error("list tables", "error", err)
		os.Exit(1)
	}
	defer rows.Close()

	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			slog.Error("read table name", "error", err)
			os.Exit(1)
		}
		fmt.Println(tableName)
	}
	if err := rows.Err(); err != nil {
		slog.Error("iterate tables", "error", err)
		os.Exit(1)
	}
}
