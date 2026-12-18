package routes

import (
	nethttp "net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/controller"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
)

// register Health routes
func RegisterHealthz(mux *nethttp.ServeMux, services *service.Services) {
	mux.HandleFunc("GET /healthz", controller.Healthz)
}

// Register Order Routes
func RegisterAccountRoutes(mux *nethttp.ServeMux, services *service.Services) {
	mux.HandleFunc("POST /accounts/{accountId}/orders", controller.PlaceMarketOrder(services))
	mux.HandleFunc("GET /accounts/{accountId}/portfolio", controller.GetPortfolio(services))
}


func RegisterAuthRoutes(mux *nethttp.ServeMux, services *service.Services) {
	mux.HandleFunc("POST /auth/signup", controller.Signup(services))
}