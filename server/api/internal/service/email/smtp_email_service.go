package email

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	mail "github.com/wneessen/go-mail"
)

type SMTPEmailService struct {
	host      string
	port      int
	username  string
	password  string
	fromName  string
	fromEmail string
}

var _ EmailService = (*SMTPEmailService)(nil)

func NewSMTPEmailService() (*SMTPEmailService, error) {
	host := strings.TrimSpace(os.Getenv("SMTP_HOST"))
	portText := strings.TrimSpace(os.Getenv("SMTP_PORT"))
	username := strings.TrimSpace(os.Getenv("SMTP_USERNAME"))
	password := os.Getenv("SMTP_PASSWORD")
	fromName := strings.TrimSpace(os.Getenv("SMTP_FROM_NAME"))
	fromEmail := strings.TrimSpace(os.Getenv("SMTP_FROM_EMAIL"))

	if host == "" {
		return nil, fmt.Errorf("SMTP_HOST is required")
	}
	if portText == "" {
		return nil, fmt.Errorf("SMTP_PORT is required")
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port <= 0 {
		return nil, fmt.Errorf("SMTP_PORT must be a valid port")
	}
	if username == "" {
		return nil, fmt.Errorf("SMTP_USERNAME is required")
	}
	if password == "" {
		return nil, fmt.Errorf("SMTP_PASSWORD is required")
	}
	if fromEmail == "" {
		return nil, fmt.Errorf("SMTP_FROM_EMAIL is required")
	}
	if fromName == "" {
		fromName = "Kite Lite"
	}

	return &SMTPEmailService{
		host:      host,
		port:      port,
		username:  username,
		password:  password,
		fromName:  fromName,
		fromEmail: fromEmail,
	}, nil
}

func (s *SMTPEmailService) SendVerificationOTP(ctx context.Context, recipient, otp string) error {
	if strings.TrimSpace(recipient) == "" {
		return fmt.Errorf("recipient email is required")
	}
	if strings.TrimSpace(otp) == "" {
		return fmt.Errorf("verification OTP is required")
	}

	client, err := mail.NewClient(
		s.host,
		mail.WithPort(s.port),
		mail.WithTLSPortPolicy(mail.TLSMandatory),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(s.username),
		mail.WithPassword(s.password),
	)
	if err != nil {
		return fmt.Errorf("create SMTP client: %w", err)
	}

	message := mail.NewMsg()
	if err := message.FromFormat(s.fromName, s.fromEmail); err != nil {
		return fmt.Errorf("set SMTP sender: %w", err)
	}
	if err := message.To(recipient); err != nil {
		return fmt.Errorf("set SMTP recipient: %w", err)
	}

	message.Subject("Verify your Kite Lite email")
	message.SetBodyString(mail.TypeTextPlain, verificationOTPText(otp))
	message.AddAlternativeString(mail.TypeTextHTML, verificationOTPHTML(otp))

	if err := client.DialAndSendWithContext(ctx, message); err != nil {
		return fmt.Errorf("send verification email: %w", err)
	}
	return nil
}
