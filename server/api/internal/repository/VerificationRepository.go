package repository

import (
	"context"
	"database/sql"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

type VerificationRepository interface {
	Create(ctx context.Context, code *domain.VerificationCode) error
	FindActive(
		ctx context.Context,
		userID uint64,
		purpose string,
	) (*domain.VerificationCode, error)
	IncrementAttempts(ctx context.Context, id uint64) error
	Invalidate(ctx context.Context, id uint64) error
	InvalidateTx(ctx context.Context, tx *sql.Tx, id uint64) error
}
