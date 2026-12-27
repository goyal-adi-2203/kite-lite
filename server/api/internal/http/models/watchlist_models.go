package models

type AddWatchlistItemRequest struct {
	InstrumentID uint64 `json:"instrument_id"`
}

type WatchlistItemDTO struct {
	InstrumentID uint64  `json:"instrument_id"`
	Exchange     string  `json:"exchange"`
	Symbol       string  `json:"symbol"`
	Name         *string `json:"name"`
	Currency     string  `json:"currency"`
	Status       string  `json:"status"`
}

type WatchlistResponse struct {
	Watchlist []WatchlistItemDTO `json:"watchlist"`
}