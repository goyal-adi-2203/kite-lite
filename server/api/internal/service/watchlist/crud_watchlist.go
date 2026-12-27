package watchlist

import (
	"context"
	"fmt"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

func (s *WatchlistService) List(
	ctx context.Context,
	accountID uint64,
) ([]*domain.WatchlistItem, error) {
	items, err := s.watchlistRepo.ListByAccountID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("list account watchlist: %w", err)
	}
	return items, nil
}


func (s *WatchlistService) Add(
	ctx context.Context,
	accountID uint64,
	instrumentID uint64,
) (*domain.WatchlistItem, error) {
	if instrumentID == 0 {
		return nil, domain.ErrInvalidInstrumentID
	}

	item, err := s.watchlistRepo.Add(ctx, accountID, instrumentID)
	if err != nil {
		return nil, fmt.Errorf("add account watchlist item: %w", err)
	}

	return item, nil
}

func (s *WatchlistService) Remove(
	ctx context.Context,
	accountID uint64,
	instrumentID uint64,
) (error) {
	if instrumentID == 0 {
		return domain.ErrInvalidInstrumentID
	}

	if err := s.watchlistRepo.Remove(ctx, accountID, instrumentID); err != nil {
		return fmt.Errorf("remove account watchlist item: %w", err)
	}
	return nil
}