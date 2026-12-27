package routes

import (
	nethttp "net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/account"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/auth"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/healthz"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/instrument"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/portfolio"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/trade"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/watchlist"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
)

// register Health routes
func RegisterHealthz(mux *nethttp.ServeMux, services *service.Services) {
	mux.HandleFunc("GET /healthz", healthz.Healthz)
}

// Register Auth Routes
func RegisterAuthRoutes(mux *nethttp.ServeMux, services *service.Services) {
	mux.HandleFunc("POST /auth/signup", auth.Signup(services))
	mux.HandleFunc("POST /auth/signin", auth.Signin(services))
	mux.HandleFunc("POST /auth/refresh", auth.Refresh(services))
	mux.HandleFunc("POST /auth/password-reset/request", auth.RequestPasswordReset(services))
	mux.HandleFunc("POST /auth/password-reset/confirm", auth.ConfirmPasswordReset(services))

	requireAuth := middleware.RequireAuth(services.AuthService)
	mux.Handle("GET /me", requireAuth(auth.GetMe(services)))
	mux.Handle("POST /auth/logout", requireAuth(auth.Logout(services)))
	mux.Handle("POST /auth/logout-all", requireAuth(auth.LogoutAll(services)))
	mux.Handle("POST /auth/email-verification/request", requireAuth(auth.RequestEmailVerification(services)))
	mux.Handle("POST /auth/email-verification/confirm", requireAuth(auth.ConfirmEmailVerification(services)))
}

// Register Account Routes
func RegisterAccountRoutes(mux *nethttp.ServeMux, services *service.Services) {
	requireAuth := middleware.RequireAuth(services.AuthService)

	mux.Handle("GET /accounts", requireAuth(account.List(services)))
	mux.Handle("GET /accounts/{externalId}", requireAuth(account.Get(services)))
}

// Register Order Routes
func RegisterTradeRoutes(mux *nethttp.ServeMux, services *service.Services) {
	requireAuth := middleware.RequireAuth(services.AuthService)

	mux.Handle("POST /accounts/{externalId}/orders", requireAuth(trade.PlaceMarketOrder(services)))
	mux.Handle("GET /accounts/{externalId}/portfolio", requireAuth(portfolio.GetPortfolio(services)))
	mux.Handle("GET /accounts/{externalId}/orders", requireAuth(trade.ListOrders(services)))
}


// Register Instrument Routes
func RegisterInstrumentRoutes(mux *nethttp.ServeMux, services *service.Services) {
	requireAuth := middleware.RequireAuth(services.AuthService)

	mux.Handle("GET /instruments", requireAuth(instrument.Search(services)))
}


func RegisterWatchlistRoutes(mux *nethttp.ServeMux, services *service.Services) {
	requireAuth := middleware.RequireAuth(services.AuthService)

	mux.Handle("GET /accounts/{externalId}/watchlist", requireAuth(watchlist.List(services)))
	mux.Handle("POST /accounts/{externalId}/watchlist", requireAuth(watchlist.Add(services)))
	mux.Handle("DELETE /accounts/{externalId}/watchlist/{instrumentId}", requireAuth(watchlist.Remove(services)))
}