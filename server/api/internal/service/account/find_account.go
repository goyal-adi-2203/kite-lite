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

func (s *AccountService) FindOwnedAccountByExternalID(
	ctx context.Context,
	externalID string,
	userID uint64,
) (*domain.Account, error) {
	return s.accountRepo.FindByExternalIDAndUserID(ctx, externalID, userID)
}
