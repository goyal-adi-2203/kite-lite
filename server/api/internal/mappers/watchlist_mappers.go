package mappers

import (
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
)

func MapWatchlist(items []*domain.WatchlistItem) []models.WatchlistItemDTO {
	result := make([]models.WatchlistItemDTO, 0, len(items))
	for _, item := range items {
		result = append(result, MapWatchlistItem(item))
	}
	return result
}

func MapWatchlistItem(item *domain.WatchlistItem) models.WatchlistItemDTO {
	return models.WatchlistItemDTO{
		InstrumentID: item.InstrumentID,
		Exchange:     item.Exchange,
		Symbol:       item.Symbol,
		Name:         item.Name,
		Currency:     item.Currency,
		Status:       item.Status,
	}
}