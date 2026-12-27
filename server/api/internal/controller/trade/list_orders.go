package trade

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/mappers"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	tradeService "github.com/goyal-adi-2203/kite-lite/server/api/internal/service/trade"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func ListOrders(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		externalID := strings.TrimSpace(r.PathValue("externalId"))
		if externalID == "" {
			utils.WriteJSONError(w, http.StatusBadRequest, "external_id is required")
			return
		}

		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			utils.WriteJSONError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		account, err := services.AccountService.FindOwnedAccountByExternalID(
			r.Context(),
			externalID,
			userID,
		)
		if errors.Is(err, domain.ErrAccountNotFound) {
			utils.WriteJSONError(w, http.StatusNotFound, "account not found")
			return
		}

		if err != nil {
			slog.ErrorContext(r.Context(), "verify order-history account", "error", err)
			utils.WriteJSONError(w, http.StatusInternalServerError, "could not verify account")
			return 
		}

		page, err := parsePositivePageParam(r, "page", 1)
		if err != nil {
			utils.WriteJSONError(w, http.StatusBadRequest, "page must be a positive integer")
			return
		}
		pageSize, err := parsePositivePageParam(r, "page_size", tradeService.DefaultOrderPageSize)
		if err != nil {
			utils.WriteJSONError(w, http.StatusBadRequest, "page_size must be a positive integer")
			return 
		}

		res, err := services.TradingService.ListAccountOrders(
			r.Context(),
			account.ID,
			page,
			pageSize,
		)

		if errors.Is(err, domain.ErrInvalidOrderPagination) {
			utils.WriteJSONError(w, http.StatusBadRequest, "page or page_size is outside the supported range")
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "list account orders", "error", err)
			utils.WriteJSONError(w, http.StatusInternalServerError, "could not get orders")
			return 
		}

		utils.WriteJSON(w, http.StatusOK, models.OrderHistoryResponse{
			Orders: mappers.MapOrderHistory(res.Orders),
			Pagination: models.OrderHistoryPaginationDTO{
				Page:     res.Page,
				PageSize: res.PageSize,
				HasMore:  res.HasMore,
			},
		})
	}
}

func parsePositivePageParam(
	r *http.Request,
	name string,
	defaultValue int64,
) (int64, error) {
	v, present := r.URL.Query()[name]
	if !present {
		return defaultValue, nil
	}

	if len(v) != 1 || strings.TrimSpace(v[0]) == "" {
		return 0, errors.New("invalid page parameter")
	}

	value, err := strconv.ParseInt(v[0], 10, 64)
	if err != nil || value < 1 {
		return 0, errors.New("invalid page parameter")
	}

	return value, nil
}
