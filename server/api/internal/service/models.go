package service

import (
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/account"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/auth"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/instrument"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/portfolio"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/trade"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/watchlist"
)

type Services struct {
	TradingService    *trade.TradingService
	PortfolioService  *portfolio.PortfolioService
	AccountService    *account.AccountService
	AuthService       *auth.AuthService
	InstrumentService *instrument.InstrumentService
	WatchlistService  *watchlist.WatchlistService
}
