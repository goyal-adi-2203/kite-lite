package models

import "github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"

type PortfolioResponse struct {
	Portfolio *domain.Portfolio `json:"portfolio"`
}
