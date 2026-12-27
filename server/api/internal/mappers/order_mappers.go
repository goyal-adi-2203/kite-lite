package mappers

import (
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func MapOrderResponse(
	order *domain.Order,
	execution *domain.Execution,
) models.OrderResponse {
	return models.OrderResponse{
		Order: models.OrderDTO{
			ClientOrderID:  order.ClientOrderId,
			InstrumentID:   order.InstrumentId,
			Side:           order.Side,
			OrderType:      order.OrderType,
			Quantity:       order.Quantity.String(),
			Status:         order.Status,
			ExecutionVenue: order.ExecutionVenue,
		},
		Execution: models.ExecutionDTO{
			Quantity:   execution.Quantity.String(),
			Price:      execution.Price.String(),
			ExecutedAt: execution.ExecutedAt.UTC().Format(time.RFC3339Nano),
			Source:     execution.Source,
		},
	}
}


func MapOrderHistory(orders []*domain.Order) []models.OrderHistoryItemDTO {
	items := make([]models.OrderHistoryItemDTO, 0, len(orders))
	for _, o := range orders {
		var lim *string
		if o.LimitPrice != nil {
			v := o.LimitPrice.String()
			lim = &v
		}

		items = append(items, models.OrderHistoryItemDTO{
			ClientOrderID:  o.ClientOrderId,
			InstrumentID:   o.InstrumentId,
			Side:           o.Side,
			OrderType:      o.OrderType,
			Quantity:       o.Quantity.String(),
			LimitPrice:     lim,
			Status:         o.Status,
			ExecutionVenue: o.ExecutionVenue,
			SubmittedAt:    utils.FormatTime(o.SubmittedAt),
			TerminalAt:     utils.FormatTime(o.TerminalAt),
			CreatedAt:      o.CreatedAt.UTC().Format(time.RFC3339Nano),
		})
	}

	return items
}