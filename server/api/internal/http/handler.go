package http

import (
	"errors"
	nethttp "net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/docs"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/routes"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
)

type Handler struct {
	services *service.Services
	mux      *nethttp.ServeMux
}

func NewHandler(services *service.Services) (nethttp.Handler, error) {
	// Validate that the services and trading service are not nil
	if services == nil {
		return nil, errors.New("services are required")
	}
	if services.TradingService == nil {
		return nil, errors.New("trading service is required")
	}
	if services.PortfolioService == nil {
		return nil, errors.New("portfolio service is required")
	}
	if services.AccountService == nil {
		return nil, errors.New("account service is required")
	}
	if services.AuthService == nil {
		return nil, errors.New("Auth Service is required")
	}
	if services.InstrumentService == nil {
		return nil, errors.New("instrument service is required")
	}
	if services.WatchlistService == nil {
		return nil, errors.New("watchlist service is required")
	}

	mux := nethttp.NewServeMux()

	docs.Register(mux)
	routes.RegisterHealthz(mux, services)
	routes.RegisterAuthRoutes(mux, services)
	routes.RegisterAccountRoutes(mux, services)
	routes.RegisterTradeRoutes(mux, services)
	routes.RegisterInstrumentRoutes(mux, services)
	routes.RegisterWatchlistRoutes(mux, services)

	return &Handler{
		services: services,
		mux:      mux,
	}, nil
}

// ServeHTTP implements the http.Handler interface for the Handler struct.
func (h *Handler) ServeHTTP(w nethttp.ResponseWriter, r *nethttp.Request) {
	h.mux.ServeHTTP(w, r)
}
