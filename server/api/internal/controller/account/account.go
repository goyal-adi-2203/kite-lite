package account

import (
	"errors"
	"net/http"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/mappers"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func List(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			utils.WriteJSONError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		accounts, err := services.AccountService.FindByUserID(r.Context(), userID)
		if err != nil {
			utils.WriteJSONError(w, http.StatusInternalServerError, "could not get accounts")
			return
		}

		utils.WriteJSON(w, http.StatusOK, models.AccountsResponse{
			Accounts: mappers.MapAccounts(accounts),
		})
	}
}

func Get(services *service.Services) http.HandlerFunc {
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
			utils.WriteJSONError(w, http.StatusInternalServerError, "could not get account")
			return
		}

		utils.WriteJSON(w, http.StatusOK, mappers.MapAccount(account))
	}
}
