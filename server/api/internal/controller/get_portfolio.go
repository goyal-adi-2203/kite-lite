package controller

import (
	"encoding/json"
	"errors"
	nethttp "net/http"
	"strconv"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	httpmodels "github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
)

func GetPortfolio(services *service.Services) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		accountIDText := r.PathValue("accountId")
		accountID, err := strconv.ParseUint(accountIDText, 10, 64)
		if err != nil || accountID == 0 {
			writeJSONError(w, nethttp.StatusBadRequest, "invalid account_id")
			return
		}

		portfolio, err := services.PortfolioService.GetPortfolio(r.Context(), accountID)
		if err != nil {
			if errors.Is(err, domain.ErrAccountNotFound) {
				writeJSONError(w, nethttp.StatusNotFound, "account not found")
				return
			}
			writeJSONError(w, nethttp.StatusInternalServerError, "could not get portfolio")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(nethttp.StatusOK)
		_ = json.NewEncoder(w).Encode(httpmodels.PortfolioResponse{Portfolio: portfolio})
	}
}
