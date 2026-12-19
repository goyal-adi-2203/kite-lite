package portfolio

import (
	"database/sql"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

type PortfolioService struct {
	db            *sql.DB
	portfolioRepo repository.PortfolioRepository
}

func NewPortfolioService(
	database *sql.DB,
	portfolioRepo repository.PortfolioRepository,
) *PortfolioService {
	return &PortfolioService{
		db:            database,
		portfolioRepo: portfolioRepo,
	}
}
