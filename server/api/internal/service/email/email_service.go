package email

import "context"

type EmailService interface {
	SendVerificationOTP(ctx context.Context, email string, otp string) error
}
