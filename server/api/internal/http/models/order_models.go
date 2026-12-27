package models

// OrderRequest represents the structure of an order request in the HTTP API.
type OrderRequest struct {
	InstrumentID  uint64 `json:"instrument_id"`
	Side          string `json:"side"`
	OrderType     string `json:"order_type"`
	Quantity      string `json:"quantity"`
	ClientOrderID string `json:"client_order_id"`
}

type OrderDTO struct {
    ClientOrderID string  `json:"client_order_id"`
    InstrumentID  uint64  `json:"instrument_id"`
    Side          string  `json:"side"`
    OrderType     string  `json:"order_type"`
    Quantity      string  `json:"quantity"`
    Status        string  `json:"status"`
    ExecutionVenue string `json:"execution_venue"`
}

type ExecutionDTO struct {
    Quantity   string `json:"quantity"`
    Price      string `json:"price"`
    ExecutedAt string `json:"executed_at"`
    Source     string `json:"source"`
}

// OrderResponse represents the response structure for an order, including the order details and its execution information.
type OrderResponse struct {
    Order     OrderDTO     `json:"order"`
    Execution ExecutionDTO `json:"execution"`
}

type OrderHistoryItemDTO struct {
	ClientOrderID  string  `json:"client_order_id"`
	InstrumentID   uint64  `json:"instrument_id"`
	Side           string  `json:"side"`
	OrderType      string  `json:"order_type"`
	Quantity       string  `json:"quantity"`
	LimitPrice     *string `json:"limit_price"`
	Status         string  `json:"status"`
	ExecutionVenue string  `json:"execution_venue"`
	SubmittedAt    *string `json:"submitted_at"`
	TerminalAt     *string `json:"terminal_at"`
	CreatedAt      string  `json:"created_at"`
}

type OrderHistoryPaginationDTO struct {
	Page     int64 `json:"page"`
	PageSize int64 `json:"page_size"`
	HasMore  bool  `json:"has_more"`
}

type OrderHistoryResponse struct {
	Orders     []OrderHistoryItemDTO       `json:"orders"`
	Pagination OrderHistoryPaginationDTO `json:"pagination"`
}