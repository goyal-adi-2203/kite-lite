package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/services/api/internal/db"
)

func main() {
	if err := run(); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	migrationPath := "services/api/migrations/"
	database, err := db.Connect()
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer database.Close()

	if _, err := database.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			name VARCHAR(255) NOT NULL,
			applied_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
			PRIMARY KEY (name)
		) ENGINE=InnoDB
	`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	var migrationFiles []string
	err = filepath.Walk(migrationPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".sql") {
			migrationFiles = append(migrationFiles, path)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("walk migration directory: %w", err)
	}

	for _, migrationFile := range migrationFiles {
		slog.Info("applying migration", "file", migrationFile)
		if err := applyMigration(database, migrationFile); err != nil {
			return fmt.Errorf("apply migration %s: %w", migrationFile, err)
		}
	}

	slog.Info("all migrations applied successfully")
	return nil
}

func applyMigration(database *sql.DB, migrationPath string) error {
	migrationName := filepath.Base(migrationPath)
	var existingCount int
	if err := database.QueryRow(
		"SELECT COUNT(*) FROM schema_migrations WHERE name = ?",
		migrationName,
	).Scan(&existingCount); err != nil {
		return fmt.Errorf("check migration status: %w", err)
	}
	if existingCount > 0 {
		slog.Info("migration already applied", "file", migrationPath)
		return nil
	}

	if migrationName == "001_trading_core.sql" {
		requiredTables := []string{"accounts", "instruments", "orders", "executions", "cash_ledger_entries", "positions"}
		installedTables := 0
		for _, tableName := range requiredTables {
			var count int
			if err := database.QueryRow(`
				SELECT COUNT(*)
				FROM information_schema.tables
				WHERE table_schema = DATABASE() AND table_name = ?
			`, tableName).Scan(&count); err != nil {
				return fmt.Errorf("check table %s: %w", tableName, err)
			}
			installedTables += count
		}
		if installedTables == len(requiredTables) {
			if _, err := database.Exec(
				"INSERT INTO schema_migrations (name) VALUES (?)",
				migrationName,
			); err != nil {
				return fmt.Errorf("record migration: %w", err)
			}
			slog.Info("existing core schema recorded as applied", "file", migrationPath)
			return nil
		}
		if installedTables > 0 {
			return fmt.Errorf("core schema is partially installed (%d of %d tables); resolve it before rerunning", installedTables, len(requiredTables))
		}
	}

	data, err := os.ReadFile(migrationPath)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", filepath.Clean(migrationPath), err)
	}

	transaction, err := database.Begin()
	slog.Info("applying migration", "file", migrationPath)
	if err != nil {
		return fmt.Errorf("begin migration: %w", err)
	}
	defer transaction.Rollback()

	for _, statement := range strings.Split(string(data), ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := transaction.Exec(statement); err != nil {
			return fmt.Errorf("execute migration statement: %w", err)
		}

		slog.Info("executed migration statement", "statement", statement)
	}

	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}

	if _, err := database.Exec(
		"INSERT INTO schema_migrations (name) VALUES (?)",
		migrationName,
	); err != nil {
		return fmt.Errorf("record migration: %w", err)
	}

	slog.Info("migration applied", "file", migrationPath)
	return nil
}
