package instrument

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

func (s *InstrumentService) SearchActive(
	ctx context.Context,
	rawQuery string,
) ([]*domain.Instrument, error) {
	query := strings.TrimSpace(rawQuery)
	queryLength := utf8.RuneCountInString(query)

	if queryLength < minSearchQueryRunes || queryLength > maxSearchQueryRunes {
		return nil, domain.ErrInvalidSearchQuery
	}

	instruments, err := s.instrumentRepo.SearchActive(
		ctx, query, maxSearchResults,
	)
	if err != nil {
		return nil, fmt.Errorf("search active instruments: %w", err)
	}

	return instruments, nil
}