package auth

import (
	"database/sql"

	"github.com/goyal-adi-2203/kite-lite/server/api/internal/repository"
	"github.com/goyal-adi-2203/kite-lite/server/api/internal/service/email"
)

type AuthService struct {
	db               *sql.DB
	userRepo         repository.UserRepository
	sessionRepo      repository.SessionRepository
	verificationRepo repository.VerificationRepository
	emailService     email.EmailService
	openingCash      string
}

func NewAuthService(
	db *sql.DB,
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	verificationRepo repository.VerificationRepository,
	emailService email.EmailService,
) *AuthService {
	return &AuthService{
		db:               db,
		userRepo:         userRepo,
		sessionRepo:      sessionRepo,
		verificationRepo: verificationRepo,
		emailService:     emailService,
		openingCash:      "1000000.00000000",
	}
}
