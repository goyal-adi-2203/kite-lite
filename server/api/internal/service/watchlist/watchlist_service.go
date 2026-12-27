package watchlist

import "github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"

type WatchlistService struct {
	watchlistRepo repository.WatchlistRepository
}

func NewWatchlistService(
	watchlistRepo repository.WatchlistRepository,
) *WatchlistService {
	return &WatchlistService{
		watchlistRepo: watchlistRepo,
	}
}
