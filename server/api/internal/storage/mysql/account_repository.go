package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
	"github.com/shopspring/decimal"
)

type AccountRepository struct {
	db *sql.DB
}

var _ repository.AccountRepository = (*AccountRepository)(nil)

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// FindByID implements [repository.AccountRepository].
func (a *AccountRepository) FindByID(ctx context.Context, id uint64) (*domain.Account, error) {
	const query = `
		SELECT id, external_id, currency, available_balance, status, created_at, updated_at
		FROM accounts
		WHERE id = ?
	`

	account := &domain.Account{}
	var balanceValue string
	err := a.db.QueryRowContext(ctx, query, id).Scan(
		&account.Id,
		&account.ExternalId,
		&account.Currency,
		&balanceValue,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("account with id %d: %w", id, domain.AccountNotFoundError{ID: id})
	}

	if err != nil {
		return nil, fmt.Errorf("failed to find account with id %d: %w", id, err)
	}

	balance, err := decimal.NewFromString(strings.TrimSpace(balanceValue))
	if err != nil {
		return nil, fmt.Errorf("parse available balance for account %d: %w", id, err)
	}
	account.AvailableBalance = balance

	return account, nil
}
