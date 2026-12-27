package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

type WatchlistRepository struct {
	db *sql.DB
}


var _ repository.WatchlistRepository = (*WatchlistRepository)(nil)

func NewWatchlistRepository(db *sql.DB) *WatchlistRepository {
	return &WatchlistRepository{db: db}
}

// Add implements [repository.WatchlistRepository].
func (w *WatchlistRepository) Add(
	ctx context.Context,
	accountID uint64,
	instrumentID uint64,
) (*domain.WatchlistItem, error) {
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin add watchlist item: %w", err)
	}
	defer tx.Rollback()

	const query = `
		SELECT id, exchange, symbol, name, currency, status
		FROM instruments
		WHERE id = ?
		FOR UPDATE
	`

	item := &domain.WatchlistItem{}
	var name sql.NullString

	err = tx.QueryRowContext(ctx, query, instrumentID).Scan(
		&item.InstrumentID,
		&item.Exchange,
		&item.Symbol,
		&name,
		&item.Currency,
		&item.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("instrument %d: %w", instrumentID, domain.ErrInstrumentNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("read instrument %d for watchlist: %w", instrumentID, err)
	}
	if name.Valid {
		item.Name = &name.String
	}
	if item.Status != "ACTIVE" {
		return nil, domain.ErrInstrumentNotActive
	}

	const q2 = `
		INSERT INTO watchlist (account_id, instrument_id)
		VALUES (?, ?)
	`
	_, err = tx.ExecContext(ctx, q2, accountID, instrumentID)
	if err == nil {
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("commit add watchlist item: %w", err)
		}
		return item, nil
	}

	var mysqlErr *mysqlDriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return nil, fmt.Errorf(
			"add instrument %d to account %d watchlist: %w",
			instrumentID,
			accountID,
			domain.ErrWatchlistItemExists,
		)
	}

	return nil, fmt.Errorf(
		"add instrument %d to account %d watchlist: %w",
		instrumentID,
		accountID,
		err,
	)
}

// ListByAccountID implements [repository.WatchlistRepository].
func (w *WatchlistRepository) ListByAccountID(
	ctx context.Context,
	accountID uint64,
) ([]*domain.WatchlistItem, error) {
	const query = `
		SELECT i.id, i.exchange, i.symbol, i.name, i.currency, i.status
		FROM watchlist w
		JOIN instruments i ON i.id = w.instrument_id
		WHERE w.account_id = ?
		ORDER BY i.symbol ASC, i.exchange ASC, i.id ASC
	`

	rows, err := w.db.QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("list watchlist for account %d: %w", accountID, err)
	}
	defer rows.Close()

	items := make([]*domain.WatchlistItem, 0)
	for rows.Next() {
		item := &domain.WatchlistItem{}
		var name sql.NullString

		if err := rows.Scan(
			&item.InstrumentID,
			&item.Exchange,
			&item.Symbol,
			&name,
			&item.Currency,
			&item.Status,
		); err != nil {
			return nil, fmt.Errorf("scan watchlist item: %w", err)
		}
		if name.Valid {
			item.Name = &name.String
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate watchlist for account %d: %w", accountID, err)
	}

	return items, nil
}

// Remove implements [repository.WatchlistRepository].
func (w *WatchlistRepository) Remove(
	ctx context.Context,
	accountID uint64,
	instrumentID uint64,
) error {
	const query = `
		DELETE FROM watchlist
		WHERE account_id = ? AND instrument_id = ?
	` 
	res, err := w.db.ExecContext(ctx, query, accountID, instrumentID)
	if err != nil {
		return fmt.Errorf("remove instrument %d from account %d watchlist: %w", instrumentID, accountID, err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get removed watchlist row count: %w", err)
	}

	if affected == 0 {
		return fmt.Errorf(
			"instrument %d is not on account %d watchlist: %w",
			instrumentID,
			accountID,
			domain.ErrWatchlistItemNotFound,
		)
	}

	return nil
}