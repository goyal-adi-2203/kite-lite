package models

// OrderRequest represents the structure of an order request in the HTTP API.
type OrderRequest struct {
	InstrumentID  uint64 `json:"instrument_id"`
	Side          string `json:"side"`
	OrderType     string `json:"order_type"`
	Quantity      string `json:"quantity"`
	ClientOrderID string `json:"client_order_id"`
}
