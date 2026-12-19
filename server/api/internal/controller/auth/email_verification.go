package auth

import (
	"encoding/json"
	"io"
	nethttp "net/http"
	"strings"

	httpmodels "github.com/goyal-adi-2203/kite-lite/server/api/internal/http/models"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/middleware"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

func RequestEmailVerification(services *service.Services) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			utils.WriteJSONError(w, nethttp.StatusUnauthorized, "authentication required")
			return
		}

		if err := services.AuthService.RequestEmailVerification(r.Context(), userID); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "sent recently") {
				utils.WriteJSONError(w, nethttp.StatusTooManyRequests, "verification code was sent recently")
				return
			}
			utils.WriteJSONError(w, nethttp.StatusBadRequest, "could not send verification code")
			return
		}

		utils.WriteJSON(w, nethttp.StatusOK, map[string]string{
			"message": "If eligible, a verification code has been sent",
		})
	}
}

func ConfirmEmailVerification(services *service.Services) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		userID, ok := middleware.UserIDFromContext(r.Context())
		if !ok {
			utils.WriteJSONError(w, nethttp.StatusUnauthorized, "authentication required")
			return
		}

		var request httpmodels.EmailVerificationConfirmRequest
		r.Body = nethttp.MaxBytesReader(w, r.Body, 1024)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			utils.WriteJSONError(w, nethttp.StatusBadRequest, "invalid request")
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			utils.WriteJSONError(w, nethttp.StatusBadRequest, "invalid request")
			return
		}

		if err := services.AuthService.ConfirmEmailVerification(r.Context(), userID, request.OTP); err != nil {
			message := strings.ToLower(err.Error())
			if strings.Contains(message, "too many") {
				utils.WriteJSONError(w, nethttp.StatusTooManyRequests, "too many verification attempts")
				return
			}
			utils.WriteJSONError(w, nethttp.StatusBadRequest, "invalid or expired verification code")
			return
		}

		utils.WriteJSON(w, nethttp.StatusOK, map[string]bool{
			"email_verified": true,
		})
	}
}
