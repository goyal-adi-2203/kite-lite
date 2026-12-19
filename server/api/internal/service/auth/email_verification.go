package auth

import (
	"context"
	"fmt"

	emailService "github.com/goyal-adi-2203/kite-lite/server/api/internal/service/email"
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

	code, otp, err := a.requestOTP(ctx, userID, emailVerificationPurpose)
	if err != nil {
		return err
	}

	if err := a.emailService.SendOTP(ctx, user.Email, otp, emailService.PurposeEmailVerification); err != nil {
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
	user, err := a.userRepo.FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if user.EmailVerified {
		return nil
	}

	code, err := a.confirmOTP(ctx, userID, emailVerificationPurpose, otp)
	if err != nil {
		return err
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
