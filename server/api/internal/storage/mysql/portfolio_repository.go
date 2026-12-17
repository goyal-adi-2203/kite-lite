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

type PortfolioRepository struct {
	db *sql.DB
}

var _ repository.PortfolioRepository = (*PortfolioRepository)(nil)

func NewPortfolioRepository(database *sql.DB) *PortfolioRepository {
	return &PortfolioRepository{db: database}
}

func (r *PortfolioRepository) FindByAccountID(ctx context.Context, accountID uint64) (*domain.Portfolio, error) {
	account := &domain.Portfolio{}
	var balanceValue string

	err := r.db.QueryRowContext(ctx, `
		SELECT id, currency, available_balance
		FROM accounts
		WHERE id = ?
	`, accountID).Scan(&account.AccountID, &account.Currency, &balanceValue)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("account %d: %w", accountID, domain.AccountNotFoundError{ID: accountID})
	}
	if err != nil {
		return nil, fmt.Errorf("find portfolio account %d: %w", accountID, err)
	}

	balance, err := decimal.NewFromString(strings.TrimSpace(balanceValue))
	if err != nil {
		return nil, fmt.Errorf("parse portfolio balance: %w", err)
	}
	account.AvailableBalance = balance

	rows, err := r.db.QueryContext(ctx, `
		SELECT p.instrument_id, i.exchange, i.symbol, i.name, i.currency,
		       p.quantity, p.average_cost
		FROM positions p
		JOIN instruments i ON i.id = p.instrument_id
		WHERE p.account_id = ? AND p.quantity <> 0
		ORDER BY i.exchange, i.symbol
	`, accountID)
	if err != nil {
		return nil, fmt.Errorf("find portfolio positions: %w", err)
	}
	defer rows.Close()

	account.Positions = make([]domain.PortfolioPosition, 0)
	for rows.Next() {
		var position domain.PortfolioPosition
		var name sql.NullString
		var quantityValue string
		var averageCostValue sql.NullString

		if err := rows.Scan(
			&position.InstrumentID,
			&position.Exchange,
			&position.Symbol,
			&name,
			&position.Currency,
			&quantityValue,
			&averageCostValue,
		); err != nil {
			return nil, fmt.Errorf("scan portfolio position: %w", err)
		}

		quantity, err := decimal.NewFromString(strings.TrimSpace(quantityValue))
		if err != nil {
			return nil, fmt.Errorf("parse position quantity: %w", err)
		}
		position.Quantity = quantity

		if name.Valid {
			position.Name = &name.String
		}
		if averageCostValue.Valid {
			averageCost, err := decimal.NewFromString(strings.TrimSpace(averageCostValue.String))
			if err != nil {
				return nil, fmt.Errorf("parse average cost: %w", err)
			}
			position.AverageCost = &averageCost
		}

		account.Positions = append(account.Positions, position)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate portfolio positions: %w", err)
	}

	return account, nil
}
