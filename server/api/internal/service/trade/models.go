package trade

import "github.com/shopspring/decimal"

type PlaceMarketBuyInput struct {
	AccountID      uint64
	InstrumentID   uint64
	ClientOrderID  string
	Quantity       decimal.Decimal
	ExecutionPrice decimal.Decimal
}
