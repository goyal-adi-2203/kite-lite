package trade

import "github.com/shopspring/decimal"

type PlaceMarketOrderInput struct {
	AccountID      uint64
	InstrumentID   uint64
	ClientOrderID  string
	Side           string
	Quantity       decimal.Decimal
	ExecutionPrice decimal.Decimal
}
