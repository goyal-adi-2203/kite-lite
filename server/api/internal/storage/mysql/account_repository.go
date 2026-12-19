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
		SELECT id, user_id, external_id, currency, available_balance, status, created_at, updated_at
		FROM accounts
		WHERE id = ?
	`

	account := &domain.Account{}
	var balanceValue string
	err := a.db.QueryRowContext(ctx, query, id).Scan(
		&account.ID,
		&account.UserID,
		&account.ExternalID,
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


// FindByIDAndUserID implements [repository.AccountRepository].
func (a *AccountRepository) FindByIDAndUserID(
	ctx context.Context,
	accountID uint64,
	userID uint64,
) (*domain.Account, error) {
    const query = `
        SELECT id, user_id, external_id, currency,
               available_balance, status, created_at, updated_at
        FROM accounts
        WHERE id = ? AND user_id = ?
    `

	account := &domain.Account{}
	var balanceValue string

	err := a.db.QueryRowContext(ctx, query, accountID, userID).Scan(
        &account.ID,
        &account.UserID,
        &account.ExternalID,
        &account.Currency,
        &balanceValue,
        &account.Status,
        &account.CreatedAt,
        &account.UpdatedAt,
    )

    if errors.Is(err, sql.ErrNoRows) {
        return nil, fmt.Errorf(
            "account %d does not belong to user %d: %w",
            accountID,
            userID,
            domain.ErrAccountNotFound,
        )
    }
    if err != nil {
        return nil, fmt.Errorf("find owned account: %w", err)
    }

    balance, err := decimal.NewFromString(strings.TrimSpace(balanceValue))
    if err != nil {
        return nil, fmt.Errorf("parse account balance: %w", err)
    }
    account.AvailableBalance = balance
    return account, nil
}

