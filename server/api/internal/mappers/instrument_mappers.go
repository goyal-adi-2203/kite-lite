package mappers

import (
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
)

func MapInstruments(instruments []*domain.Instrument) []models.InstrumentResponse {
	res := make([]models.InstrumentResponse, 0, len(instruments))
	for _, ins := range instruments {
		res = append(res, models.InstrumentResponse{
			ID:       ins.Id,
			Exchange: ins.Exchange,
			Symbol:   ins.Symbol,
			Name:     ins.Name,
			Currency: ins.Currency,
		})
	}

	return res
}
