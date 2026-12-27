package domain

import "time"

type Watchlist struct {
	Id           uint64    `db:"id"`
	AccountId    uint64    `db:"account_id"`
	InstrumentId uint64    `db:"instrument_id"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

type WatchlistItem struct {
	InstrumentID uint64
	Exchange     string
	Symbol       string
	Name         *string
	Currency     string
	Status       string
}