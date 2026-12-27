package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	db "github.com/goyal-adi-2203/kite-lite/server/api/internal/db"
	apihttp "github.com/goyal-adi-2203/kite-lite/server/api/internal/http"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/account"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/auth"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/email"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/instrument"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/portfolio"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/trade"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/watchlist"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/storage/mysql"
)

func main() {
	if err := run(); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Connect to the database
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

	// Init the repositories
	accountRepo := mysql.NewAccountRepository(database)
	instrumentRepo := mysql.NewInstrumentRepository(database)
	orderRepo := mysql.NewOrderRepository(database)
	portfolioRepo := mysql.NewPortfolioRepository(database)
	userRepo := mysql.NewUserRepository(database)
	sessionRepo := mysql.NewSessionRepository(database)
	verificationRepo := mysql.NewVerificationRepository(database)
	watchlistRepo := mysql.NewWatchlistRepository(database)
	slog.Info("repositories initialized")

	// Init the services
	tradingService := trade.NewTradingService(database, orderRepo, instrumentRepo)
	portfolioService := portfolio.NewPortfolioService(database, portfolioRepo)
	accountService := account.NewAccountService(accountRepo)
	instrumentService := instrument.NewInstrumentService(database, instrumentRepo)
	watchlistService := watchlist.NewWatchlistService(watchlistRepo)

	emailService, err := email.NewSMTPEmailService()
	if err != nil {
		return fmt.Errorf("Init email service")
	}

	authService := auth.NewAuthService(
		database,
		userRepo,
		sessionRepo,
		verificationRepo,
		emailService,
	)
	slog.Info("services initialized")

	// Set up the HTTP server
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	services := service.Services{
		TradingService:    tradingService,
		PortfolioService:  portfolioService,
		AccountService:    accountService,
		AuthService:       authService,
		InstrumentService: instrumentService,
		WatchlistService:  watchlistService,
	}

	handler, err := apihttp.NewHandler(&services)
	if err != nil {
		return fmt.Errorf("create API handler: %w", err)
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           middleware.CORS(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("starting API server", "addr", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve API: %w", err)
	}
	return nil
}
