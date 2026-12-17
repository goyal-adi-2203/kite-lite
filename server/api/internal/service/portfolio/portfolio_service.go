package portfolio

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

type PortfolioService struct {
	portfolioRepo repository.PortfolioRepository
}

func NewPortfolioService(portfolioRepo repository.PortfolioRepository) *PortfolioService {
	return &PortfolioService{portfolioRepo: portfolioRepo}
}

func (s *PortfolioService) GetPortfolio(ctx context.Context, accountID uint64) (*domain.Portfolio, error) {
	return s.portfolioRepo.FindByAccountID(ctx, accountID)
}
