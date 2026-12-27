package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

type InstrumentRepository struct {
	db *sql.DB
}

type instrumentRowScanner interface {
	Scan(dest ...any) error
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
	instrument, err := scanInstrument(r.db.QueryRowContext(ctx, query, args...))

	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("instrument not found: %w", domain.InstrumentNotFoundError{})
	}
	if err != nil {
		return nil, fmt.Errorf("find instrument: %w", err)
	}

	return instrument, nil
}



// SearchActive implements [repository.InstrumentRepository].
func (r *InstrumentRepository) SearchActive(
	ctx context.Context,
	element string,
	limit int,
) ([]*domain.Instrument, error) {
	pattern := utils.EscapeLikePrefix(strings.ToLower(strings.TrimSpace(element)))

	const query = `
		SELECT id, exchange, symbol, name, currency, status, created_at, updated_at
		FROM instruments
		WHERE status = 'ACTIVE'
		  AND (
		    LOWER(symbol) LIKE ? ESCAPE '!'
		    OR LOWER(COALESCE(name, '')) LIKE ? ESCAPE '!'
		  )
		ORDER BY symbol ASC, exchange ASC, id ASC
		LIMIT ?
	`

	rows, err := r.db.QueryContext(ctx, query, pattern, pattern, limit)
	if err != nil {
		return nil, fmt.Errorf("search active instruments: %w", err)
	}
	defer rows.Close()

	instruments := make([]*domain.Instrument, 0)
	for rows.Next() {
		v, e := scanInstrument(rows)
		if err != nil {
			return nil, fmt.Errorf("scan active instrument: %w", e)
		}
		instruments = append(instruments, v)
	}

	if err:= rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active instruments: %w", err)
	}

	return instruments, nil
}


func scanInstrument(scanner instrumentRowScanner) (*domain.Instrument, error) {
	instrument := &domain.Instrument{}
	var name sql.NullString

	if err := scanner.Scan(
		&instrument.Id,
		&instrument.Exchange,
		&instrument.Symbol,
		&name,
		&instrument.Currency,
		&instrument.Status,
		&instrument.CreatedAt,
		&instrument.UpdatedAt,
	); err != nil {
		return nil, err
	}

	if name.Valid {
		instrument.Name = &name.String
	}

	return instrument, nil
}
