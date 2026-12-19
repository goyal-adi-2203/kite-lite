package auth

import (
	"net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func Logout(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID, ok := middleware.SessionIDFromContext(r.Context())
		if !ok {
			utils.WriteJSONError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		if err := services.AuthService.Logout(r.Context(), sessionID); err != nil {
			utils.WriteJSONError(w, http.StatusInternalServerError, "failed to logout")
			return
		}

		ClearSessionCookies(w)
		w.WriteHeader(http.StatusNoContent)
	}
}

func LogoutAll(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			utils.WriteJSONError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		if err := services.AuthService.LogoutAll(r.Context(), userID); err != nil {
			utils.WriteJSONError(w, http.StatusInternalServerError, "failed to logout")
			return
		}

		ClearSessionCookies(w)
		w.WriteHeader(http.StatusNoContent)
	}
}

