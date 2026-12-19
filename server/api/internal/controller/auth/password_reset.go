package auth

import (
	"encoding/json"
	nethttp "net/http"

	httpmodels "github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func RequestPasswordReset(services *service.Services) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		var request httpmodels.PasswordResetRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			utils.WriteJSONError(w, nethttp.StatusBadRequest, "invalid request")
			return
		}

		_ = services.AuthService.RequestPasswordReset(r.Context(), request.Email)
		utils.WriteJSON(w, nethttp.StatusOK, map[string]string{
			"message": "If the account exists, a password reset code has been sent",
		})
	}
}

func ConfirmPasswordReset(services *service.Services) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		var request httpmodels.PasswordResetConfirmRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			utils.WriteJSONError(w, nethttp.StatusBadRequest, "invalid request")
			return
		}

		if err := services.AuthService.ConfirmPasswordReset(
			r.Context(),
			request.Email,
			request.OTP,
			request.NewPassword,
		); err != nil {
			utils.WriteJSONError(w, nethttp.StatusBadRequest, "invalid or expired password reset code")
			return
		}

		utils.WriteJSON(w, nethttp.StatusOK, map[string]bool{
			"password_reset": true,
		})
	}
}
