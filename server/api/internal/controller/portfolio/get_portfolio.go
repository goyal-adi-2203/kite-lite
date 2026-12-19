package portfolio

import (
	"encoding/json"
	"errors"
	nethttp "net/http"
	"strconv"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	httpmodels "github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func GetPortfolio(services *service.Services) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		accountIDText := r.PathValue("accountId")
		accountID, err := strconv.ParseUint(accountIDText, 10, 64)
		if err != nil || accountID == 0 {
			utils.WriteJSONError(w, nethttp.StatusBadRequest, "invalid account_id")
			return
		}

		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			utils.WriteJSONError(w, nethttp.StatusUnauthorized, "authentication required")
			return
		}

		_, err = services.PortfolioService.FindOwnedAccount(r.Context(), accountID, userID)
		if err != nil {
			if errors.Is(err, domain.ErrAccountNotFound) {
				utils.WriteJSONError(w, nethttp.StatusForbidden, "account access denied")
				return
			}
			utils.WriteJSONError(w, nethttp.StatusInternalServerError, "could not verify account")
			return
		}

		portfolio, err := services.PortfolioService.GetPortfolio(r.Context(), accountID)
		if err != nil {
			if errors.Is(err, domain.ErrAccountNotFound) {
				utils.WriteJSONError(w, nethttp.StatusNotFound, "account not found")
				return
			}
			utils.WriteJSONError(w, nethttp.StatusInternalServerError, "could not get portfolio")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(nethttp.StatusOK)
		_ = json.NewEncoder(w).Encode(httpmodels.PortfolioResponse{Portfolio: portfolio})
	}
}
