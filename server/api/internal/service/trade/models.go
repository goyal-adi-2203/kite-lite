package trade

import (
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/shopspring/decimal"
)

const (
	DefaultOrderPageSize int64 = 20
	MaxOrderPageSize     int64 = 50
)


type OrderHistoryPage struct {
	Orders   []*domain.Order
	Page     int64
	PageSize int64
	HasMore  bool
}

type PlaceMarketOrderInput struct {
	AccountID      uint64
	Account        *domain.Account
	InstrumentID   uint64
	ClientOrderID  string
	Side           string
	Quantity       decimal.Decimal
	ExecutionPrice decimal.Decimal
}
