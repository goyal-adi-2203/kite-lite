package models

import "github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"

// OrderResponse represents the response structure for an order, including the order details and its execution information.
type OrderResponse struct {
	Order *domain.Order `json:"order"`
	Execution *domain.Execution `json:"execution"`
}
