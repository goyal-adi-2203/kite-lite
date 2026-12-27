package instrument

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/mappers"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func Search(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res, err := services.InstrumentService.SearchActive(
			r.Context(),
			r.URL.Query().Get("q"),
		)

		if errors.Is(err, domain.ErrInvalidSearchQuery) {
			utils.WriteJSONError(
				w,
				http.StatusBadRequest,
				"q must contain between 2 and 64 characters",
			)
			return 
		}

		if err != nil {
			slog.ErrorContext(r.Context(), "search active instruments", "error", err)
			utils.WriteJSONError(
				w,
				http.StatusInternalServerError,
				"could not search instruments",
			)
			return 
		}

		utils.WriteJSON(w, http.StatusOK, models.InstrumentSearchResponse{
			Instruments: mappers.MapInstruments(res),
		})
	}
}