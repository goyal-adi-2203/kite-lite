package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	db "github.com/goyal-adi-2203/kite-lite/services/api/internal/db"
	apihttp "github.com/goyal-adi-2203/kite-lite/services/api/internal/http"
)

func main() {
	if err := run(); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	database, err := db.Connect()
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			slog.Error("close database connection", "error", err)
		}
	}()

	database.SetConnMaxLifetime(3 * time.Minute)
	database.SetMaxOpenConns(25)
	database.SetMaxIdleConns(25)

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := database.PingContext(pingCtx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}
	slog.Info("successfully connected to the database")

	// Set up the HTTP server
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           apihttp.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("starting API server", "addr", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve API: %w", err)
	}
	return nil
}
