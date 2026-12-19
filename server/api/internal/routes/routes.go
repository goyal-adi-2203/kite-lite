package routes

import (
	nethttp "net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/auth"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/healthz"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/portfolio"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller/trade"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
)

// register Health routes
func RegisterHealthz(mux *nethttp.ServeMux, services *service.Services) {
	mux.HandleFunc("GET /healthz", healthz.Healthz)
}

// Register Order Routes
func RegisterAccountRoutes(mux *nethttp.ServeMux, services *service.Services) {
	mux.HandleFunc("POST /accounts/{accountId}/orders", trade.PlaceMarketOrder(services))
	mux.HandleFunc("GET /accounts/{accountId}/portfolio", portfolio.GetPortfolio(services))
}


func RegisterAuthRoutes(mux *nethttp.ServeMux, services *service.Services) {
	mux.HandleFunc("POST /auth/signup", auth.Signup(services))
	mux.HandleFunc("POST /auth/signin", auth.Signin(services))
}