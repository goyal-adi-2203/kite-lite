package trade

import (
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/shopspring/decimal"
)

type PlaceMarketOrderInput struct {
	AccountID      uint64
	Account        *domain.Account
	InstrumentID   uint64
	ClientOrderID  string
	Side           string
	Quantity       decimal.Decimal
	ExecutionPrice decimal.Decimal
}
