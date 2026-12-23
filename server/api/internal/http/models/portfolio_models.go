package models

type PortfolioResponse struct {
	Portfolio PortfolioDTO `json:"portfolio"`
}

type PortfolioPositionDTO struct {
	InstrumentID uint64  `json:"instrument_id"`
	Exchange     string  `json:"exchange"`
	Symbol       string  `json:"symbol"`
	Name         *string `json:"name"`
	Currency     string  `json:"currency"`
	Quantity     string  `json:"quantity"`
	AverageCost  *string `json:"average_cost"`
}

type PortfolioDTO struct {
	Currency         string                 `json:"currency"`
	AvailableBalance string                 `json:"available_balance"`
	Positions        []PortfolioPositionDTO `json:"positions"`
}
