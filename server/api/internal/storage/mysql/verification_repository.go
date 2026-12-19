package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

type VerificationRepository struct {
	db *sql.DB
}

var _ repository.VerificationRepository = (*VerificationRepository)(nil)

func NewVerificationRepository(db *sql.DB) *VerificationRepository {
	return &VerificationRepository{db: db}
}

// Create implements [repository.VerificationRepository].
func (v *VerificationRepository) Create(ctx context.Context, code *domain.VerificationCode) error {
	if code == nil {
		return fmt.Errorf("code is required")
	}

	const query = `
		INSERT INTO verification_codes (user_id, code_hash, purpose, expires_at, attempts)
		VALUES (?, ?, ?, ?, ?)
	`

	_, err := v.db.ExecContext(
		ctx,
		query,
		code.UserID,
		code.CodeHash,
		code.Purpose,
		code.ExpiresAt,
		code.Attempts,
	)

	if err != nil {
		return fmt.Errorf("create verification code: %w", err)
	}

	return nil
}

// FindActive implements [repository.VerificationRepository].
func (v *VerificationRepository) FindActive(ctx context.Context, userID uint64, purpose string) (*domain.VerificationCode, error) {
	const query = `
		SELECT id, user_id, purpose, code_hash, attempts,
			   expires_at, used_at, created_at
		FROM verification_codes
		WHERE user_id = ?
		  AND purpose = ?
		  AND used_at IS NULL
		  AND expires_at > UTC_TIMESTAMP(6)
		ORDER BY created_at DESC
		LIMIT 1
	`
	code := &domain.VerificationCode{}
	var usedAt sql.NullTime
	err := v.db.QueryRowContext(ctx, query, userID, purpose).Scan(
		&code.ID,
		&code.UserID,
		&code.Purpose,
		&code.CodeHash,
		&code.Attempts,
		&code.ExpiresAt,
		&usedAt,
		&code.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("find active verification code for user %d and purpose %q: %w", userID, purpose, err)
	}

	if err != nil {
		return nil, fmt.Errorf("find active verification code for user %d and purpose %q: %w", userID, purpose, err)
	}

	if usedAt.Valid {
		value := usedAt.Time
		code.UsedAt = &value
	}

	return code, nil
}

// IncrementAttempts implements [repository.VerificationRepository].
func (v *VerificationRepository) IncrementAttempts(ctx context.Context, id uint64) error {
	const query = `
		UPDATE verification_codes
		SET attempts = attempts + 1
		WHERE id = ?
	`

	result, err := v.db.ExecContext(
		ctx,
		query,
		id,
	)
	if err != nil {
		return fmt.Errorf("update attempt: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get update attempts affected rows: %w", err)
	}

	if affected != 1 {
		return fmt.Errorf("verification code %d has no rows available to increment attempts", id)
	}

	return nil
}

// Invalidate implements [repository.VerificationRepository].
func (v *VerificationRepository) Invalidate(ctx context.Context, id uint64) error {
	const query = `
		UPDATE verification_codes
		SET used_at = ?
		WHERE id = ?
		  AND used_at IS NULL
	`

	now := time.Now().UTC()
	result, err := v.db.ExecContext(
		ctx,
		query,
		now,
		id,
	)

	if err != nil {
		return fmt.Errorf("update used_at: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get update used_at affected rows: %w", err)
	}

	if affected != 1 {
		return fmt.Errorf("verification code %d has no rows available to invalidate", id)
	}

	return nil
}

func (v *VerificationRepository) InvalidateTx(ctx context.Context, tx *sql.Tx, id uint64) error {
	result, err := tx.ExecContext(ctx, `
		UPDATE verification_codes
		SET used_at = UTC_TIMESTAMP(6)
		WHERE id = ? AND used_at IS NULL
	`, id)
	if err != nil {
		return fmt.Errorf("invalidate verification code: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get invalidation affected rows: %w", err)
	}
	if affected != 1 {
		return fmt.Errorf("verification code %d has no rows available to invalidate", id)
	}
	return nil
}
