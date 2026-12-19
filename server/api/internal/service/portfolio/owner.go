package portfolio

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

func (s *PortfolioService) FindOwnedAccount(
	ctx context.Context,
	accountID uint64,
	userID uint64,
) (*domain.Account, error) {
	return s.accountRepo.FindByIDAndUserID(ctx, accountID, userID)
}