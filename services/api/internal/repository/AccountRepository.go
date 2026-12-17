package repository

import (
	"context"

	domain "github.com/goyal-adi-2203/kite-lite/services/api/internal/domain"
)


type AccountRepository interface {
	FindByID(ctx context.Context, id uint64) (*domain.Account, error)
}

