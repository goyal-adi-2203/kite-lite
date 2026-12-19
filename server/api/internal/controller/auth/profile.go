package auth

import (
	"net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func GetMe(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			utils.WriteJSONError(w, http.StatusUnauthorized, "authentication required")
			return 
		}

		user, err := services.AuthService.GetUserByID(r.Context(), userID)
		if err != nil {
			utils.WriteJSONError(w, http.StatusUnauthorized, "invalid session")
			return 
		}

		utils.WriteJSON(w, http.StatusOK, models.PublicUser{
			ID: user.ID,
			Email: user.Email,
			Status: string(user.Status),
			EmailVerified: user.EmailVerified,
		})
	}
}
