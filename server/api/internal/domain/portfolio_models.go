package domain

import (
	"github.com/shopspring/decimal"
)

type PortfolioPosition struct {
	InstrumentID uint64
	Exchange     string
	Symbol       string
	Name         *string
	Currency     string
	Quantity     decimal.Decimal
	AverageCost  *decimal.Decimal
}

type Portfolio struct {
	AccountID        uint64
	Currency         string
	AvailableBalance decimal.Decimal
	Positions        []PortfolioPosition
}
