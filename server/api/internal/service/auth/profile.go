package auth

import (
	"context"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

func (s *AuthService) GetUserByID(ctx context.Context, userID uint64) (*domain.User, error) {
	return s.userRepo.FindByID(ctx, userID)
}