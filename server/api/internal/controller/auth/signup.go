package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/auth"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func Signup(services *service.Services) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request models.SignupRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&request); err != nil {
			utils.WriteJSONError(w, http.StatusBadRequest, "invalid request")
			return
		}

		result, err := services.AuthService.Signup(r.Context(), auth.SignupInput{
			Email:    request.Email,
			Password: request.Password,
		})

		if err != nil {
			if errors.Is(err, domain.ErrEmailAlreadyUsed) {
				utils.WriteJSONError(w, http.StatusConflict, "email already in use")
				return
			}

			utils.WriteJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		if result == nil || result.User == nil {
			utils.WriteJSONError(w, http.StatusInternalServerError, "could not create account")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		_ = json.NewEncoder(w).Encode(models.SignupResponse{
			User: models.PublicUser{
				ID:            result.User.ID,
				Email:         result.User.Email,
				Status:        string(result.User.Status),
				EmailVerified: result.User.EmailVerified,
			},
			AccountExternalID: result.AccountExternalID,
		})
	}
}
