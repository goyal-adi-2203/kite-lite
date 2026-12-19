package auth

import (
	"net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func Refresh(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(utils.RefreshCookieName())
		if err != nil {
			utils.WriteJSONError(w, http.StatusUnauthorized, "refresh session required")
			return
		}

		result, err := services.AuthService.Refresh(r.Context(), cookie.Value)
		if err != nil {
			utils.WriteJSONError(w, http.StatusUnauthorized, "refresh session invalid or expired")
			return
		}

		SetSessionCookies(w, result)
		utils.WriteJSON(w, http.StatusOK, models.SigninResponse{
			User: models.PublicUser{
				ID:            result.User.ID,
				Email:         result.User.Email,
				Status:        string(result.User.Status),
				EmailVerified: result.User.EmailVerified,
			},
			ExpiresIn: result.AccessExpiresIn,
		})
	}
}
