package auth

import (
	"net/http"
	"os"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/auth"
)

func cookieSecure() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "true")
}

func SetSessionCookies(w http.ResponseWriter, result *auth.SigninResult) {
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
}

func ClearSessionCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "__Host-access",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "__Host-refresh",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}
