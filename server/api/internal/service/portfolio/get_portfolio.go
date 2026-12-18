package portfolio

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

func (s *PortfolioService) GetPortfolio(ctx context.Context, accountID uint64) (*domain.Portfolio, error) {
	return s.portfolioRepo.FindByAccountID(ctx, accountID)
}
