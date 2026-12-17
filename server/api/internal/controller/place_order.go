package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	nethttp "net/http"
	"strconv"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	httpmodels "github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/trade"
	"github.com/shopspring/decimal"
)

var simulatedExecutionPrice = decimal.RequireFromString("100.00000000")

// DecodeMarketBuyRequest decodes and validates a market buy order request from an HTTP request.
func DecodeMarketBuyRequest(r *nethttp.Request) (httpmodels.OrderRequest, decimal.Decimal, error) {
	var request httpmodels.OrderRequest
	requestDecoder := json.NewDecoder(r.Body)
	requestDecoder.DisallowUnknownFields()

	if err := requestDecoder.Decode(&request); err != nil {
		return request, decimal.Zero, fmt.Errorf("decode JSON: %w", err)
	}

	if request.InstrumentID == 0 {
		return request, decimal.Zero, fmt.Errorf("instrument_id is required")
	}
	if !strings.EqualFold(strings.TrimSpace(request.Side), "BUY") {
		return request, decimal.Zero, fmt.Errorf("side must be BUY")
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

func PlaceMarketBuy(services *service.Services) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		accountIDText := r.PathValue("accountId")
		accountID, err := strconv.ParseUint(accountIDText, 10, 64)
		if err != nil || accountID == 0 {
			writeJSONError(w, nethttp.StatusBadRequest, "invalid account_id")
			return
		}

		request, quantity, err := DecodeMarketBuyRequest(r)
		if err != nil {
			writeJSONError(w, nethttp.StatusBadRequest, err.Error())
			return
		}

		order, execution, err := services.TradingService.PlaceMarketBuy(r.Context(), trade.PlaceMarketBuyInput{
			AccountID:      accountID,
			InstrumentID:   request.InstrumentID,
			ClientOrderID:  request.ClientOrderID,
			Quantity:       quantity,
			ExecutionPrice: simulatedExecutionPrice,
		})
		if err != nil {
			switch {
			case errors.Is(err, domain.ErrAccountNotFound):
				writeJSONError(w, nethttp.StatusNotFound, "account not found")
			case errors.Is(err, domain.ErrInstrumentNotFound):
				writeJSONError(w, nethttp.StatusNotFound, "instrument not found")
			default:
				if strings.Contains(strings.ToLower(err.Error()), "insufficient cash") {
					writeJSONError(w, nethttp.StatusConflict, "insufficient virtual cash")
					return
				}
				writeJSONError(w, nethttp.StatusInternalServerError, "could not place order")
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(nethttp.StatusCreated)
		if err := json.NewEncoder(w).Encode(httpmodels.OrderResponse{
			Order:     order,
			Execution: execution,
		}); err != nil {
			return
		}
	}
}

func writeJSONError(w nethttp.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
