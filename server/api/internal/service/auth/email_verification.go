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
	emailVerificationPurpose = "EMAIL_VERIFICATION"
	emailVerificationTTL     = 1 * time.Minute
	emailVerificationResend  = 60 * time.Second
	emailVerificationMaxTry  = 3
)

func (a *AuthService) RequestEmailVerification(
	ctx context.Context,
	userID uint64,
) error {
	user, err := a.userRepo.FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user by id : %d, error : %w", userID, err)
	}

	if user.EmailVerified {
		return nil
	}

	existingCode, err := a.verificationRepo.FindActive(ctx, userID, emailVerificationPurpose)
	if err == nil {
		elapsed := time.Since(existingCode.CreatedAt)
		if elapsed < emailVerificationResend {
			return fmt.Errorf("verification code was sent recently")
		}
		if err := a.verificationRepo.Invalidate(ctx, existingCode.ID); err != nil {
			return fmt.Errorf("invalidate previous verification code: %w", err)
		}
	}

	otp, err := utils.GenerateOTP()
	if err != nil {
		return fmt.Errorf("generate verification OTP: %w", err)
	}

	code := &domain.VerificationCode{
		UserID:    userID,
		Purpose:   emailVerificationPurpose,
		CodeHash:  utils.HashOTP(otp),
		Attempts:  0,
		ExpiresAt: time.Now().UTC().Add(emailVerificationTTL),
	}
	if err := a.verificationRepo.Create(ctx, code); err != nil {
		return err
	}

	if err := a.emailService.SendVerificationOTP(ctx, user.Email, otp); err != nil {
		_ = a.verificationRepo.Invalidate(ctx, code.ID)
		return fmt.Errorf("send verification OTP: %w", err)
	}
	return nil
}

func (a *AuthService) ConfirmEmailVerification(
	ctx context.Context,
	userID uint64,
	otp string,
) error {
	otp = strings.TrimSpace(otp)
	if len(otp) != 6 {
		return fmt.Errorf("invalid verification OTP")
	}
	for _, char := range otp {
		if char < '0' || char > '9' {
			return fmt.Errorf("invalid verification OTP")
		}
	}

	user, err := a.userRepo.FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if user.EmailVerified {
		return nil
	}

	code, err := a.verificationRepo.FindActive(ctx, userID, emailVerificationPurpose)
	if err != nil {
		return fmt.Errorf("invalid or expired verification OTP")
	}
	if code.Attempts >= emailVerificationMaxTry {
		_ = a.verificationRepo.Invalidate(ctx, code.ID)
		return fmt.Errorf("too many verification attempts")
	}

	submittedHash := utils.HashOTP(otp)
	expectedHash := []byte(code.CodeHash)
	actualHash := []byte(submittedHash)
	if subtle.ConstantTimeCompare(actualHash, expectedHash) != 1 {
		if err := a.verificationRepo.IncrementAttempts(ctx, code.ID); err != nil {
			return err
		}
		if code.Attempts+1 >= emailVerificationMaxTry {
			_ = a.verificationRepo.Invalidate(ctx, code.ID)
		}
		return fmt.Errorf("invalid verification OTP")
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin email verification: %w", err)
	}
	defer tx.Rollback()

	if err := a.userRepo.SetEmailVerified(ctx, tx, userID); err != nil {
		return err
	}
	if err := a.verificationRepo.InvalidateTx(ctx, tx, code.ID); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit email verification: %w", err)
	}
	return nil
}
