package controller

import (
	"encoding/json"
	"log/slog"
	nethttp "net/http"
)

// healthz is a simple health check endpoint that responds with a JSON indicating the service is healthy.
func Healthz(w nethttp.ResponseWriter, _ *nethttp.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(nethttp.StatusOK)

	if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
		slog.Error("write health response", "error", err)
	}
}
