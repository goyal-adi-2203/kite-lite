package trade

import (
	"context"
	"fmt"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
)

func (s *TradingService) ListAccountOrders(
	ctx context.Context,
	accountID uint64,
	page int64,
	pageSize int64,
) (OrderHistoryPage, error) {
	if page < 1 || pageSize < 1 || pageSize > MaxOrderPageSize {
		return OrderHistoryPage{}, domain.ErrInvalidOrderPagination
	}

	const maxInt64 = int64(^uint64(0) >> 1)
	if page-1 > maxInt64/pageSize {
		return OrderHistoryPage{}, domain.ErrInvalidOrderPagination
	}

	offset := (page - 1) * pageSize
	orders, err := s.orderRepo.FindPageByAccountID(
		ctx,
		accountID,
		pageSize+1,
		offset,
	)
	if err != nil {
		return OrderHistoryPage{}, fmt.Errorf("list orders for account %d: %w", accountID, err)
	}

	hasMore := int64(len(orders)) > pageSize
	if hasMore {
		orders = orders[:int(pageSize)]
	}

	if orders == nil {
		orders = make([]*domain.Order, 0)
	}

	return OrderHistoryPage{
		Orders: orders,
		Page: page,
		PageSize: pageSize,
		HasMore: hasMore,
	}, nil
}
