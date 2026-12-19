package auth

import (
	"encoding/json"
	"net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/auth"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func Signin(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			utils.WriteJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		result, err := services.AuthService.Signin(r.Context(), auth.SigninInput{
			Email:    request.Email,
			Password: request.Password,
		})
		if err != nil {
			utils.WriteJSONError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		http.SetCookie(w, &http.Cookie{
			Name:     "__Host-access",
			Value:    result.AccessToken,
			Path:     "/",
			HttpOnly: true,
			Secure:   cookieSecure(),
			SameSite: http.SameSiteLaxMode,
			MaxAge:   int(result.AccessExpiresIn),
		})

		http.SetCookie(w, &http.Cookie{
			Name:     "__Host-refresh",
			Value:    result.RefreshToken,
			Path:     "/",
			HttpOnly: true,
			Secure:   cookieSecure(),
			SameSite: http.SameSiteLaxMode,
			MaxAge:   30 * 24 * 60 * 60,
		})
		_ = json.NewEncoder(w).Encode(result.User)
	}
}
