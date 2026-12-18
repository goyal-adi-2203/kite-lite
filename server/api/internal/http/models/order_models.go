package models

import "github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"

// OrderRequest represents the structure of an order request in the HTTP API.
type OrderRequest struct {
	InstrumentID  uint64 `json:"instrument_id"`
	Side          string `json:"side"`
	OrderType     string `json:"order_type"`
	Quantity      string `json:"quantity"`
	ClientOrderID string `json:"client_order_id"`
}


// OrderResponse represents the response structure for an order, including the order details and its execution information.
type OrderResponse struct {
	Order *domain.Order `json:"order"`
	Execution *domain.Execution `json:"execution"`
}
