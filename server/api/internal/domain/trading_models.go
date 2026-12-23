package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type Account struct {
	ID               uint64          `db:"id"`
	UserID           uint64          `db:"user_id"`
	ExternalID       string          `db:"external_id"`
	Currency         string          `db:"currency"`
	AvailableBalance decimal.Decimal `db:"available_balance"`
	Status           string          `db:"status"`
	CreatedAt        time.Time       `db:"created_at"`
	UpdatedAt        time.Time       `db:"updated_at"`
}

type Instrument struct {
	Id        uint64    `db:"id"`
	Exchange  string    `db:"exchange"`
	Symbol    string    `db:"symbol"`
	Name      *string   `db:"name"`
	Currency  string    `db:"currency"`
	Status    string    `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type Order struct {
	Id             uint64           `db:"id"`
	AccountId      uint64           `db:"account_id" json:"-"`
	ClientOrderId  string           `db:"client_order_id"`
	BrokerOrderId  *string          `db:"broker_order_id"`
	InstrumentId   uint64           `db:"instrument_id"`
	Side           string           `db:"side"`
	OrderType      string           `db:"order_type"`
	Quantity       decimal.Decimal  `db:"quantity"`
	LimitPrice     *decimal.Decimal `db:"limit_price"`
	Status         string           `db:"status"`
	ExecutionVenue string           `db:"execution_venue"`
	SubmittedAt    *time.Time       `db:"submitted_at"`
	TerminalAt     *time.Time       `db:"terminal_at"`
	CreatedAt      time.Time        `db:"created_at"`
	UpdatedAt      time.Time        `db:"updated_at"`
}

type Execution struct {
	Id                uint64          `db:"id"`
	OrderId           uint64          `db:"order_id"`
	Quantity          decimal.Decimal `db:"quantity"`
	Price             decimal.Decimal `db:"price"`
	ExecutedAt        time.Time       `db:"executed_at"`
	Source            string          `db:"source"`
	SourceExecutionId *string         `db:"source_execution_id"`
	CreatedAt         time.Time       `db:"created_at"`
}

type CashLedgerEntry struct {
	Id          uint64          `db:"id"`
	AccountId   uint64          `db:"account_id"`
	OrderId     *uint64         `db:"order_id"`
	ExecutionId *uint64         `db:"execution_id"`
	EntryType   string          `db:"entry_type"`
	Amount      decimal.Decimal `db:"amount"`
	Currency    string          `db:"currency"`
	ReferenceId *string         `db:"reference_id"`
	CreatedAt   time.Time       `db:"created_at"`
}

type Position struct {
	Id           uint64           `db:"id"`
	AccountId    uint64           `db:"account_id"`
	InstrumentId uint64           `db:"instrument_id"`
	Quantity     decimal.Decimal  `db:"quantity"`
	AverageCost  *decimal.Decimal `db:"average_cost"`
	UpdatedAt    time.Time        `db:"updated_at"`
}

type Watchlist struct {
	Id           uint64    `db:"id"`
	AccountId    uint64    `db:"account_id"`
	InstrumentId uint64    `db:"instrument_id"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}
