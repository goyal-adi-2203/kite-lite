package service

import (
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/auth"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/portfolio"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/trade"
)

type Services struct {
	TradingService   *trade.TradingService
	PortfolioService *portfolio.PortfolioService
	AuthService      *auth.AuthService
}
