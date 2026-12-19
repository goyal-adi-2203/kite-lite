package auth

import (
	"context"
	"crypto/subtle"
	"fmt"
	"strings"
	"time"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/domain"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/utils"
)

const (
	verificationTTL    = time.Minute
	verificationResend = time.Minute
	verificationMaxTry = 3

	emailVerificationPurpose = "EMAIL_VERIFICATION"
	passwordResetPurpose     = "PASSWORD_RESET"
)

func validateOTP(otp string) error {
	otp = strings.TrimSpace(otp)
	if len(otp) != 6 {
		return fmt.Errorf("invalid verification OTP")
	}
	for _, char := range otp {
		if char < '0' || char > '9' {
			return fmt.Errorf("invalid verification OTP")
		}
	}
	return nil
}

func (a *AuthService) requestOTP(
	ctx context.Context,
	userID uint64,
	purpose string,
) (*domain.VerificationCode, string, error) {
	existing, err := a.verificationRepo.FindActive(ctx, userID, purpose)
	if err == nil {
		if time.Since(existing.CreatedAt) < verificationResend {
			return nil, "", fmt.Errorf("verification code was sent recently")
		}
		if err := a.verificationRepo.Invalidate(ctx, existing.ID); err != nil {
			return nil, "", fmt.Errorf("invalidate previous verification code: %w", err)
		}
	}

	otp, err := utils.GenerateOTP()
	if err != nil {
		return nil, "", fmt.Errorf("generate verification OTP: %w", err)
	}

	code := &domain.VerificationCode{
		UserID:    userID,
		Purpose:   purpose,
		CodeHash:  utils.HashOTP(otp),
		Attempts:  0,
		ExpiresAt: time.Now().UTC().Add(verificationTTL),
	}
	if err := a.verificationRepo.Create(ctx, code); err != nil {
		return nil, "", err
	}
	return code, otp, nil
}

func (a *AuthService) confirmOTP(
	ctx context.Context,
	userID uint64,
	purpose string,
	otp string,
) (*domain.VerificationCode, error) {
	if err := validateOTP(otp); err != nil {
		return nil, err
	}

	code, err := a.verificationRepo.FindActive(ctx, userID, purpose)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired verification OTP")
	}
	if code.Attempts >= verificationMaxTry {
		_ = a.verificationRepo.Invalidate(ctx, code.ID)
		return nil, fmt.Errorf("too many verification attempts")
	}

	submittedHash := utils.HashOTP(strings.TrimSpace(otp))
	expectedHash := []byte(code.CodeHash)
	actualHash := []byte(submittedHash)
	if subtle.ConstantTimeCompare(actualHash, expectedHash) != 1 {
		if err := a.verificationRepo.IncrementAttempts(ctx, code.ID); err != nil {
			return nil, err
		}
		if code.Attempts+1 >= verificationMaxTry {
			_ = a.verificationRepo.Invalidate(ctx, code.ID)
		}
		return nil, fmt.Errorf("invalid verification OTP")
	}

	return code, nil
}
