package utils

import (
	"encoding/json"
	nethttp "net/http"
)

func WriteJSONError(w nethttp.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func WriteJSON[T any](w nethttp.ResponseWriter, status int, result T) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]T{"data": result})
}
