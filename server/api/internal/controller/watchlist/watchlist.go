package watchlist

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/mappers"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func List(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		account, ok := resolveOwnedAccount(w, r, services)
		if !ok {
			return
		}

		items, err := services.WatchlistService.List(r.Context(), account.ID)
		if err != nil {
			slog.ErrorContext(r.Context(), "list account watchlist", "error", err)
			utils.WriteJSONError(w, http.StatusInternalServerError, "could not get watchlist")
			return
		}

		utils.WriteJSON(w, http.StatusOK, models.WatchlistResponse{
			Watchlist: mappers.MapWatchlist(items),
		})
	}
}

func Add(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		account, ok := resolveOwnedAccount(w, r, services)
		if !ok {
			return
		}

		request, err := decodeAddRequest(w, r)
		if err != nil {
			utils.WriteJSONError(w, http.StatusBadRequest, "invalid request; instrument_id must be a positive integer")
			return 
		}

		item, err := services.WatchlistService.Add(r.Context(), account.ID, request.InstrumentID)
		if err != nil {
			writeWatchlistError(w, r, err)
			return 
		}

		utils.WriteJSON(w, http.StatusCreated, mappers.MapWatchlistItem(item))
	}
}


func Remove(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		account, ok := resolveOwnedAccount(w, r, services)
		if !ok {
			return
		}

		instrumentID, err := strconv.ParseUint(
			strings.TrimSpace(r.PathValue("instrumentId")),
			10,
			64,
		)
		if err != nil || instrumentID == 0 {
			utils.WriteJSONError(w, http.StatusBadRequest, "instrumentID must be a positive integer")
			return
		}

		err = services.WatchlistService.Remove(r.Context(), account.ID, instrumentID)
		if err != nil {
			writeWatchlistError(w, r, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}


func resolveOwnedAccount(
	w http.ResponseWriter,
	r *http.Request,
	services *service.Services,
) (*domain.Account, bool) {
	externalID := strings.TrimSpace(r.PathValue("externalId"))
	if externalID == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, "external_id is required")
		return nil, false
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		utils.WriteJSONError(w, http.StatusUnauthorized, "authentication required")
		return nil, false
	}

	account, err := services.AccountService.FindOwnedAccountByExternalID(
		r.Context(),
		externalID,
		userID,
	)
	if errors.Is(err, domain.ErrAccountNotFound) {
		utils.WriteJSONError(w, http.StatusNotFound, "account not found")
		return nil, false
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "verify watchlist account", "error", err)
		utils.WriteJSONError(w, http.StatusInternalServerError, "could not verify account")
		return nil, false
	}

	return account, true
}

func decodeAddRequest(w http.ResponseWriter, r *http.Request) (models.AddWatchlistItemRequest, error) {
	var req models.AddWatchlistItemRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		return req, err
	}
	if req.InstrumentID == 0 {
		return req, domain.ErrInvalidInstrumentID
	}

	var trail any
	if err := decoder.Decode(&trail); !errors.Is(err, io.EOF) {
		return req, errors.New("request must contain one JSON object")
	}

	return req, nil
}

func writeWatchlistError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
		
	case errors.Is(err, domain.ErrInvalidInstrumentID):
		utils.WriteJSONError(w, http.StatusBadRequest, "instrument_id must be a positive integer")
	case errors.Is(err, domain.ErrInstrumentNotFound):
		utils.WriteJSONError(w, http.StatusNotFound, "instrument not found")
	case errors.Is(err, domain.ErrInstrumentNotActive):
		utils.WriteJSONError(w, http.StatusConflict, "instrument is not active")
	case errors.Is(err, domain.ErrWatchlistItemExists):
		utils.WriteJSONError(w, http.StatusConflict, "instrument is already on the watchlist")
	case errors.Is(err, domain.ErrWatchlistItemNotFound):
		utils.WriteJSONError(w, http.StatusNotFound, "instrument is not on the watchlist")
	default:
		slog.ErrorContext(r.Context(), "watchlist operation failed", "error", err)
		utils.WriteJSONError(w, http.StatusInternalServerError, "watchlist operation failed")
	}
}