package mappers

import (
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
)

func MapPortfolio(portfolio *domain.Portfolio) models.PortfolioDTO {
	positions := make([]models.PortfolioPositionDTO, 0, len(portfolio.Positions))

	for _, pos := range portfolio.Positions {
		var avg *string
		if pos.AverageCost != nil {
			v := pos.AverageCost.String()
			avg = &v
		}

		positions = append(positions, models.PortfolioPositionDTO{
			InstrumentID: pos.InstrumentID,
			Exchange:     pos.Exchange,
			Symbol:       pos.Symbol,
			Name:         pos.Name,
			Currency:     pos.Currency,
			Quantity:     pos.Quantity.String(),
			AverageCost:  avg,
		})
	}

	return models.PortfolioDTO{
		Currency:         portfolio.Currency,
		AvailableBalance: portfolio.AvailableBalance.String(),
		Positions:        positions,
	}
}
