package account

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

type AccountService struct {
	accountRepo repository.AccountRepository
}

func NewAccountService(accountRepo repository.AccountRepository) *AccountService {
	return &AccountService{accountRepo: accountRepo}
}

func (s *AccountService) FindByID(ctx context.Context, accountID uint64) (*domain.Account, error) {
	return s.accountRepo.FindByID(ctx, accountID)
}

func (s *AccountService) FindOwnedAccount(
	ctx context.Context,
	accountID uint64,
	userID uint64,
) (*domain.Account, error) {
	return s.accountRepo.FindByIDAndUserID(ctx, accountID, userID)
}
