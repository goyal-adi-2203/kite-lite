package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/goyal-adi-2203/kite-lite/services/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/services/api/internal/repository"
)

type InstrumentRepository struct {
	db *sql.DB
}

var _ repository.InstrumentRepository = (*InstrumentRepository)(nil)

func NewInstrumentRepository(database *sql.DB) *InstrumentRepository {
	return &InstrumentRepository{db: database}
}

func (r *InstrumentRepository) Create(ctx context.Context, instrument *domain.Instrument) (*domain.Instrument, error) {
	const query = `
		INSERT INTO instruments (exchange, symbol, name, currency, status)
		VALUES (?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		instrument.Exchange,
		instrument.Symbol,
		instrument.Name,
		instrument.Currency,
		instrument.Status,
	)
	if err != nil {
		return nil, fmt.Errorf("create instrument %s/%s: %w", instrument.Exchange, instrument.Symbol, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get created instrument ID: %w", err)
	}

	return r.FindByID(ctx, uint64(id))
}

func (r *InstrumentRepository) FindByID(ctx context.Context, id uint64) (*domain.Instrument, error) {
	const query = `
		SELECT id, exchange, symbol, name, currency, status, created_at, updated_at
		FROM instruments
		WHERE id = ?
	`

	return r.find(ctx, query, id)
}

func (r *InstrumentRepository) FindByExchangeSymbol(
	ctx context.Context,
	exchange string,
	symbol string,
) (*domain.Instrument, error) {
	const query = `
		SELECT id, exchange, symbol, name, currency, status, created_at, updated_at
		FROM instruments
		WHERE exchange = ? AND symbol = ?
	`

	return r.find(ctx, query, exchange, symbol)
}

func (r *InstrumentRepository) find(ctx context.Context, query string, args ...any) (*domain.Instrument, error) {
	instrument := &domain.Instrument{}
	var name sql.NullString

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&instrument.Id,
		&instrument.Exchange,
		&instrument.Symbol,
		&name,
		&instrument.Currency,
		&instrument.Status,
		&instrument.CreatedAt,
		&instrument.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("instrument not found: %w", domain.InstrumentNotFoundError{})
	}
	if err != nil {
		return nil, fmt.Errorf("find instrument: %w", err)
	}

	if name.Valid {
		instrument.Name = &name.String
	}

	return instrument, nil
}
