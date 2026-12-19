package account

import (
	"net/http"
	"strconv"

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
        accountIDText := r.PathValue("accountId")
		accountID, err := strconv.ParseUint(accountIDText, 10, 64)
        if err != nil {
            utils.WriteJSONError(w, http.StatusBadRequest, "invalid account_id")
            return
        }

        userID, ok := middleware.UserIDFromContext(r.Context())
        if !ok {
            utils.WriteJSONError(w, http.StatusUnauthorized, "authentication required")
            return
        }

        account, err := services.AccountService.FindOwnedAccount(
            r.Context(),
            accountID,
            userID,
        )
        if err != nil {
            utils.WriteJSONError(w, http.StatusForbidden, "account access denied")
            return
        }

        utils.WriteJSON(w, http.StatusOK, mappers.MapAccount(account))
    }
}