package middleware

import (
	"context"
	"net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/auth"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

type contextKey string

const (
	userIDContextKey    contextKey = "auth_user_id"
	sessionIDContextKey contextKey = "auth_session_id"
)

func RequireAuth(authService *auth.AuthService) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(utils.AccessCookieName())
			if err != nil {
				utils.WriteJSONError(w, http.StatusUnauthorized, "authentication required")
				return
			}

			session, err := authService.ValidateAccessToken(r.Context(), cookie.Value)
			if err != nil {
				utils.WriteJSONError(w, http.StatusUnauthorized, "session invalid or expired")
				return
			}

			ctx := context.WithValue(r.Context(), userIDContextKey, session.UserID)
			ctx = context.WithValue(ctx, sessionIDContextKey, session.ID)
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
func UserIDFromContext(ctx context.Context) (uint64, bool) {
	userID, ok := ctx.Value(userIDContextKey).(uint64)
	return userID, ok
}

func SessionIDFromContext(ctx context.Context) (uint64, bool) {
	sessionID, ok := ctx.Value(sessionIDContextKey).(uint64)
	return sessionID, ok
}
