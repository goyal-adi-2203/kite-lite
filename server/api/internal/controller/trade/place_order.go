package trade

import (
	"encoding/json"
	"errors"
	"fmt"
	nethttp "net/http"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	httpmodels "github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/mappers"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/trade"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
	"github.com/shopspring/decimal"
)

var simulatedExecutionPrice = decimal.RequireFromString("100.00000000")

func DecodeMarketOrderRequest(r *nethttp.Request) (httpmodels.OrderRequest, decimal.Decimal, error) {
	var request httpmodels.OrderRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		return request, decimal.Zero, fmt.Errorf("decode JSON: %w", err)
	}

	if request.InstrumentID == 0 {
		return request, decimal.Zero, fmt.Errorf("instrument_id is required")
	}

	side := strings.ToUpper(strings.TrimSpace(request.Side))
	if side != "BUY" && side != "SELL" {
		return request, decimal.Zero, fmt.Errorf("side must be BUY or SELL")
	}
	if !strings.EqualFold(strings.TrimSpace(request.OrderType), "MARKET") {
		return request, decimal.Zero, fmt.Errorf("order_type must be MARKET")
	}
	if strings.TrimSpace(request.ClientOrderID) == "" {
		return request, decimal.Zero, fmt.Errorf("client_order_id is required")
	}

	quantity, err := decimal.NewFromString(strings.TrimSpace(request.Quantity))
	if err != nil {
		return request, decimal.Zero, fmt.Errorf("quantity must be a valid decimal")
	}
	if quantity.LessThanOrEqual(decimal.Zero) {
		return request, decimal.Zero, fmt.Errorf("quantity must be greater than zero")
	}

	return request, quantity, nil
}

func PlaceMarketOrder(services *service.Services) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		externalID := strings.TrimSpace(r.PathValue("externalId"))
		if externalID == "" {
			utils.WriteJSONError(w, nethttp.StatusBadRequest, "external_id is required")
			return
		}

		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			utils.WriteJSONError(w, nethttp.StatusUnauthorized, "authentication required")
			return
		}

		account, err := services.AccountService.FindOwnedAccountByExternalID(
			r.Context(),
			externalID,
			userID,
		)
		if err != nil {
			if errors.Is(err, domain.ErrAccountNotFound) {
				utils.WriteJSONError(w, nethttp.StatusForbidden, "account access denied")
				return
			}

			utils.WriteJSONError(w, nethttp.StatusInternalServerError, "could not verify account")
			return
		}

		request, quantity, err := DecodeMarketOrderRequest(r)
		if err != nil {
			utils.WriteJSONError(w, nethttp.StatusBadRequest, err.Error())
			return
		}

		var order *domain.Order
		var execution *domain.Execution
		order, execution, err = services.TradingService.PlaceMarketOrder(r.Context(), trade.PlaceMarketOrderInput{
			AccountID: account.ID, Account: account, InstrumentID: request.InstrumentID,
			ClientOrderID: request.ClientOrderID, Side: strings.ToUpper(strings.TrimSpace(request.Side)),
			Quantity: quantity, ExecutionPrice: simulatedExecutionPrice,
		})

		writeMarketOrderResponse(w, order, execution, err)
	}
}

func writeMarketOrderResponse(
	w nethttp.ResponseWriter,
	order *domain.Order,
	execution *domain.Execution,
	err error,
) {
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrAccountNotFound):
			utils.WriteJSONError(w, nethttp.StatusNotFound, "account not found")
		case errors.Is(err, domain.ErrInstrumentNotFound):
			utils.WriteJSONError(w, nethttp.StatusNotFound, "instrument not found")
		default:
			message := strings.ToLower(err.Error())
			if strings.Contains(message, "insufficient cash") {
				utils.WriteJSONError(w, nethttp.StatusConflict, "insufficient virtual cash")
				return
			}
			if strings.Contains(message, "insufficient position") {
				utils.WriteJSONError(w, nethttp.StatusConflict, "insufficient position")
				return
			}
			utils.WriteJSONError(w, nethttp.StatusInternalServerError, "could not place order")
		}
		return
	}

	if order == nil || execution == nil {
		utils.WriteJSONError(w, nethttp.StatusInternalServerError, "could not place order")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(nethttp.StatusCreated)
	_ = json.NewEncoder(w).Encode(mappers.MapOrderResponse(order, execution))
}
