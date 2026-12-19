package auth

import (
	"context"
	"fmt"
	"strings"

	emailService "github.com/goyal-adi-2203/kite-lite/server/api/internal/service/email"
)

func (a *AuthService) RequestPasswordReset(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := a.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil
	}

	code, otp, err := a.requestOTP(ctx, user.ID, passwordResetPurpose)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "sent recently") {
			return err
		}
		return err
	}

	if err := a.emailService.SendOTP(ctx, user.Email, otp, emailService.PurposePasswordReset); err != nil {
		_ = a.verificationRepo.Invalidate(ctx, code.ID)
		return fmt.Errorf("send password reset OTP: %w", err)
	}
	return nil
}

func (a *AuthService) ConfirmPasswordReset(
	ctx context.Context,
	email string,
	otp string,
	newPassword string,
) error {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := a.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("invalid or expired password reset code")
	}

	if len(newPassword) < 12 {
		return fmt.Errorf("password must be at least 12 characters")
	}

	code, err := a.confirmOTP(ctx, user.ID, passwordResetPurpose, otp)
	if err != nil {
		return err
	}

	passwordHash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin password reset: %w", err)
	}
	defer tx.Rollback()

	if err := a.userRepo.SetPasswordHash(ctx, tx, user.ID, passwordHash); err != nil {
		return err
	}
	if err := a.verificationRepo.InvalidateTx(ctx, tx, code.ID); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit password reset: %w", err)
	}

	if err := a.sessionRepo.RevokeForUser(ctx, user.ID); err != nil {
		return fmt.Errorf("revoke sessions after password reset: %w", err)
	}
	return nil
}
