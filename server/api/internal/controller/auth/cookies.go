package auth

import (
	"net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/auth"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func SetSessionCookies(w http.ResponseWriter, result *auth.SigninResult) {
	http.SetCookie(w, &http.Cookie{
		Name:     utils.AccessCookieName(),
		Value:    result.AccessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   utils.CookieSecure(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(result.AccessExpiresIn),
	})

	http.SetCookie(w, &http.Cookie{
		Name:     utils.RefreshCookieName(),
		Value:    result.RefreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   utils.CookieSecure(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   30 * 24 * 60 * 60,
	})
}

func ClearSessionCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     utils.AccessCookieName(),
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   utils.CookieSecure(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     utils.RefreshCookieName(),
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   utils.CookieSecure(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}
