package instrument

import (
	"database/sql"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
)

const (
	minSearchQueryRunes = 2
	maxSearchQueryRunes = 64
	maxSearchResults    = 10
)

type InstrumentService struct {
	db            *sql.DB
	instrumentRepo repository.InstrumentRepository
}

func NewInstrumentService(
	database *sql.DB,
	instrumentRepo repository.InstrumentRepository,
) *InstrumentService {
	return &InstrumentService{
		db:            database,
		instrumentRepo: instrumentRepo,
	}
}
