package mappers

import (
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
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
