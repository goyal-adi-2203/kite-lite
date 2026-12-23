package portfolio

import (
	"errors"
	nethttp "net/http"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	httpmodels "github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/mappers"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func GetPortfolio(services *service.Services) nethttp.HandlerFunc {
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
				utils.WriteJSONError(w, nethttp.StatusNotFound, "account not found")
				return
			}
			utils.WriteJSONError(w, nethttp.StatusInternalServerError, "could not verify account")
			return
		}

		portfolio, err := services.PortfolioService.GetPortfolio(r.Context(), account.ID)
		if err != nil {
			if errors.Is(err, domain.ErrAccountNotFound) {
				utils.WriteJSONError(w, nethttp.StatusNotFound, "account not found")
				return
			}
			utils.WriteJSONError(w, nethttp.StatusInternalServerError, "could not get portfolio")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		utils.WriteJSON(w, nethttp.StatusOK, httpmodels.PortfolioResponse{
			Portfolio: mappers.MapPortfolio(portfolio),
		})
	}
}
