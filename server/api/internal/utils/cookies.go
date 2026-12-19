package utils

import (
	"os"
	"strings"
)

func CookieSecure() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("COOKIE_SECURE")), "true")
}

func AccessCookieName() string {
	if CookieSecure() {
		return "__Host-access"
	}
	return "kite-lite-access"
}

func RefreshCookieName() string {
	if CookieSecure() {
		return "__Host-refresh"
	}
	return "kite-lite-refresh"
}
