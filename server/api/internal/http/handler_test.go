package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/account"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/auth"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/instrument"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/portfolio"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/trade"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/watchlist"
)

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	handler, err := NewHandler(&service.Services{
		TradingService:   trade.NewTradingService(nil, nil, nil),
		PortfolioService: portfolio.NewPortfolioService(nil, nil),
		AccountService:   account.NewAccountService(nil),
		AuthService:      auth.NewAuthService(nil, nil, nil, nil, nil),
		InstrumentService: instrument.NewInstrumentService(nil, nil),
		WatchlistService: watchlist.NewWatchlistService(nil),
	})
	if err != nil {
		t.Fatalf("NewHandler() error: %v", err)
	}
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status field = %q, want ok", body["status"])
	}
}
