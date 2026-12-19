package account

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)


func (s *AccountService) FindByUserID(
	ctx context.Context,
	userID uint64,
) ([]*domain.Account, error) {
	return s.accountRepo.FindByUserID(ctx, userID)
}


func (s *AccountService) FindOwnedAccount(
	ctx context.Context,
	accountID uint64,
	userID uint64,
) (*domain.Account, error) {
	return s.accountRepo.FindByIDAndUserID(ctx, accountID, userID)
}
