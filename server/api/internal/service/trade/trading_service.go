package trade

import (
	"database/sql"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

type TradingService struct {
	db             *sql.DB
	orderRepo      repository.OrderRepository
	instrumentRepo repository.InstrumentRepository
}

func NewTradingService(
	database *sql.DB,
	orderRepo repository.OrderRepository,
	instrumentRepo repository.InstrumentRepository,
) *TradingService {
	return &TradingService{
		db:             database,
		orderRepo:      orderRepo,
		instrumentRepo: instrumentRepo,
	}
}
